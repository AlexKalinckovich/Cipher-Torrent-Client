package torrent_handler

import (
	"log"
	"mime/multipart"
	"net/http"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/handlers/common"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent/service_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/decoders/base64_decoder"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/decoders/hex_decoder"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/json_binder"

	"github.com/gin-gonic/gin"
)

const (
	torrentFileField   = "torrent_file"
	infoHashParam      = "info_hash"
	creatorPubKeyParam = "creator_pub_key"
	peerIDKey          = "peer_id"
)

type TorrentHandler struct {
	service      service_ports.TorrentServicePort
	retranslator *TorrentHandlerErrorRetranslator
}

func NewTorrentHandler(service service_ports.TorrentServicePort) *TorrentHandler {
	return &TorrentHandler{
		service:      service,
		retranslator: NewTorrentHandlerErrorRetranslator(),
	}
}

func (h *TorrentHandler) RegisterRoutes(rg *gin.RouterGroup) {
	torrents := rg.Group("/torrents")
	torrents.POST("/create", h.Create)
	torrents.POST("/add", h.Add)
	torrents.GET("/", h.GetUserTorrents)
	torrents.GET("/store", h.GetStore)
	torrents.GET("/:"+infoHashParam+"/:"+creatorPubKeyParam, h.GetByInfoHash)
	torrents.POST("/pause", h.PauseTorrent)
	torrents.POST("/resume", h.ResumeTorrent)
	torrents.POST("/progress", h.UpdateProgress)
	torrents.DELETE("/", h.DeleteTorrent)
	torrents.DELETE("/published", h.DeletePublishedTorrent)
}

func (h *TorrentHandler) Create(c *gin.Context) {
	file, err := h.extractFile(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	defer file.Close()
	h.buildAndExecuteCreate(c, file)
}

func (h *TorrentHandler) buildAndExecuteCreate(c *gin.Context, file multipart.File) {
	creatorPubKey, err := h.extractCreatorPubKey(c)
	if err != nil {
		log.Printf("Error: %v", err.Error())
		common.Fail(c, err)
		return
	}
	req := models.CreateTorrentRequest{
		UserID:           common.UserID(c),
		CreatorPublicKey: creatorPubKey,
		File:             file,
	}
	res, err := h.service.Create(c.Request.Context(), req)
	common.Respond(c, http.StatusCreated, res, err)
}

func (h *TorrentHandler) Add(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	err = h.service.Add(c.Request.Context(), userTorrentIdentity(c, identity))
	common.RespondEmpty(c, http.StatusOK, err)
}

func (h *TorrentHandler) GetUserTorrents(c *gin.Context) {
	res, err := h.service.GetUserTorrents(c.Request.Context(), common.UserID(c))
	common.Respond(c, http.StatusOK, res, err)
}

func (h *TorrentHandler) GetStore(c *gin.Context) {
	res, err := h.service.GetStoreTorrents(c.Request.Context())
	common.Respond(c, http.StatusOK, res, err)
}

func (h *TorrentHandler) GetByInfoHash(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	res, err := h.service.GetByInfoHash(c.Request.Context(), identity)
	common.Respond(c, http.StatusOK, res, err)
}

func (h *TorrentHandler) PauseTorrent(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	err = h.service.PauseTorrent(c.Request.Context(), userTorrentIdentity(c, identity))
	common.RespondEmpty(c, http.StatusOK, err)
}

func (h *TorrentHandler) ResumeTorrent(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	err = h.service.ResumeTorrent(c.Request.Context(), userTorrentIdentity(c, identity))
	common.RespondEmpty(c, http.StatusOK, err)
}

func (h *TorrentHandler) UpdateProgress(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	var reqBody models.ProgressUpdateBody
	if err := c.ShouldBindJSON(&reqBody); err != nil {
		common.Fail(c, err)
		return
	}
	req := models.UserTorrentProgressRequest{
		UserTorrentIdentity: userTorrentIdentity(c, identity),
		Progress:            reqBody.Progress,
	}
	err = h.service.UpdateProgress(c.Request.Context(), req)
	common.RespondEmpty(c, http.StatusOK, err)
}

func (h *TorrentHandler) DeleteTorrent(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	err = h.service.DeleteTorrent(c.Request.Context(), userTorrentIdentity(c, identity))
	common.RespondEmpty(c, http.StatusOK, err)
}

func (h *TorrentHandler) DeletePublishedTorrent(c *gin.Context) {
	identity, err := h.extractTorrentIdentity(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	err = h.service.DeletePublishedTorrent(c.Request.Context(), userTorrentIdentity(c, identity))
	common.RespondEmpty(c, http.StatusOK, err)
}

func (h *TorrentHandler) extractFile(c *gin.Context) (multipart.File, error) {
	file, _, err := c.Request.FormFile(torrentFileField)
	if err != nil {
		return nil, h.retranslator.Retranslate(err)
	}
	return file, nil
}

func (h *TorrentHandler) extractCreatorPubKey(c *gin.Context) ([]byte, error) {
	val, _ := c.Get(peerIDKey)
	hexStr, ok := val.(string)
	if !ok {
		return nil, nil
	}
	return []byte(hexStr), nil
}

func (h *TorrentHandler) extractTorrentIdentity(c *gin.Context) (models.TorrentIdentity, error) {
	bindRes := json_binder.BindJSON[models.TorrentIdentityRequest](c)
	if bindRes.Err != nil {
		return models.TorrentIdentity{}, bindRes.Err
	}

	infoHash, err := hex_decoder.DecodeHexParam(bindRes.Value.InfoHash)
	if err != nil {
		return models.TorrentIdentity{}, err
	}

	creatorPubKey, err := base64_decoder.DecodeBase64Param(bindRes.Value.CreatorPubKey)
	if err != nil {
		return models.TorrentIdentity{}, err
	}

	return models.TorrentIdentity{
		InfoHash:      infoHash,
		CreatorPubKey: creatorPubKey,
	}, nil
}

func userTorrentIdentity(c *gin.Context, identity models.TorrentIdentity) models.UserTorrentIdentity {
	return models.UserTorrentIdentity{
		UserID:          common.UserID(c),
		TorrentIdentity: identity,
	}
}
