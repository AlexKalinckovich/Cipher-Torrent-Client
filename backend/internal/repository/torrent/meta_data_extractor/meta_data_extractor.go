package meta_data_extractor

import (
	"encoding/hex"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	"path/filepath"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_model"
)

func Extract(infoBytes []byte) ([]torrent_model.FileDTO, []torrent_model.SignatureDTO) {
	return extractFiles(infoBytes), extractSignatures(infoBytes)
}

func extractFiles(infoBytes []byte) []torrent_model.FileDTO {
	var info metainfo.Info
	if err := bencode.Unmarshal(infoBytes, &info); err != nil {
		return nil
	}

	upverted := info.UpvertedFiles()
	if len(upverted) == 0 {
		return []torrent_model.FileDTO{
			{Path: info.BestName(), SizeBytes: info.Length},
		}
	}

	rootDir := info.BestName()
	files := make([]torrent_model.FileDTO, len(upverted))
	for i, f := range upverted {
		files[i] = torrent_model.FileDTO{
			Path:      filepath.Join(append([]string{rootDir}, f.Path...)...),
			SizeBytes: f.Length,
		}
	}
	return files
}

func extractSignatures(infoBytes []byte) []torrent_model.SignatureDTO {
	var env models.SignaturesEnvelope
	if err := bencode.Unmarshal(infoBytes, &env); err != nil {
		return nil
	}

	if len(env.Signatures) == 0 {
		return nil
	}

	signatures := make([]torrent_model.SignatureDTO, 0, len(env.Signatures))
	for _, entry := range env.Signatures {
		if len(entry.Ed25519PubKey) > 0 && len(entry.Signature) > 0 {
			signatures = append(signatures, torrent_model.SignatureDTO{
				SignerPublicKey: hex.EncodeToString(entry.Ed25519PubKey),
				SignatureBytes:  hex.EncodeToString(entry.Signature),
				Timestamp:       entry.Timestamp,
			})
		}
	}
	return signatures
}
