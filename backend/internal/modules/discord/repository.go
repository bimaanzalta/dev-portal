package discord

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateWebhook(webhook *DiscordWebhook) error {
	return r.db.Create(webhook).Error
}

func (r *Repository) UpdateWebhook(webhook *DiscordWebhook) error {
	return r.db.Save(webhook).Error
}

func (r *Repository) FindWebhookByID(id uint) (*DiscordWebhook, error) {
	var webhook DiscordWebhook
	err := r.db.First(&webhook, id).Error
	return &webhook, err
}

func (r *Repository) FindAllWebhooks() ([]DiscordWebhook, error) {
	var webhooks []DiscordWebhook
	err := r.db.Order("created_at DESC").Find(&webhooks).Error
	return webhooks, err
}

func (r *Repository) FindActiveWebhookForProject(projectID uint) (*DiscordWebhook, error) {
	var webhook DiscordWebhook
	err := r.db.Where("project_id = ? AND is_active = ?", projectID, true).First(&webhook).Error
	return &webhook, err
}

func (r *Repository) FindGlobalWebhook() (*DiscordWebhook, error) {
	var webhook DiscordWebhook
	err := r.db.Where("project_id IS NULL AND is_active = ?", true).First(&webhook).Error
	return &webhook, err
}

func (r *Repository) CreateNotification(notification *DiscordNotification) error {
	return r.db.Create(notification).Error
}
