package torrent_signature_service_ports

import (
	"context"
	"crypto/ed25519"
	"mime/multipart"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_model"
)

type SignatureServiceRequest struct {
	InfoHash     []byte
	AnnounceList [][]string
	PrivateKey   ed25519.PrivateKey
}

type SignatureServiceResult struct {
	Signature   []byte
	PayloadHash []byte
	Timestamp   int64
}

type InjectionServiceRequest struct {
	RootDict  map[string]interface{}
	PubKey    []byte
	Signature []byte
	Timestamp int64
}

type SignatureBuilder interface {
	BuildPayloadAndSign(req SignatureServiceRequest) (*SignatureServiceResult, error)
}

type TorrentSigningServicePort interface {
	SignTorrent(ctx context.Context, req models.UserTorrentIdentity) (torrentModel.TorrentDTO, error)
	GetSignedTorrentFile(ctx context.Context, req models.TorrentIdentity) ([]byte, error)
	VerifyTorrent(ctx context.Context, file multipart.File) (models.TorrentVerificationReport, error)
}
