package roles

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAll() ([]Role, error) {
	var roleList []Role
	err := r.db.Order("id ASC").Find(&roleList).Error
	return roleList, err
}

func (r *Repository) FindByID(id uint) (*Role, error) {
	var role Role
	err := r.db.First(&role, id).Error
	return &role, err
}

func (r *Repository) FindBySlug(slug string) (*Role, error) {
	var role Role
	err := r.db.Where("slug = ?", slug).First(&role).Error
	return &role, err
}

func (r *Repository) Create(role *Role) error {
	return r.db.Create(role).Error
}
