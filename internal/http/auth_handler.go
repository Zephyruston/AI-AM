package http

import (
	"net/http"
	"time"

	"aiam/internal/auth"
	"aiam/internal/config"

	"github.com/gin-gonic/gin"
)

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Login(service *auth.Service, cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request loginRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			abortError(c, http.StatusUnprocessableEntity, "validation_failed", "用户名和密码不能为空")
			return
		}
		result, err := service.Authenticate(c.Request.Context(), request.Username, request.Password, c.ClientIP())
		if err != nil {
			handleError(c, err)
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(auth.SessionCookie, result.SessionToken, int(cfg.SessionTTL.Seconds()), "/", "", cfg.SecureCookies, true)
		c.JSON(http.StatusOK, gin.H{
			"principal": result.Principal,
			"csrfToken": result.CSRFToken,
			"expiresAt": result.ExpiresAt,
		})
	}
}

func Logout(service *auth.Service, cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, _ := c.Cookie(auth.SessionCookie)
		if err := service.Logout(c.Request.Context(), cookie); err != nil {
			handleError(c, err)
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(auth.SessionCookie, "", -1, "/", "", cfg.SecureCookies, true)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func Me() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"principal": CurrentPrincipal(c)})
	}
}

func CSRF(service *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal := CurrentPrincipal(c)
		token, err := service.RotateCSRF(c.Request.Context(), principal.SessionID)
		if err != nil {
			handleError(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"csrfToken": token, "expiresIn": int(time.Hour.Seconds())})
	}
}
