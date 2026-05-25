package tasks

import "time"

// --- Request DTOs ---

type CreateTaskRequest struct {
	Title            string  `json:"title"             form:"title"              binding:"required"`
	Description      *string `json:"description"       form:"description"`
	Priority         string  `json:"priority"          form:"priority"           binding:"required"`
	Status           string  `json:"status"            form:"status"`
	ProjectID        *uint   `json:"project_id"        form:"project_id"`
	OwnerID          *uint   `json:"owner_id"          form:"owner_id"`
	StartDate        *string `json:"start_date"        form:"start_date"`
	EndDate          *string `json:"end_date"          form:"end_date"`
	Notes            *string `json:"notes"             form:"notes"`
	DiscordThreadURL *string `json:"discord_thread_url" form:"discord_thread_url"`
	Source           *string `json:"source"            form:"source"`
}

type UpdateTaskRequest struct {
	Title            *string `json:"title"`
	Description      *string `json:"description"`
	Priority         *string `json:"priority"`
	Status           *string `json:"status"`
	ProjectID        *uint   `json:"project_id"`
	OwnerID          *uint   `json:"owner_id"`
	StartDate        *string `json:"start_date"`
	EndDate          *string `json:"end_date"`
	Notes            *string `json:"notes"`
	DiscordThreadURL *string `json:"discord_thread_url"`
	Source           *string `json:"source"`
}

type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type UpdateTaskOwnerRequest struct {
	OwnerID *uint `json:"owner_id"`
}

type UpdateTaskPriorityRequest struct {
	Priority string `json:"priority" binding:"required"`
}

// --- Response DTOs ---

type TaskResponse struct {
	ID               uint    `json:"id"`
	Title            string  `json:"title"`
	Description      *string `json:"description"`
	Priority         string  `json:"priority"`
	Status           string  `json:"status"`
	ProjectID        *uint   `json:"project_id"`
	ProjectName      *string `json:"project_name"`
	OwnerID          *uint   `json:"owner_id"`
	OwnerName        *string `json:"owner_name"`
	CreatedBy        uint    `json:"created_by"`
	CreatorName      string  `json:"creator_name"`
	StartDate        *string `json:"start_date"`
	EndDate          *string `json:"end_date"`
	CompletedDate    *string `json:"completed_date"`
	Notes            *string `json:"notes"`
	DiscordThreadURL *string `json:"discord_thread_url"`
	Source           *string `json:"source"`
	IsOverdue        bool    `json:"is_overdue"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

func ToTaskResponse(t *DeveloperTask) TaskResponse {
	resp := TaskResponse{
		ID:               t.ID,
		Title:            t.Title,
		Description:      t.Description,
		Priority:         t.Priority,
		Status:           t.Status,
		ProjectID:        t.ProjectID,
		OwnerID:          t.OwnerID,
		CreatedBy:        t.CreatedBy,
		CreatorName:      t.Creator.Name,
		Notes:            t.Notes,
		DiscordThreadURL: t.DiscordThreadURL,
		Source:           t.Source,
		CreatedAt:        t.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:        t.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}

	if t.Project != nil {
		resp.ProjectName = &t.Project.Name
	}
	if t.Owner != nil {
		resp.OwnerName = &t.Owner.Name
	}
	if t.StartDate != nil {
		s := t.StartDate.Format("2006-01-02")
		resp.StartDate = &s
	}
	if t.EndDate != nil {
		e := t.EndDate.Format("2006-01-02")
		resp.EndDate = &e
	}
	if t.CompletedDate != nil {
		c := t.CompletedDate.Format("2006-01-02")
		resp.CompletedDate = &c
	}

	// Task is overdue if end_date is past and status is not completed/cancelled
	if t.EndDate != nil && t.EndDate.Before(time.Now()) &&
		t.Status != "completed" && t.Status != "cancelled" {
		resp.IsOverdue = true
	}

	return resp
}

func ToTaskResponseList(list []DeveloperTask) []TaskResponse {
	result := make([]TaskResponse, len(list))
	for i, t := range list {
		result[i] = ToTaskResponse(&t)
	}
	return result
}

type TaskAttachmentResponse struct {
	ID           uint   `json:"id"`
	TaskID       uint   `json:"task_id"`
	OriginalName string `json:"original_name"`
	FileExt      string `json:"file_ext"`
	MimeType     string `json:"mime_type"`
	FileSize     int64  `json:"file_size"`
	UploaderID   uint   `json:"uploader_id"`
	UploaderName string `json:"uploader_name"`
	CreatedAt    string `json:"created_at"`
}

func ToTaskAttachmentResponse(a *TaskAttachment) TaskAttachmentResponse {
	return TaskAttachmentResponse{
		ID:           a.ID,
		TaskID:       a.TaskID,
		OriginalName: a.OriginalName,
		FileExt:      a.FileExt,
		MimeType:     a.MimeType,
		FileSize:     a.FileSize,
		UploaderID:   a.UploadedBy,
		UploaderName: a.Uploader.Name,
		CreatedAt:    a.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func ToTaskAttachmentResponseList(list []TaskAttachment) []TaskAttachmentResponse {
	result := make([]TaskAttachmentResponse, len(list))
	for i, a := range list {
		result[i] = ToTaskAttachmentResponse(&a)
	}
	return result
}
