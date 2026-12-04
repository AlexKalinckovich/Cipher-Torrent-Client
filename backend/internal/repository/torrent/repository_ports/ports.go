package repository_ports

import (
	"context"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_model"
)

type CreateTorrentRepositoryRequest struct {
	Entity        torrentModel.TorrentEntity
	CreatorPubKey []byte
	CreatorUserID int64
}

type TorrentRepositoryPort interface {
	CreateTorrent(ctx context.Context, req CreateTorrentRepositoryRequest) error
	CreateUserTorrent(ctx context.Context, req models.UserTorrentIdentity, status torrentModel.TorrentStatus) error
	GetTorrentByIdentity(ctx context.Context, req models.TorrentIdentity) (torrentModel.TorrentEntity, error)
	GetUserTorrents(ctx context.Context, userID int64) ([]torrentModel.TorrentDTO, error)
	GetAllTorrents(ctx context.Context) ([]torrentModel.StoreTorrentDTO, error)
	UpdateUserTorrentStatus(ctx context.Context, req models.UserTorrentIdentity, status torrentModel.TorrentStatus) error
	UpdateUserTorrentProgress(ctx context.Context, req models.UserTorrentProgressRequest) error
	DeleteUserTorrent(ctx context.Context, req models.UserTorrentIdentity) error
	DeleteTorrentByIdentity(ctx context.Context, req models.TorrentIdentity) error
}
