package auth_handler

import (
	"context"
	"net/http"

	"github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/internal/handlers/common"
	modelAuth "github.com/AlexKalinckovich/Cipher-Torrent-Client/backend/model/auth"
	"github.com/gin-gonic/gin"
)

type AuthServicePort interface {
	Login(ctx context.Context, email, password string) (modelAuth.AuthResponse, error)
	Register(ctx context.Context, email, password, nickname string) (modelAuth.AuthResponse, error)
	Refresh(ctx context.Context, refreshToken string) (modelAuth.TokensResponse, error)
}

type AuthHandler struct {
	service AuthServicePort
}

func NewAuthHandler(service AuthServicePort) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) RegisterRoutes(rg *gin.RouterGroup) {
	authGroup := rg.Group("/auth")
	{
		authGroup.POST("/login", h.LoginUser)
		authGroup.POST("/register", h.RegisterUser)
		authGroup.POST("/refresh", h.RefreshToken)
	}
}

func (h *AuthHandler) LoginUser(c *gin.Context) {
	req, err := h.bindLoginRequest(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	result, serviceErr := h.service.Login(c.Request.Context(), req.Email, req.Password)
	common.Respond(c, http.StatusOK, result, serviceErr)
}

func (h *AuthHandler) bindLoginRequest(c *gin.Context) (modelAuth.AuthLoginRequest, error) {
	var req modelAuth.AuthLoginRequest
	err := c.ShouldBindJSON(&req)
	return req, err
}

func (h *AuthHandler) RegisterUser(c *gin.Context) {
	req, err := h.bindRegisterRequest(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	result, serviceErr := h.service.Register(c.Request.Context(), req.Email, req.Password, req.Nickname)
	common.Respond(c, http.StatusOK, result, serviceErr)
}

func (h *AuthHandler) bindRegisterRequest(c *gin.Context) (modelAuth.AuthRegisterRequest, error) {
	var req modelAuth.AuthRegisterRequest
	err := c.ShouldBindJSON(&req)
	return req, err
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	req, err := h.bindRefreshRequest(c)
	if err != nil {
		common.Fail(c, err)
		return
	}
	result, serviceErr := h.service.Refresh(c.Request.Context(), req.RefreshToken)
	common.Respond(c, http.StatusOK, result, serviceErr)
}

func (h *AuthHandler) bindRefreshRequest(c *gin.Context) (modelAuth.RefreshTokenRequest, error) {
	var req modelAuth.RefreshTokenRequest
	err := c.ShouldBindJSON(&req)
	return req, err
}
