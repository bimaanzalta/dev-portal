package discord

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dev-portal/backend/internal/pkg/constants"
	"github.com/dev-portal/backend/internal/pkg/logger"
)

type Service struct {
	repo             *Repository
	globalWebhookURL string
}

func NewService(repo *Repository, globalWebhookURL string) *Service {
	return &Service{repo: repo, globalWebhookURL: globalWebhookURL}
}

type DiscordMessage struct {
	Content string `json:"content"`
}

func (s *Service) SendTicketCreatedNotification(projectID uint, ticketNumber, title, creatorName, projectName string) {
	message := fmt.Sprintf("**New Ticket Created**\n\n**%s** - %s\nProject: %s\nCreated by: %s",
		ticketNumber, title, projectName, creatorName)

	s.send(projectID, constants.DiscordEventTicketCreated, message)
}

func (s *Service) SendPublicTicketCreatedNotification(projectID uint, ticketNumber, title, projectName, guestName, guestEmail string, attachmentCount int) {
	attachmentInfo := ""
	if attachmentCount > 0 {
		attachmentInfo = fmt.Sprintf("\nAttachments: %d", attachmentCount)
	}
	guestInfo := guestName
	if guestEmail != "" {
		guestInfo = fmt.Sprintf("%s (%s)", guestName, guestEmail)
	}
	message := fmt.Sprintf("**New Public Ticket**\n\n**%s** - %s\nProject: %s\nSubmitted by: %s\nSource: Public Page%s",
		ticketNumber, title, projectName, guestInfo, attachmentInfo)
	s.send(projectID, constants.DiscordEventPublicTicketCreated, message)
}

func (s *Service) SendTicketAssignedNotification(projectID uint, ticketNumber, title string, assignees []AssigneeInfo) {
	mentions := ""
	for _, a := range assignees {
		if a.DiscordUserID != "" {
			mentions += fmt.Sprintf("<@%s> ", a.DiscordUserID)
		} else {
			mentions += fmt.Sprintf("%s ", a.Name)
		}
	}

	message := fmt.Sprintf("**Ticket Assigned**\n\n**%s** - %s\nAssigned to: %s",
		ticketNumber, title, mentions)

	s.send(projectID, constants.DiscordEventTicketAssigned, message)
}

type AssigneeInfo struct {
	Name          string
	DiscordUserID string
}

func (s *Service) send(projectID uint, eventType, message string) {
	webhookURL := s.resolveWebhookURL(projectID)
	if webhookURL == "" {
		logger.Log.Warn("no webhook URL available for Discord notification")
		return
	}

	var webhookID *uint
	notification := &DiscordNotification{
		ProjectID: &projectID,
		EventType: eventType,
		WebhookID: webhookID,
		Message:   message,
		Status:    constants.DiscordNotificationPending,
	}
	s.repo.CreateNotification(notification)

	// Send to Discord (async-safe, non-blocking)
	go s.executeWebhook(notification.ID, webhookURL, message)
}

func (s *Service) executeWebhook(notificationID uint, webhookURL, message string) {
	payload := DiscordMessage{Content: message}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(body))

	now := time.Now()
	if err != nil {
		errMsg := err.Error()
		s.repo.db.Model(&DiscordNotification{}).Where("id = ?", notificationID).Updates(map[string]interface{}{
			"status":        constants.DiscordNotificationFailed,
			"error_message": errMsg,
		})
		logger.Log.Error("discord webhook failed", "error", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		s.repo.db.Model(&DiscordNotification{}).Where("id = ?", notificationID).Updates(map[string]interface{}{
			"status":  constants.DiscordNotificationSent,
			"sent_at": now,
		})
	} else {
		errMsg := fmt.Sprintf("discord returned status %d", resp.StatusCode)
		s.repo.db.Model(&DiscordNotification{}).Where("id = ?", notificationID).Updates(map[string]interface{}{
			"status":        constants.DiscordNotificationFailed,
			"error_message": errMsg,
		})
	}
}

func (s *Service) resolveWebhookURL(projectID uint) string {
	// Try project-specific webhook first
	if projectID > 0 {
		webhook, err := s.repo.FindActiveWebhookForProject(projectID)
		if err == nil && webhook.WebhookURL != "" {
			return webhook.WebhookURL
		}
	}

	// Try global webhook from DB
	webhook, err := s.repo.FindGlobalWebhook()
	if err == nil && webhook.WebhookURL != "" {
		return webhook.WebhookURL
	}

	// Fallback to env config
	return s.globalWebhookURL
}

func (s *Service) TestWebhook(webhookID uint) error {
	webhook, err := s.repo.FindWebhookByID(webhookID)
	if err != nil {
		return fmt.Errorf("webhook not found")
	}

	payload := DiscordMessage{Content: "Dev Portal: Test notification from Discord webhook configuration."}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(webhook.WebhookURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("failed to send test message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("discord returned status %d", resp.StatusCode)
	}

	return nil
}

func (s *Service) GetAllWebhooks() ([]WebhookResponse, error) {
	webhooks, err := s.repo.FindAllWebhooks()
	if err != nil {
		return nil, err
	}

	responses := make([]WebhookResponse, len(webhooks))
	for i, w := range webhooks {
		responses[i] = WebhookResponse{
			ID:          w.ID,
			ProjectID:   w.ProjectID,
			Name:        w.Name,
			WebhookURL:  w.WebhookURL,
			ChannelName: w.ChannelName,
			IsActive:    w.IsActive,
			CreatedAt:   w.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	return responses, nil
}

func (s *Service) CreateWebhook(req *CreateWebhookRequest) (*WebhookResponse, error) {
	webhook := &DiscordWebhook{
		ProjectID:   req.ProjectID,
		Name:        req.Name,
		WebhookURL:  req.WebhookURL,
		ChannelName: req.ChannelName,
		IsActive:    true,
	}

	if err := s.repo.CreateWebhook(webhook); err != nil {
		return nil, err
	}

	return &WebhookResponse{
		ID:          webhook.ID,
		ProjectID:   webhook.ProjectID,
		Name:        webhook.Name,
		WebhookURL:  webhook.WebhookURL,
		ChannelName: webhook.ChannelName,
		IsActive:    webhook.IsActive,
		CreatedAt:   webhook.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *Service) UpdateWebhook(id uint, req *UpdateWebhookRequest) (*WebhookResponse, error) {
	webhook, err := s.repo.FindWebhookByID(id)
	if err != nil {
		return nil, fmt.Errorf("webhook not found")
	}

	if req.Name != nil {
		webhook.Name = *req.Name
	}
	if req.WebhookURL != nil {
		webhook.WebhookURL = *req.WebhookURL
	}
	if req.ChannelName != nil {
		webhook.ChannelName = req.ChannelName
	}
	if req.IsActive != nil {
		webhook.IsActive = *req.IsActive
	}

	if err := s.repo.UpdateWebhook(webhook); err != nil {
		return nil, err
	}

	return &WebhookResponse{
		ID:          webhook.ID,
		ProjectID:   webhook.ProjectID,
		Name:        webhook.Name,
		WebhookURL:  webhook.WebhookURL,
		ChannelName: webhook.ChannelName,
		IsActive:    webhook.IsActive,
		CreatedAt:   webhook.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}
