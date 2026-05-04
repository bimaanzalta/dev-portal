package auth

import (
	"net/http"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/modules/users"
	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	cfg     *config.Config
}

func NewHandler(service *Service, cfg *config.Config) *Handler {
	return &Handler{service: service, cfg: cfg}
}

func (h *Handler) GitHubLogin(c *gin.Context) {
	url := h.service.GetGitHubAuthURL()
	c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *Handler) GitHubCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/login?error=no_code")
		return
	}

	tokenResp, err := h.service.ExchangeCodeForToken(code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/login?error=token_exchange_failed")
		return
	}

	ghUser, err := h.service.GetGitHubUser(tokenResp.AccessToken)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/login?error=github_user_failed")
		return
	}

	user, token, err := h.service.HandleGitHubCallback(ghUser)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/login?error=callback_failed")
		return
	}

	// Set HTTP-only cookie
	secure := h.cfg.App.Env == "production"
	c.SetCookie("token", token, 86400, "/", h.cfg.JWT.CookieDomain, secure, true)

	// Redirect based on user status
	switch user.Status {
	case users.StatusActive:
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+dashboardPath(user))
	case users.StatusPendingApproval:
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/auth/waiting-approval")
	case users.StatusRejected:
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/auth/rejected")
	case users.StatusSuspended:
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/auth/suspended")
	default:
		c.Redirect(http.StatusTemporaryRedirect, h.cfg.Frontend.URL+"/login")
	}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Identifier and password are required", nil)
		return
	}

	user, token, err := h.service.Login(req.Identifier, req.Password)
	if err != nil {
		response.Unauthorized(c, err.Error())
		return
	}

	secure := h.cfg.App.Env == "production"
	c.SetCookie("token", token, 86400, "/", h.cfg.JWT.CookieDomain, secure, true)

	// Return user info so the frontend knows where to redirect
	var roleSlug string
	if user.Role != nil {
		roleSlug = user.Role.Slug
	}
	response.Success(c, "Login successful", gin.H{
		"role_slug": roleSlug,
		"status":    user.Status,
	})
}

func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	me, err := h.service.GetCurrentUser(userID.(uint))
	if err != nil {
		response.NotFound(c, "User not found")
		return
	}

	// Auto-refresh the JWT if role or status has changed since the token was issued.
	// This handles approved users whose old token still carries role_id=0 and
	// status="pending_approval" — they get an up-to-date token transparently.
	jwtRoleID, _ := c.Get("role_id")
	jwtStatus, _ := c.Get("user_status")

	var dbRoleID uint
	if me.RoleID != nil {
		dbRoleID = *me.RoleID
	}

	if jwtRoleID.(uint) != dbRoleID || jwtStatus.(string) != me.Status {
		if token, tokenErr := h.service.IssueToken(me.ID, dbRoleID, me.Status); tokenErr == nil {
			secure := h.cfg.App.Env == "production"
			c.SetCookie("token", token, 86400, "/", h.cfg.JWT.CookieDomain, secure, true)
		}
	}

	response.Success(c, "User retrieved", me)
}

func (h *Handler) Logout(c *gin.Context) {
	c.SetCookie("token", "", -1, "/", h.cfg.JWT.CookieDomain, false, true)
	response.Success(c, "Logged out successfully", nil)
}

// dashboardPath returns the frontend dashboard path for an active user based on their role.
func dashboardPath(user *users.User) string {
	if user.Role == nil {
		return "/dashboard"
	}
	switch user.Role.Slug {
	case "client":
		return "/client/dashboard"
	case "reporter":
		return "/reporter/dashboard"
	default:
		return "/dashboard"
	}
}
