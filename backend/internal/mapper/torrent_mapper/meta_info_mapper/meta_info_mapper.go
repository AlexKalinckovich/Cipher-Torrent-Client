package meta_info_mapper

import (
	"encoding/base64"
	"encoding/hex"
	"path/filepath"
	"time"

	"github.com/anacrolix/torrent/metainfo"

	torrentModel "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/torrent_model"
)

func ToEntity(mi *metainfo.MetaInfo) (torrentModel.TorrentEntity, error) {
	info, err := mi.UnmarshalInfo()
	if err != nil {
		return torrentModel.TorrentEntity{}, err
	}

	var total int64
	for _, f := range info.UpvertedFiles() {
		total += f.Length
	}

	entity := torrentModel.TorrentEntity{
		InfoHash:    mi.HashInfoBytes().Bytes(),
		InfoBytes:   mi.InfoBytes,
		Name:        info.BestName(),
		SizeBytes:   total,
		PieceLength: int(info.PieceLength),
		IsPrivate:   info.Private != nil && *info.Private,
		StoragePath: "",
		AddedAt:     time.Now(),
	}
	return entity, nil
}

func ToDTO(entity torrentModel.TorrentEntity, status torrentModel.TorrentStatus, progress float32) torrentModel.TorrentDTO {
	return buildTorrentDTOFromTorrentEntity(entity, "", status, progress)
}

func ToDTOWithCreator(entity torrentModel.TorrentEntity, creatorPubKey []byte, status torrentModel.TorrentStatus, progress float32) torrentModel.TorrentDTO {
	return buildTorrentDTOFromTorrentEntity(entity, base64.RawURLEncoding.EncodeToString(creatorPubKey), status, progress)
}

func buildTorrentDTOFromTorrentEntity(entity torrentModel.TorrentEntity, creatorPubKey string, status torrentModel.TorrentStatus, progress float32) torrentModel.TorrentDTO {
	return torrentModel.TorrentDTO{
		InfoHash:         hex.EncodeToString(entity.InfoHash),
		CreatorPublicKey: creatorPubKey,
		Name:             entity.Name,
		SizeBytes:        entity.SizeBytes,
		StoragePath:      entity.StoragePath,
		Status:           status,
		Progress:         progress,
		AddedAt:          entity.AddedAt,
	}
}

func ExtractFilePaths(info *metainfo.Info) []string {
	files := info.UpvertedFiles()
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = filepath.Join(f.Path...)
	}
	return paths
}
