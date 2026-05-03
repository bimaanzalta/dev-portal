package projects

import (
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(project *Project) error {
	return r.db.Create(project).Error
}

func (r *Repository) Update(project *Project) error {
	return r.db.Save(project).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&Project{}, id).Error
}

func (r *Repository) FindByID(id uint) (*Project, error) {
	var project Project
	err := r.db.Preload("Creator").First(&project, id).Error
	return &project, err
}

func (r *Repository) FindBySlug(slug string) (*Project, error) {
	var project Project
	err := r.db.Preload("Creator").Where("slug = ?", slug).First(&project).Error
	return &project, err
}

func (r *Repository) FindAll(status string) ([]Project, error) {
	query := r.db.Preload("Creator").Order("created_at DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var projects []Project
	err := query.Find(&projects).Error
	return projects, err
}

func (r *Repository) SlugExists(slug string) bool {
	var count int64
	r.db.Model(&Project{}).Where("slug = ?", slug).Count(&count)
	return count > 0
}

func (r *Repository) AddDeveloper(pd *ProjectDeveloper) error {
	return r.db.Create(pd).Error
}

func (r *Repository) RemoveDeveloper(projectID, developerID uint) error {
	return r.db.Where("project_id = ? AND developer_id = ?", projectID, developerID).Delete(&ProjectDeveloper{}).Error
}

func (r *Repository) FindDevelopers(projectID uint) ([]ProjectDeveloper, error) {
	var developers []ProjectDeveloper
	err := r.db.Preload("Developer").Where("project_id = ?", projectID).Find(&developers).Error
	return developers, err
}

func (r *Repository) IsDeveloperInProject(projectID, developerID uint) bool {
	var count int64
	r.db.Model(&ProjectDeveloper{}).Where("project_id = ? AND developer_id = ?", projectID, developerID).Count(&count)
	return count > 0
}

func (r *Repository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&Project{}).Where("status = ?", status).Count(&count).Error
	return count, err
}
