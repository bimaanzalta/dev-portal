package users

type ApproveRequest struct {
	RoleID uint `json:"role_id" binding:"required"`
}

type CreateUserRequest struct {
	Name       string `json:"name" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required,min=8"`
	RoleSlug   string `json:"role_slug" binding:"required"`
	ProjectIDs []uint `json:"project_ids"`
}

type SyncProjectsRequest struct {
	ProjectIDs []uint `json:"project_ids" binding:"required"`
}

// ProjectSummary is a lightweight project representation returned in user context.
type ProjectSummary struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type SetPasswordRequest struct {
	Password string `json:"password" binding:"required,min=8"`
}

type UpdateDiscordRequest struct {
	DiscordUserID   *string `json:"discord_user_id"`
	DiscordUsername *string `json:"discord_username"`
}

type UserResponse struct {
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
	CreatedAt       string  `json:"created_at"`
}

func ToUserResponse(user *User) UserResponse {
	resp := UserResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		AvatarURL:       user.AvatarURL,
		Status:          user.Status,
		RoleID:          user.RoleID,
		GitHubUsername:  user.GitHubUsername,
		DiscordUserID:   user.DiscordUserID,
		DiscordUsername: user.DiscordUsername,
		CreatedAt:       user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
	if user.Role != nil {
		resp.RoleName = &user.Role.Name
		resp.RoleSlug = &user.Role.Slug
	}
	return resp
}

func ToUserResponseList(userList []User) []UserResponse {
	responses := make([]UserResponse, len(userList))
	for i, u := range userList {
		responses[i] = ToUserResponse(&u)
	}
	return responses
}
