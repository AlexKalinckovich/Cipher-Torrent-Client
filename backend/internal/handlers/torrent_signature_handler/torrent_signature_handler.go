package torrent_signature_handler

import (
	"fmt"
	"net/http"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/handlers/common"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/torrent_signature/torrent_signature_service_ports"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/models"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/decoders/base64_decoder"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/decoders/hex_decoder"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/json_binder"

	"github.com/gin-gonic/gin"
)

type TorrentSignatureHandler struct {
	service torrent_signature_service_ports.TorrentSigningServicePort
}

func NewTorrentSignatureHandler(service torrent_signature_service_ports.TorrentSigningServicePort) *TorrentSignatureHandler {
	return &TorrentSignatureHandler{service: service}
}

func (h *TorrentSignatureHandler) RegisterRoutes(rg *gin.RouterGroup) {
	torrents := rg.Group("/torrents")
	torrents.POST("/sign", h.Sign)
	torrents.GET("/download", h.GetSignedTorrent)
}

func (h *TorrentSignatureHandler) Sign(c *gin.Context) {
	bindRes := json_binder.BindJSON[models.TorrentIdentityRequest](c)
	if bindRes.Err != nil {
		common.Fail(c, bindRes.Err)
		return
	}

	identity, err := decodeTorrentIdentity(bindRes.Value)
	if err != nil {
		common.Fail(c, err)
		return
	}

	req := models.UserTorrentIdentity{
		UserID:          common.UserID(c),
		TorrentIdentity: identity,
	}

	dto, err := h.service.SignTorrent(c.Request.Context(), req)
	common.Respond(c, http.StatusOK, dto, err)
}

func (h *TorrentSignatureHandler) GetSignedTorrent(c *gin.Context) {
	bindRes := json_binder.BindJSON[models.TorrentIdentityRequest](c)
	if bindRes.Err != nil {
		common.Fail(c, bindRes.Err)
		return
	}

	identity, err := decodeTorrentIdentity(bindRes.Value)
	if err != nil {
		common.Fail(c, err)
		return
	}

	fileBytes, err := h.service.GetSignedTorrentFile(c.Request.Context(), identity)
	if err != nil {
		common.Fail(c, err)
		return
	}

	c.Header("Content-Type", "application/x-bittorrent")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.torrent"`, bindRes.Value.InfoHash))

	c.Data(http.StatusOK, "application/x-bittorrent", fileBytes)
}

func decodeTorrentIdentity(req models.TorrentIdentityRequest) (models.TorrentIdentity, error) {
	infoHash, err := hex_decoder.DecodeHexParam(req.InfoHash)
	if err != nil {
		return models.TorrentIdentity{}, err
	}

	creatorPubKey, err := base64_decoder.DecodeBase64Param(req.CreatorPubKey)
	if err != nil {
		return models.TorrentIdentity{}, err
	}

	return models.TorrentIdentity{
		InfoHash:      infoHash,
		CreatorPubKey: creatorPubKey,
	}, nil
}
