package auth

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/middleware"
	"estudiolubrano/api/internal/platform/httpx"
)

const refreshCookieName = "refresh_token"

type Handler struct {
	svc        *Service
	logger     *slog.Logger
	isProd     bool
	refreshTTL time.Duration
}

func NewHandler(svc *Service, logger *slog.Logger, isProd bool, refreshTTLDays int) *Handler {
	return &Handler{svc: svc, logger: logger, isProd: isProd, refreshTTL: time.Duration(refreshTTLDays) * 24 * time.Hour}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/login", h.login)
	rg.POST("/refresh", h.refresh)
	rg.POST("/logout", h.logout)
	rg.POST("/forgot-password", h.forgotPassword)
	rg.POST("/reset-password", h.resetPassword)
}

// RegisterProtectedRoutes is mounted under the group that already requires a
// valid access token (see server/router.go) — /me needs to know who's
// asking, unlike everything in RegisterRoutes above.
func (h *Handler) RegisterProtectedRoutes(rg *gin.RouterGroup) {
	rg.GET("/auth/me", h.me)
}

func (h *Handler) me(c *gin.Context) {
	userID, _ := c.Get(middleware.ContextUserIDKey)
	user, err := h.svc.Me(c.Request.Context(), userID.(string))
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}
	httpx.OK(c, 200, user)
}

func (h *Handler) login(c *gin.Context) {
	var req LoginRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	pair, user, err := h.svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	h.setRefreshCookie(c, pair.RefreshToken)
	httpx.OK(c, 200, LoginResponse{
		AccessToken: pair.AccessToken,
		ExpiresAt:   pair.ExpiresAt.Format(time.RFC3339),
		User:        user,
	})
}

func (h *Handler) refresh(c *gin.Context) {
	refreshToken, err := c.Cookie(refreshCookieName)
	if err != nil || refreshToken == "" {
		httpx.HandleError(c, h.logger, httpx.Unauthorized("Sesión expirada, iniciá sesión nuevamente"))
		return
	}

	pair, svcErr := h.svc.Refresh(c.Request.Context(), refreshToken)
	if svcErr != nil {
		h.clearRefreshCookie(c)
		httpx.HandleError(c, h.logger, svcErr)
		return
	}

	h.setRefreshCookie(c, pair.RefreshToken)
	httpx.OK(c, 200, gin.H{
		"access_token": pair.AccessToken,
		"expires_at":   pair.ExpiresAt.Format(time.RFC3339),
	})
}

func (h *Handler) logout(c *gin.Context) {
	h.clearRefreshCookie(c)
	httpx.OK(c, 200, gin.H{"message": "Sesión cerrada"})
}

func (h *Handler) forgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	rawToken, err := h.svc.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	if rawToken != "" {
		// TODO: send by email once SMTP is wired in. For now, log it so a
		// developer/admin can hand the reset link to the user manually.
		h.logger.Info("password reset token generated", "email", req.Email, "token", rawToken)
	}

	// Always return the same generic message so we don't reveal whether the
	// email exists in the system.
	httpx.OK(c, 200, gin.H{"message": "Si el email existe, vas a recibir instrucciones para recuperar tu contraseña"})
}

func (h *Handler) resetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	if err := h.svc.ResetPassword(c.Request.Context(), req.Token, req.NewPassword); err != nil {
		httpx.HandleError(c, h.logger, err)
		return
	}

	httpx.OK(c, 200, gin.H{"message": "Contraseña actualizada correctamente"})
}

func (h *Handler) setRefreshCookie(c *gin.Context, token string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, token, int(h.refreshTTL.Seconds()), "/", "", h.isProd, true)
}

func (h *Handler) clearRefreshCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, "", -1, "/", "", h.isProd, true)
}
