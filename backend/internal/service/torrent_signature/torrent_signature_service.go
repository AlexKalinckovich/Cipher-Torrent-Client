package torrent_signing

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"time"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/repository/torrent/meta_data_extractor"
	repositoryErrors "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/repository/torrent_signature/torrent_signature_repository_errors"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/repository/torrent_signature/torrent_signature_repository_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/meta_info_signer"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/signature_builder"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/torrent_signature_service_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/torrent_verifier"
	userService "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/user"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/security"
	storage_ports "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/storage/ports"
	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_model"
	torrentSignatureModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_signature"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
)

type decryptedKeys struct {
	PrivateKey ed25519.PrivateKey
	PublicKey  ed25519.PublicKey
}

type Service struct {
	userRepo      userService.UserRepositoryPort
	signatureRepo torrent_signature_repository_ports.TorrentSignatureRepositoryPort
	cryptoService security.CryptoServicePort
	minioRepo     storage_ports.TorrentStoragePort
}

func NewService(
	userRepo userService.UserRepositoryPort,
	signatureRepo torrent_signature_repository_ports.TorrentSignatureRepositoryPort,
	cryptoService security.CryptoServicePort,
	minioRepo storage_ports.TorrentStoragePort,
) *Service {
	return &Service{
		userRepo:      userRepo,
		signatureRepo: signatureRepo,
		cryptoService: cryptoService,
		minioRepo:     minioRepo,
	}
}

func (s *Service) SignTorrent(ctx context.Context, req models.UserTorrentIdentity) (torrentModel.TorrentDTO, error) {
	fileBytes, err := s.minioRepo.DownloadBaseTorrent(ctx, req.TorrentIdentity)
	if err != nil {
		log.Println("Error downloading torrent_mapper file", err)
		return torrentModel.TorrentDTO{}, err
	}

	var rootDict map[string]interface{}
	if err := bencode.Unmarshal(fileBytes, &rootDict); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	mi, err := metainfo.Load(bytes.NewReader(fileBytes))
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	if err := s.ensureNotSigned(ctx, req.UserID, req.InfoHash, req.CreatorPubKey); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	keys, err := s.getDecryptedKeyPair(ctx, req.UserID)
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	sigResult, err := signature_builder.BuildPayloadAndSign(torrent_signature_service_ports.SignatureServiceRequest{
		InfoHash:     req.InfoHash,
		AnnounceList: mi.AnnounceList,
		PrivateKey:   keys.PrivateKey,
	})
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	signedBytes, err := meta_info_signer.InjectSignature(torrent_signature_service_ports.InjectionServiceRequest{
		RootDict:  rootDict,
		PubKey:    keys.PublicKey,
		Signature: sigResult.Signature,
		Timestamp: sigResult.Timestamp,
	})
	if err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	sigEntity := torrentSignatureModel.TorrentSignatureEntity{
		TorrentHash:   req.InfoHash,
		UserID:        req.UserID,
		SignatureBlob: sigResult.Signature,
		PayloadHash:   sigResult.PayloadHash,
		CreatedAt:     time.Now(),
	}
	mapReq := torrent_signature_repository_ports.CreateSignatureMapRequest{
		TorrentHash:   req.InfoHash,
		CreatorPubKey: req.CreatorPubKey,
		SignerID:      req.UserID,
		SignatureID:   sigEntity.ID,
		TrustLevel:    1,
	}
	if err := s.signatureRepo.CreateInTransaction(ctx, sigEntity, mapReq); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	files, signatures := meta_data_extractor.Extract(signedBytes)

	var info metainfo.Info
	if err := bencode.Unmarshal(signedBytes, &info); err != nil {
		return torrentModel.TorrentDTO{}, err
	}

	return torrentModel.TorrentDTO{
		InfoHash:   hex.EncodeToString(req.InfoHash),
		Name:       info.BestName(),
		SizeBytes:  info.TotalLength(),
		Status:     torrentModel.StatusIdle,
		Progress:   0.0,
		AddedAt:    time.Now(),
		Files:      files,
		Signatures: signatures,
	}, nil
}

func (s *Service) ensureNotSigned(ctx context.Context, userID int64, infoHash []byte, torrentCreatorPubKey []byte) error {
	_, err := s.signatureRepo.GetByUserAndTorrentIdentity(ctx, models.UserTorrentIdentity{
		UserID: userID,
		TorrentIdentity: models.TorrentIdentity{
			InfoHash:      infoHash,
			CreatorPubKey: torrentCreatorPubKey,
		},
	})
	if err == nil {
		return repositoryErrors.NewDuplicateSignatureError()
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	return err
}

func (s *Service) getDecryptedKeyPair(ctx context.Context, userID int64) (decryptedKeys, error) {
	userEntity, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return decryptedKeys{}, err
	}

	privKeyBytes, err := s.cryptoService.DecryptPrivateKey(userEntity.PrivateKeyEnc)
	if err != nil {
		return decryptedKeys{}, err
	}

	privKey := ed25519.PrivateKey(privKeyBytes)
	return decryptedKeys{
		PrivateKey: privKey,
		PublicKey:  privKey.Public().(ed25519.PublicKey),
	}, nil
}

func (s *Service) GetSignedTorrentFile(ctx context.Context, req models.TorrentIdentity) ([]byte, error) {
	infoBytes, err := s.minioRepo.DownloadBaseTorrent(ctx, req)
	if err != nil {
		return nil, err
	}

	sigs, err := s.signatureRepo.GetSignaturesForInjection(ctx, req)
	if err != nil {
		return nil, err
	}

	var rootDict map[string]interface{}
	if err := bencode.Unmarshal(infoBytes, &rootDict); err != nil {
		return nil, err
	}

	entries := make([]models.SignatureEntry, len(sigs))
	for i, sig := range sigs {
		entries[i] = models.SignatureEntry{
			Ed25519PubKey: sig.SignerPublicKey,
			Signature:     sig.SignatureBlob,
			Timestamp:     sig.Timestamp,
		}
	}
	rootDict["signatures"] = entries

	return bencode.Marshal(rootDict)
}

func (s *Service) VerifyTorrent(_ context.Context, file multipart.File) (models.TorrentVerificationReport, error) {
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return models.TorrentVerificationReport{}, err
	}
	return torrent_verifier.Verify(fileBytes)
}
