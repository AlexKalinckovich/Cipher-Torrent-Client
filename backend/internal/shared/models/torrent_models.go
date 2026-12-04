package models

import (
	"mime/multipart"
)

type TorrentIdentityRequest struct {
	InfoHash      string `json:"info_hash"`
	CreatorPubKey string `json:"creator_pub_key"`
}

type TorrentIdentity struct {
	InfoHash      []byte
	CreatorPubKey []byte
}

type UserTorrentIdentity struct {
	UserID int64
	TorrentIdentity
}

type CreateTorrentRequest struct {
	File             multipart.File
	UserID           int64
	CreatorPublicKey []byte
}

type UserTorrentProgressRequest struct {
	UserTorrentIdentity
	Progress float32
}

type ProgressUpdateBody struct {
	Progress float32 `json:"progress"`
}
