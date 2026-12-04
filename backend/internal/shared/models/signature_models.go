package models

type SignatureEntry struct {
	Ed25519PubKey []byte `bencode:"ed25519_pubkey"`
	Signature     []byte `bencode:"signature"`
	Timestamp     int64  `bencode:"timestamp"`
}

type SignaturesEnvelope struct {
	Signatures []SignatureEntry `bencode:"signatures"`
}

type SignatureVerification struct {
	PublicKey string `json:"public_key"`
	Timestamp int64  `json:"timestamp"`
	Valid     bool   `json:"valid"`
}

type TorrentVerificationReport struct {
	Torrent      map[string]interface{}  `json:"torrent"`
	InfoHash     string                  `json:"info_hash"`
	TotalCount   int                     `json:"total_count"`
	ValidCount   int                     `json:"valid_count"`
	InvalidCount int                     `json:"invalid_count"`
	Signatures   []SignatureVerification `json:"signatures"`
}
