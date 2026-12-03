package ports

import (
	"context"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
)

type TorrentStoragePort interface {
	UploadBaseTorrent(ctx context.Context, identity models.TorrentIdentity, fileBytes []byte) error
	DownloadBaseTorrent(ctx context.Context, identity models.TorrentIdentity) ([]byte, error)
	DeleteTorrent(ctx context.Context, identity models.TorrentIdentity) error
}
