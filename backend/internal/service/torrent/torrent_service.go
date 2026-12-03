package torrent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/repository/torrent/repository_errors"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/repository/torrent/repository_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent/service_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent/stats"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	"io"
	"log"
	"mime/multipart"

	"github.com/anacrolix/torrent/metainfo"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/mapper/torrent/meta_info"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/user"
	torrentErrors "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/custom_errors/torrent_errors"
	storage_ports "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/storage/ports"
	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent"
)

type Service struct {
	repository   repository_ports.TorrentRepositoryPort
	engine       service_ports.TorrentEngine
	storage      storage_ports.TorrentStoragePort
	userRepo     user.UserRepositoryPort
	mapper       *meta_info.MetainfoMapper
	statsTracker *stats.StatsTracker
}

func NewService(
	repository repository_ports.TorrentRepositoryPort,
	engine service_ports.TorrentEngine,
	storage storage_ports.TorrentStoragePort,
	userRepo user.UserRepositoryPort,
	mapper *meta_info.MetainfoMapper,
	statsTracker *stats.StatsTracker,
) *Service {
	return &Service{
		repository:   repository,
		engine:       engine,
		storage:      storage,
		userRepo:     userRepo,
		mapper:       mapper,
		statsTracker: statsTracker,
	}
}

func (s *Service) Inspect(file multipart.File) (torrentModel.TorrentEntity, error) {
	mi, err := metainfo.Load(file)
	if err != nil {
		return torrentModel.TorrentEntity{}, err
	}
	return s.mapper.ToEntity(mi)
}

func (s *Service) Create(ctx context.Context, req models.CreateTorrentRequest) (torrentModel.TorrentDTO, error) {
	fullFileBytes, err := io.ReadAll(req.File)
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	mi, err := metainfo.Load(bytes.NewReader(fullFileBytes))
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	entity, err := s.mapper.ToEntity(mi)
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	pubKey, err := s.getUserPublicKey(ctx, req.UserID)
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	if err := s.storage.UploadBaseTorrent(ctx, models.TorrentIdentity{
		InfoHash:      entity.InfoHash,
		CreatorPubKey: pubKey,
	}, fullFileBytes); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	repoReq := repository_ports.CreateTorrentRepositoryRequest{
		Entity:        entity,
		CreatorPubKey: pubKey,
		CreatorUserID: req.UserID,
	}
	if err := s.repository.CreateTorrent(ctx, repoReq); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	if _, err := s.engine.StartDownload(mi, pubKey); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	s.statsTracker.RegisterTorrent(
		hex.EncodeToString(entity.InfoHash),
		base64.RawURLEncoding.EncodeToString(pubKey),
		req.UserID,
	)

	return s.mapper.ToDTOWithCreator(entity, pubKey, torrentModel.StatusIdle, 0.0), nil
}

func (s *Service) Add(ctx context.Context, req models.UserTorrentIdentity) error {
	fullFileBytes, err := s.storage.DownloadBaseTorrent(ctx, req.TorrentIdentity)
	if err != nil {
		return err
	}

	mi, err := metainfo.Load(bytes.NewReader(fullFileBytes))
	if err != nil {
		return err
	}

	if err := s.repository.CreateUserTorrent(ctx, req, torrentModel.StatusDownloading); err != nil {
		if s.isDuplicateUserTorrent(err) {
			return nil
		}
		return err
	}

	currentPubKey, err := s.getUserPublicKey(ctx, req.UserID)
	if err != nil {
		return err
	}

	if err := s.storage.UploadBaseTorrent(ctx, models.TorrentIdentity{
		InfoHash:      req.InfoHash,
		CreatorPubKey: currentPubKey,
	}, fullFileBytes); err != nil {
		return fmt.Errorf("upload torrent for user: %w", err)
	}

	if _, err := s.engine.StartDownload(mi, req.CreatorPubKey); err != nil {
		return fmt.Errorf("start download: %w", err)
	}

	s.statsTracker.RegisterTorrent(
		hex.EncodeToString(req.InfoHash),
		base64.RawURLEncoding.EncodeToString(req.CreatorPubKey),
		req.UserID,
	)

	return nil
}

