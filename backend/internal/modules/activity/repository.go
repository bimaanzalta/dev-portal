package activity

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(activity *TicketActivity) error {
	return r.db.Create(activity).Error
}

func (r *Repository) FindByTicketID(ticketID uint) ([]TicketActivity, error) {
	var activities []TicketActivity
	err := r.db.Preload("User").Where("ticket_id = ?", ticketID).Order("created_at DESC").Find(&activities).Error
	return activities, err
}

func (r *Repository) FindRecent(limit int) ([]TicketActivity, error) {
	var activities []TicketActivity
	err := r.db.Preload("User").Order("created_at DESC").Limit(limit).Find(&activities).Error
	return activities, err
}
