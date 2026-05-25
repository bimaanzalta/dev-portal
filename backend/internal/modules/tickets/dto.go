package tickets

import "time"

type CreateTicketRequest struct {
	ProjectID      uint    `json:"project_id" binding:"required"`
	Title          string  `json:"title" binding:"required"`
	Description    *string `json:"description"`
	Type           string  `json:"type" binding:"required"`
	Priority       string  `json:"priority"`
	DueDate        *string `json:"due_date"`
	EstimatedHours *float64 `json:"estimated_hours"`
}

type UpdateTicketRequest struct {
	Title          *string  `json:"title"`
	Description    *string  `json:"description"`
	Type           *string  `json:"type"`
	Priority       *string  `json:"priority"`
	DueDate        *string  `json:"due_date"`
	EstimatedHours *float64 `json:"estimated_hours"`
}

type AssignTicketRequest struct {
	DeveloperIDs      []uint `json:"developer_ids" binding:"required"`
	PrimaryAssigneeID *uint  `json:"primary_assignee_id"`
}

// NotifyAssignee carries the minimal developer info needed for Discord notifications.
type NotifyAssignee struct {
	Name          string
	DiscordUserID string
}

type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type UpdatePriorityRequest struct {
	Priority string `json:"priority" binding:"required"`
}

type TicketResponse struct {
	ID                uint       `json:"id"`
	TicketNumber      string     `json:"ticket_number"`
	ProjectID         uint       `json:"project_id"`
	ProjectName       string     `json:"project_name"`
	ProjectSlug       string     `json:"project_slug"`
	Title             string     `json:"title"`
	Description       *string    `json:"description"`
	Type              string     `json:"type"`
	Status            string     `json:"status"`
	Priority          string     `json:"priority"`
	Source            string     `json:"source"`
	CreatedBy         *uint      `json:"created_by"`
	CreatorName       string     `json:"creator_name"`
	PrimaryAssigneeID *uint      `json:"primary_assignee_id"`
	PrimaryAssignee   *string    `json:"primary_assignee_name"`
	DueDate           *time.Time `json:"due_date"`
	EstimatedHours    *float64   `json:"estimated_hours"`
	AssignedAt        *time.Time `json:"assigned_at"`
	StartedAt         *time.Time `json:"started_at"`
	ResolvedAt        *time.Time `json:"resolved_at"`
	ClosedAt          *time.Time `json:"closed_at"`
	CreatedAt         string     `json:"created_at"`
	UpdatedAt         string     `json:"updated_at"`
}

// GuestReporterInfo is included in TicketDetailResponse for internal roles when source=public.
type GuestReporterInfo struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

type TicketDetailResponse struct {
	TicketResponse
	Assignees     []AssigneeResponse `json:"assignees"`
	GuestReporter *GuestReporterInfo  `json:"guest_reporter,omitempty"`
}

type AssigneeResponse struct {
	ID          uint    `json:"id"`
	DeveloperID uint    `json:"developer_id"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	AvatarURL   *string `json:"avatar_url"`
	AssignedAt  string  `json:"assigned_at"`
}

func ToTicketResponse(t *Ticket) TicketResponse {
	creatorName := t.Creator.Name
	if t.CreatedBy == nil || creatorName == "" {
		creatorName = "Public Submission"
	}
	resp := TicketResponse{
		ID:                t.ID,
		TicketNumber:      t.TicketNumber,
		ProjectID:         t.ProjectID,
		Title:             t.Title,
		Description:       t.Description,
		Type:              t.Type,
		Status:            t.Status,
		Priority:          t.Priority,
		Source:            t.Source,
		CreatedBy:         t.CreatedBy,
		CreatorName:       creatorName,
		PrimaryAssigneeID: t.PrimaryAssigneeID,
		DueDate:           t.DueDate,
		EstimatedHours:    t.EstimatedHours,
		AssignedAt:        t.AssignedAt,
		StartedAt:         t.StartedAt,
		ResolvedAt:        t.ResolvedAt,
		ClosedAt:          t.ClosedAt,
		CreatedAt:         t.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:         t.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		ProjectName:       t.Project.Name,
		ProjectSlug:       t.Project.Slug,
	}
	if t.PrimaryAssignee != nil {
		resp.PrimaryAssignee = &t.PrimaryAssignee.Name
	}
	return resp
}

func ToTicketResponseList(tickets []Ticket) []TicketResponse {
	responses := make([]TicketResponse, len(tickets))
	for i, t := range tickets {
		responses[i] = ToTicketResponse(&t)
	}
	return responses
}

type AttachmentResponse struct {
	ID           uint   `json:"id"`
	TicketID     uint   `json:"ticket_id"`
	OriginalName string `json:"original_name"`
	FileExt      string `json:"file_ext"`
	MimeType     string `json:"mime_type"`
	FileSize     int64  `json:"file_size"`
	UploaderID   *uint  `json:"uploader_id"`
	UploaderName string `json:"uploader_name"`
	CreatedAt    string `json:"created_at"`
}

func ToAttachmentResponse(a *TicketAttachment) AttachmentResponse {
	return AttachmentResponse{
		ID:           a.ID,
		TicketID:     a.TicketID,
		OriginalName: a.OriginalName,
		FileExt:      a.FileExt,
		MimeType:     a.MimeType,
		FileSize:     a.FileSize,
		UploaderID:   a.UploadedBy,
		UploaderName: a.Uploader.Name,
		CreatedAt:    a.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func ToAttachmentResponseList(attachments []TicketAttachment) []AttachmentResponse {
	out := make([]AttachmentResponse, len(attachments))
	for i, a := range attachments {
		out[i] = ToAttachmentResponse(&a)
	}
	return out
}