func (s *Service) isDuplicateUserTorrent(err error) bool {
	var userTorrentErr *repository_errors.DuplicateUserTorrentError
	if errors.As(err, &userTorrentErr) {
		return true
	}
	var torrentErr *repository_errors.DuplicateTorrentError
	return errors.As(err, &torrentErr)
}

func (s *Service) GetByInfoHash(ctx context.Context, req models.TorrentIdentity) (torrentModel.TorrentEntity, error) {
	return s.repository.GetTorrentByIdentity(ctx, req)
}

func (s *Service) GetUserTorrents(ctx context.Context, userID int64) ([]torrentModel.TorrentDTO, error) {
	return s.repository.GetUserTorrents(ctx, userID)
}

func (s *Service) GetStoreTorrents(ctx context.Context) ([]torrentModel.StoreTorrentDTO, error) {
	return s.repository.GetAllTorrents(ctx)
}

func (s *Service) PauseTorrent(ctx context.Context, req models.UserTorrentIdentity) error {
	if err := s.engine.PauseTorrent(req.InfoHash); err != nil {
		return err
	}

	return s.repository.UpdateUserTorrentStatus(ctx, req, torrentModel.StatusPaused)
}

func (s *Service) ResumeTorrent(ctx context.Context, req models.UserTorrentIdentity) error {
	fullFileBytes, err := s.storage.DownloadBaseTorrent(ctx, req.TorrentIdentity)
	if err != nil {
		log.Printf("Error downloading torrent file from storage: %v", err)
		return err
	}

	mi, err := metainfo.Load(bytes.NewReader(fullFileBytes))
	if err != nil {
		log.Printf("Error parsing downloaded torrent file: %v", err)
		return err
	}

	if err := s.engine.ResumeTorrent(mi, req.CreatorPubKey); err != nil {
		return err
	}

	s.statsTracker.RegisterTorrent(
		hex.EncodeToString(req.InfoHash),
		base64.RawURLEncoding.EncodeToString(req.CreatorPubKey),
		req.UserID,
	)

	return s.repository.UpdateUserTorrentStatus(ctx, req, torrentModel.StatusDownloading)
}

func (s *Service) UpdateProgress(ctx context.Context, req models.UserTorrentProgressRequest) error {
	return s.repository.UpdateUserTorrentProgress(ctx, req)
}

func (s *Service) DeleteTorrent(ctx context.Context, req models.UserTorrentIdentity) error {
	if err := s.pauseTorrentIfRunning(req.InfoHash); err != nil {
		return err
	}

	s.statsTracker.UnregisterTorrent(hex.EncodeToString(req.InfoHash), base64.RawURLEncoding.EncodeToString(req.CreatorPubKey))

	return s.repository.DeleteUserTorrent(ctx, req)
}

func (s *Service) DeletePublishedTorrent(ctx context.Context, req models.UserTorrentIdentity) error {
	if err := s.pauseTorrentIfRunning(req.InfoHash); err != nil {
		return err
	}

	s.statsTracker.UnregisterTorrent(hex.EncodeToString(req.InfoHash), base64.RawURLEncoding.EncodeToString(req.CreatorPubKey))

	if err := s.storage.DeleteTorrent(ctx, req.TorrentIdentity); err != nil {
		return err
	}

	return s.repository.DeleteTorrentByIdentity(ctx, req.TorrentIdentity)
}

func (s *Service) getUserPublicKey(ctx context.Context, userID int64) ([]byte, error) {
	userByPubkey, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return userByPubkey.PublicKey, nil
}

func (s *Service) pauseTorrentIfRunning(infoHash []byte) error {
	err := s.engine.PauseTorrent(infoHash)
	if s.isTorrentNotFoundInClient(err) {
		return nil
	}
	return err
}

func (s *Service) isTorrentNotFoundInClient(err error) bool {
	var target *torrentErrors.TorrentNotFoundInClientError
	return errors.As(err, &target)
}
