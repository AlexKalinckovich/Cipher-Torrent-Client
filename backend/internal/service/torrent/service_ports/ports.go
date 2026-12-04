package service_ports

import (
	"context"
	"mime/multipart"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_model"
	"github.com/anacrolix/torrent/metainfo"
)

type TorrentServicePort interface {
	Inspect(file multipart.File) (torrentModel.TorrentEntity, error)
	Create(ctx context.Context, req models.CreateTorrentRequest) (torrentModel.TorrentDTO, error)
	Add(ctx context.Context, req models.UserTorrentIdentity) error
	GetByInfoHash(ctx context.Context, req models.TorrentIdentity) (torrentModel.TorrentEntity, error)
	GetUserTorrents(ctx context.Context, userID int64) ([]torrentModel.TorrentDTO, error)
	GetStoreTorrents(ctx context.Context) ([]torrentModel.StoreTorrentDTO, error)
	PauseTorrent(ctx context.Context, req models.UserTorrentIdentity) error
	ResumeTorrent(ctx context.Context, req models.UserTorrentIdentity) error
	UpdateProgress(ctx context.Context, req models.UserTorrentProgressRequest) error
	DeleteTorrent(ctx context.Context, req models.UserTorrentIdentity) error
	DeletePublishedTorrent(ctx context.Context, req models.UserTorrentIdentity) error
}

type TorrentEngine interface {
	StartDownload(mi *metainfo.MetaInfo, key []byte) (string, error)
	PauseTorrent(infoHash []byte) error
	ResumeTorrent(mi *metainfo.MetaInfo, key []byte) error
}

type TorrentValidatorPort interface {
	ValidateAddRequest(req torrentModel.AddTorrentRequest) error
}
