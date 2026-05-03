package worklogs

type CreateWorklogRequest struct {
	DurationMinutes int    `json:"duration_minutes" binding:"required"`
	WorkDate        string `json:"work_date" binding:"required"`
	Description     *string `json:"description"`
}

type WorklogResponse struct {
	ID              uint    `json:"id"`
	TicketID        uint    `json:"ticket_id"`
	DeveloperID     uint    `json:"developer_id"`
	DeveloperName   string  `json:"developer_name"`
	DurationMinutes int     `json:"duration_minutes"`
	WorkDate        string  `json:"work_date"`
	Description     *string `json:"description"`
	CreatedAt       string  `json:"created_at"`
}

func ToWorklogResponse(w *TicketWorklog) WorklogResponse {
	return WorklogResponse{
		ID:              w.ID,
		TicketID:        w.TicketID,
		DeveloperID:     w.DeveloperID,
		DeveloperName:   w.Developer.Name,
		DurationMinutes: w.DurationMinutes,
		WorkDate:        w.WorkDate.Format("2006-01-02"),
		Description:     w.Description,
		CreatedAt:       w.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func ToWorklogResponseList(worklogs []TicketWorklog) []WorklogResponse {
	responses := make([]WorklogResponse, len(worklogs))
	for i, w := range worklogs {
		responses[i] = ToWorklogResponse(&w)
	}
	return responses
}
