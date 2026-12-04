package meta_info_signer

import (
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/torrent_signature_service_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	"github.com/anacrolix/torrent/bencode"
)

func InjectSignature(req torrent_signature_service_ports.InjectionServiceRequest) ([]byte, error) {
	newEntry := models.SignatureEntry{
		Ed25519PubKey: req.PubKey,
		Signature:     req.Signature,
		Timestamp:     req.Timestamp,
	}

	existing, _ := req.RootDict["signatures"].([]interface{})
	req.RootDict["signatures"] = append(existing, newEntry)

	return bencode.Marshal(req.RootDict)
}
