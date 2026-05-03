package discord

type CreateWebhookRequest struct {
	ProjectID   *uint  `json:"project_id"`
	Name        string `json:"name" binding:"required"`
	WebhookURL  string `json:"webhook_url" binding:"required"`
	ChannelName *string `json:"channel_name"`
}

type UpdateWebhookRequest struct {
	Name        *string `json:"name"`
	WebhookURL  *string `json:"webhook_url"`
	ChannelName *string `json:"channel_name"`
	IsActive    *bool   `json:"is_active"`
}

type WebhookResponse struct {
	ID          uint    `json:"id"`
	ProjectID   *uint   `json:"project_id"`
	Name        string  `json:"name"`
	WebhookURL  string  `json:"webhook_url"`
	ChannelName *string `json:"channel_name"`
	IsActive    bool    `json:"is_active"`
	CreatedAt   string  `json:"created_at"`
}
