package comments

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(comment *TicketComment) error {
	return r.db.Create(comment).Error
}

func (r *Repository) FindByTicketID(ticketID uint, includeInternal bool) ([]TicketComment, error) {
	query := r.db.Preload("User").Where("ticket_id = ?", ticketID).Order("created_at ASC")
	if !includeInternal {
		query = query.Where("visibility = ?", VisibilityPublic)
	}
	var commentList []TicketComment
	err := query.Find(&commentList).Error
	return commentList, err
}
