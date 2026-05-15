package projects

import "time"

type CreateProjectRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
	ClientName  *string `json:"client_name"`
	Status      string  `json:"status" binding:"required"`
	Priority    string  `json:"priority" binding:"required"`
	StartDate   *string `json:"start_date"`
	Deadline    *string `json:"deadline"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	ClientName  *string `json:"client_name"`
	Status      *string `json:"status"`
	Priority    *string `json:"priority"`
	StartDate   *string `json:"start_date"`
	Deadline    *string `json:"deadline"`

	// Public ticket submission settings
	PublicTicketEnabled        *bool   `json:"public_ticket_enabled"`
	PublicTicketTitle          *string `json:"public_ticket_title"`
	PublicTicketDescription    *string `json:"public_ticket_description"`
	PublicTicketSuccessMessage *string `json:"public_ticket_success_message"`
}

type AddDeveloperRequest struct {
	DeveloperID   uint   `json:"developer_id" binding:"required"`
	RoleInProject string `json:"role_in_project"`
}

type AddClientRequest struct {
	ClientID uint `json:"client_id" binding:"required"`
}

type ProjectClientResponse struct {
	ID        uint    `json:"id"`
	ClientID  uint    `json:"client_id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	AvatarURL *string `json:"avatar_url"`
	Username  *string `json:"username"`
}

type ProjectResponse struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description *string    `json:"description"`
	ClientName  *string    `json:"client_name"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *time.Time `json:"start_date"`
	Deadline    *time.Time `json:"deadline"`
	CreatedBy   uint       `json:"created_by"`
	CreatorName string     `json:"creator_name"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`

	// Public ticket submission
	PublicTicketEnabled        bool    `json:"public_ticket_enabled"`
	PublicTicketTitle          *string `json:"public_ticket_title"`
	PublicTicketDescription    *string `json:"public_ticket_description"`
	PublicTicketSuccessMessage *string `json:"public_ticket_success_message"`
}

type ProjectDetailResponse struct {
	ProjectResponse
	Developers []ProjectDeveloperResponse `json:"developers"`
}

type ProjectDeveloperResponse struct {
	ID            uint   `json:"id"`
	DeveloperID   uint   `json:"developer_id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	AvatarURL     *string `json:"avatar_url"`
	RoleInProject string `json:"role_in_project"`
	JoinedAt      string `json:"joined_at"`
}

func ToProjectResponse(p *Project) ProjectResponse {
	return ProjectResponse{
		ID:                         p.ID,
		Name:                       p.Name,
		Slug:                       p.Slug,
		Description:                p.Description,
		ClientName:                 p.ClientName,
		Status:                     p.Status,
		Priority:                   p.Priority,
		StartDate:                  p.StartDate,
		Deadline:                   p.Deadline,
		CreatedBy:                  p.CreatedBy,
		CreatorName:                p.Creator.Name,
		CreatedAt:                  p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:                  p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		PublicTicketEnabled:        p.PublicTicketEnabled,
		PublicTicketTitle:          p.PublicTicketTitle,
		PublicTicketDescription:    p.PublicTicketDescription,
		PublicTicketSuccessMessage: p.PublicTicketSuccessMessage,
	}
}

func ToProjectResponseList(projects []Project) []ProjectResponse {
	responses := make([]ProjectResponse, len(projects))
	for i, p := range projects {
		responses[i] = ToProjectResponse(&p)
	}
	return responses
}
