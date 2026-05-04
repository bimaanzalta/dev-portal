package auth

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

type GitHubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type MeResponse struct {
	ID              uint    `json:"id"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	AvatarURL       *string `json:"avatar_url"`
	Status          string  `json:"status"`
	RoleID          *uint   `json:"role_id"`
	RoleName        *string `json:"role_name"`
	RoleSlug        *string `json:"role_slug"`
	GitHubUsername  *string `json:"github_username"`
	DiscordUserID   *string `json:"discord_user_id"`
	DiscordUsername *string `json:"discord_username"`
}
