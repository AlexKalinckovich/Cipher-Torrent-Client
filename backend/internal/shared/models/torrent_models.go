package models

import (
	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent"
	"mime/multipart"
)

type TorrentIdentity struct {
	InfoHash      []byte
	CreatorPubKey []byte
}

type UserTorrentIdentity struct {
	UserID        int64
	InfoHash      []byte
	CreatorPubKey []byte
}

type CreateTorrentRequest struct {
	File             multipart.File
	UserID           int64
	CreatorPublicKey []byte
}

type AddTorrentRequest struct {
	UserID        int64
	InfoHash      []byte
	CreatorPubKey []byte
}

type UpdateTorrentStatusRequest struct {
	UserID        int64
	InfoHash      []byte
	CreatorPubKey []byte
	Status        torrentModel.TorrentStatus
}

type UpdateTorrentProgressRequest struct {
	UserID        int64
	InfoHash      []byte
	CreatorPubKey []byte
	Progress      float32
}

type ProgressUpdateBody struct {
	Progress float32 `json:"progress"`
}
