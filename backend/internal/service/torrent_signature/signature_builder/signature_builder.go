package signature_builder

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/torrent_signature_service_ports"
	"time"

	"github.com/anacrolix/torrent/bencode"
)

func BuildPayloadAndSign(req torrent_signature_service_ports.SignatureServiceRequest) (*torrent_signature_service_ports.SignatureServiceResult, error) {
	timestamp := time.Now().Unix()
	payload, err := BuildPayload(req.InfoHash, req.AnnounceList, timestamp)
	if err != nil {
		return nil, err
	}

	payloadHash := sha256.Sum256(payload)
	signature := ed25519.Sign(req.PrivateKey, payload)

	return &torrent_signature_service_ports.SignatureServiceResult{
		Signature:   signature,
		PayloadHash: payloadHash[:],
		Timestamp:   timestamp,
	}, nil
}

func BuildPayload(infoHash []byte, announceList [][]string, timestamp int64) ([]byte, error) {
	announceHash, err := hashAnnounceList(announceList)
	if err != nil {
		return nil, err
	}

	timestampBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(timestampBytes, uint64(timestamp))

	payload := make([]byte, 0, len(infoHash)+len(announceHash)+len(timestampBytes))
	payload = append(payload, infoHash...)
	payload = append(payload, announceHash...)
	payload = append(payload, timestampBytes...)
	return payload, nil
}

func hashAnnounceList(announceList [][]string) ([]byte, error) {
	bencoded, err := bencode.Marshal(announceList)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(bencoded)
	return hash[:], nil
}
