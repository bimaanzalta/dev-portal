package worklogs

import (
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(worklog *TicketWorklog) error {
	return r.db.Create(worklog).Error
}

func (r *Repository) FindByTicketID(ticketID uint) ([]TicketWorklog, error) {
	var worklogList []TicketWorklog
	err := r.db.Preload("Developer").Where("ticket_id = ?", ticketID).Order("work_date DESC").Find(&worklogList).Error
	return worklogList, err
}

func (r *Repository) FindByDeveloperID(developerID uint) ([]TicketWorklog, error) {
	var worklogList []TicketWorklog
	err := r.db.Preload("Developer").Where("developer_id = ?", developerID).Order("work_date DESC").Find(&worklogList).Error
	return worklogList, err
}

func (r *Repository) SumDurationByDeveloper(developerID uint, from, to time.Time) (int, error) {
	var total struct{ Sum int }
	err := r.db.Model(&TicketWorklog{}).
		Select("COALESCE(SUM(duration_minutes), 0) as sum").
		Where("developer_id = ? AND work_date BETWEEN ? AND ?", developerID, from, to).
		Scan(&total).Error
	return total.Sum, err
}

func (r *Repository) SumDurationByTicket(ticketID uint) (int, error) {
	var total struct{ Sum int }
	err := r.db.Model(&TicketWorklog{}).
		Select("COALESCE(SUM(duration_minutes), 0) as sum").
		Where("ticket_id = ?", ticketID).
		Scan(&total).Error
	return total.Sum, err
}
