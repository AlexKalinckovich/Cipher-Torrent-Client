package user_handler

import (
	"encoding/base64"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/handlers/common"
	serviceUser "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/service/user"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/custom_errors/user_errors"
	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/shared/transport/json_binder"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service serviceUser.UserServicePort
}

func NewUserHandler(service serviceUser.UserServicePort) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
	users := rg.Group("/users")
	{
		users.POST("", h.Create)
		users.GET("/:id", h.Get)
		users.GET("/me", h.GetCurrentUser)
		users.GET("/email/:email", h.GetByEmail)
		users.GET("/nickname/:nickname", h.GetByNickname)
		users.GET("/password/:email", h.GetPasswordHash)
		users.GET("/public-key", h.GetByPublicKey)
		users.PUT("/:id", h.Update)
		users.PUT("/:id/avatar", h.UpdateAvatar)
		users.PATCH("/:id", h.Patch)
		users.DELETE("/:id", h.Delete)
	}
}

func (h *UserHandler) Create(c *gin.Context) {
	result := json_binder.BindJSON[serviceUser.CreateUserInput](c)
	if result.Err != nil {
		common.Fail(c, result.Err)
		return
	}
	res, err := h.service.Create(c.Request.Context(), result.Value)
	common.Respond(c, http.StatusCreated, res, err)
}

func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, err)
		return
	}
	res, serviceErr := h.service.Get(c.Request.Context(), id)
	common.Respond(c, http.StatusOK, res, serviceErr)
}

func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	res, err := h.service.Get(c.Request.Context(), common.UserID(c))
	common.Respond(c, http.StatusOK, res, err)
}

func (h *UserHandler) GetByEmail(c *gin.Context) {
	res, err := h.service.GetByEmail(c.Request.Context(), c.Param("email"))
	common.Respond(c, http.StatusOK, res, err)
}

func (h *UserHandler) GetByNickname(c *gin.Context) {
	res, err := h.service.GetByNickname(c.Request.Context(), c.Param("nickname"))
	common.Respond(c, http.StatusOK, res, err)
}

func (h *UserHandler) GetPasswordHash(c *gin.Context) {
	res, err := h.service.GetPasswordHash(c.Request.Context(), c.Param("email"))
	common.Respond(c, http.StatusOK, res, err)
}

func (h *UserHandler) GetByPublicKey(c *gin.Context) {
	keyParam := c.Query("pub_key")
	if keyParam == "" {
		common.Fail(c, user_errors.NewPublicKeyNotProvidedError())
		return
	}

	keyBytes, err := base64.RawURLEncoding.DecodeString(keyParam)
	if err != nil {
		common.Fail(c, err)
		return
	}

	res, serviceErr := h.service.GetByPublicKey(c.Request.Context(), keyBytes)
	common.Respond(c, http.StatusOK, res, serviceErr)
}

func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, err)
		return
	}

	result := json_binder.BindJSON[serviceUser.UpdateUserInput](c)
	if result.Err != nil {
		common.Fail(c, result.Err)
		return
	}

	res, serviceErr := h.service.Update(c.Request.Context(), id, result.Value)
	common.Respond(c, http.StatusOK, res, serviceErr)
}

func (h *UserHandler) Patch(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, err)
		return
	}

	result := json_binder.BindJSON[serviceUser.PatchUserFields](c)
	if result.Err != nil {
		common.Fail(c, result.Err)
		return
	}

	res, serviceErr := h.service.Patch(c.Request.Context(), id, result.Value)
	common.Respond(c, http.StatusOK, res, serviceErr)
}

func (h *UserHandler) UpdateAvatar(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, err)
		return
	}

	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		common.Fail(c, err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		common.Fail(c, err)
		return
	}

	res, serviceErr := h.service.UpdateAvatar(c.Request.Context(), id, data, sanitizeExt(header.Filename))
	common.Respond(c, http.StatusOK, res, serviceErr)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		common.Fail(c, err)
		return
	}
	common.RespondEmpty(c, http.StatusNoContent, h.service.Delete(c.Request.Context(), id))
}

func sanitizeExt(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	ext = strings.TrimPrefix(ext, ".")
	if ext == "" {
		return "jpg"
	}
	return ext
}
