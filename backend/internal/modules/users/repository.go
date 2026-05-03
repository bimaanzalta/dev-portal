package users

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(user *User) error {
	return r.db.Create(user).Error
}

func (r *Repository) Update(user *User) error {
	return r.db.Save(user).Error
}

func (r *Repository) FindByID(id uint) (*User, error) {
	var user User
	err := r.db.First(&user, id).Error
	return &user, err
}

func (r *Repository) FindByIDWithRole(id uint) (*User, error) {
	var user User
	err := r.db.Preload("Role").First(&user, id).Error
	return &user, err
}

func (r *Repository) FindByGitHubID(githubID int64) (*User, error) {
	var user User
	err := r.db.Where("github_id = ?", githubID).First(&user).Error
	return &user, err
}

func (r *Repository) FindByEmail(email string) (*User, error) {
	var user User
	err := r.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *Repository) FindAll() ([]User, error) {
	var userList []User
	err := r.db.Preload("Role").Order("created_at DESC").Find(&userList).Error
	return userList, err
}

func (r *Repository) FindByStatus(status string) ([]User, error) {
	var userList []User
	err := r.db.Preload("Role").Where("status = ?", status).Order("created_at DESC").Find(&userList).Error
	return userList, err
}

func (r *Repository) FindDevelopers() ([]User, error) {
	var userList []User
	err := r.db.Preload("Role").
		Joins("JOIN roles ON roles.id = users.role_id").
		Where("roles.slug = ? AND users.status = ?", "developer", StatusActive).
		Find(&userList).Error
	return userList, err
}

func (r *Repository) FindActiveUsers() ([]User, error) {
	var userList []User
	err := r.db.Preload("Role").Where("status = ?", StatusActive).Order("name ASC").Find(&userList).Error
	return userList, err
}
