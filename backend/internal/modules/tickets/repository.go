package tickets

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ticket *Ticket) error {
	return r.db.Create(ticket).Error
}

func (r *Repository) Update(ticket *Ticket) error {
	return r.db.Save(ticket).Error
}

func (r *Repository) FindByID(id uint) (*Ticket, error) {
	var ticket Ticket
	err := r.db.Preload("Project").Preload("Creator").Preload("PrimaryAssignee").Preload("Assignees.Developer").First(&ticket, id).Error
	return &ticket, err
}

func (r *Repository) FindByTicketNumber(ticketNumber string) (*Ticket, error) {
	var ticket Ticket
	err := r.db.Preload("Project").Preload("Creator").Preload("PrimaryAssignee").Preload("Assignees.Developer").
		Where("ticket_number = ?", ticketNumber).First(&ticket).Error
	return &ticket, err
}

func (r *Repository) FindAll(projectID *uint, status, priority, ticketType string, assigneeID *uint, createdBy *uint) ([]Ticket, error) {
	query := r.db.Preload("Project").Preload("Creator").Preload("PrimaryAssignee").Order("created_at DESC")

	if projectID != nil {
		query = query.Where("project_id = ?", *projectID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}
	if ticketType != "" {
		query = query.Where("type = ?", ticketType)
	}
	if assigneeID != nil {
		query = query.Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?)", *assigneeID)
	}
	if createdBy != nil {
		query = query.Where("created_by = ?", *createdBy)
	}

	var tickets []Ticket
	err := query.Find(&tickets).Error
	return tickets, err
}

func (r *Repository) GenerateTicketNumber(projectID uint) (string, error) {
	var count int64
	r.db.Model(&Ticket{}).Where("project_id = ?", projectID).Count(&count)
	return fmt.Sprintf("TKT-%d-%04d", projectID, count+1), nil
}

func (r *Repository) AddAssignee(assignee *TicketAssignee) error {
	return r.db.Create(assignee).Error
}

func (r *Repository) RemoveAssignee(ticketID, developerID uint) error {
	return r.db.Where("ticket_id = ? AND developer_id = ?", ticketID, developerID).Delete(&TicketAssignee{}).Error
}

func (r *Repository) FindAssignees(ticketID uint) ([]TicketAssignee, error) {
	var assignees []TicketAssignee
	err := r.db.Preload("Developer").Where("ticket_id = ?", ticketID).Find(&assignees).Error
	return assignees, err
}

func (r *Repository) IsAssignee(ticketID, developerID uint) bool {
	var count int64
	r.db.Model(&TicketAssignee{}).Where("ticket_id = ? AND developer_id = ?", ticketID, developerID).Count(&count)
	return count > 0
}

func (r *Repository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&Ticket{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *Repository) CountByPriority(priority string) (int64, error) {
	var count int64
	err := r.db.Model(&Ticket{}).Where("priority = ?", priority).Count(&count).Error
	return count, err
}

func (r *Repository) CountUnassigned() (int64, error) {
	var count int64
	err := r.db.Model(&Ticket{}).Where("primary_assignee_id IS NULL AND status NOT IN ?", []string{"closed", "resolved"}).Count(&count).Error
	return count, err
}

func (r *Repository) CountOverdue() (int64, error) {
	var count int64
	err := r.db.Model(&Ticket{}).Where("due_date < ? AND status NOT IN ?", time.Now(), []string{"closed", "resolved"}).Count(&count).Error
	return count, err
}

func (r *Repository) CountActiveByDeveloper(developerID uint) (int64, error) {
	var count int64
	err := r.db.Model(&Ticket{}).
		Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status NOT IN ?",
			developerID, []string{"closed", "resolved"}).
		Count(&count).Error
	return count, err
}

func (r *Repository) FindByDeveloper(developerID uint) ([]Ticket, error) {
	var tickets []Ticket
	err := r.db.Preload("Project").Preload("Creator").Preload("PrimaryAssignee").
		Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?)", developerID).
		Order("created_at DESC").Find(&tickets).Error
	return tickets, err
}
