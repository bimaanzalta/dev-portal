package tasks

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

func (r *Repository) Create(task *DeveloperTask) error {
	return r.db.Create(task).Error
}

func (r *Repository) Update(task *DeveloperTask) error {
	return r.db.Save(task).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&DeveloperTask{}, id).Error
}

func (r *Repository) FindByID(id uint) (*DeveloperTask, error) {
	var task DeveloperTask
	err := r.db.
		Preload("Project").
		Preload("Owner").
		Preload("Creator").
		First(&task, id).Error
	return &task, err
}

// FindAll returns tasks with optional filters.
// ownerID restricts results to a specific owner (used for developer-scoped views).
func (r *Repository) FindAll(ownerID *uint, projectID *uint, status, priority string) ([]DeveloperTask, error) {
	query := r.db.
		Preload("Project").
		Preload("Owner").
		Preload("Creator").
		Order("created_at DESC")

	if ownerID != nil {
		query = query.Where("owner_id = ?", *ownerID)
	}
	if projectID != nil {
		query = query.Where("project_id = ?", *projectID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}

	var tasks []DeveloperTask
	err := query.Find(&tasks).Error
	return tasks, err
}

// FindByOwnerOrCreator returns tasks where the user is owner or creator.
func (r *Repository) FindByOwnerOrCreator(userID uint, status, priority string) ([]DeveloperTask, error) {
	query := r.db.
		Preload("Project").
		Preload("Owner").
		Preload("Creator").
		Where("owner_id = ? OR created_by = ?", userID, userID).
		Order("created_at DESC")

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}

	var tasks []DeveloperTask
	err := query.Find(&tasks).Error
	return tasks, err
}

// CountByStatus returns the number of non-deleted tasks with the given status.
func (r *Repository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.Model(&DeveloperTask{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

// CountByPriority returns the number of non-deleted tasks with the given priority.
func (r *Repository) CountByPriority(priority string) (int64, error) {
	var count int64
	err := r.db.Model(&DeveloperTask{}).Where("priority = ?", priority).Count(&count).Error
	return count, err
}

// CountOverdue returns non-deleted tasks whose end_date is past and status is open.
func (r *Repository) CountOverdue() (int64, error) {
	var count int64
	err := r.db.Model(&DeveloperTask{}).
		Where("end_date < ? AND status NOT IN ?", time.Now(), []string{"completed", "cancelled"}).
		Count(&count).Error
	return count, err
}

// CountCompletedThisWeek returns tasks completed in the current calendar week.
func (r *Repository) CountCompletedThisWeek() (int64, error) {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	var count int64
	err := r.db.Model(&DeveloperTask{}).
		Where("status = ? AND completed_date >= ?", "completed", weekStart).
		Count(&count).Error
	return count, err
}

// CountOpenByOwner returns non-completed/cancelled tasks for a specific owner.
func (r *Repository) CountOpenByOwner(ownerID uint) (int64, error) {
	var count int64
	err := r.db.Model(&DeveloperTask{}).
		Where("owner_id = ? AND status NOT IN ?", ownerID, []string{"completed", "cancelled"}).
		Count(&count).Error
	return count, err
}

// CountOverdueByOwner returns overdue tasks for a specific owner.
func (r *Repository) CountOverdueByOwner(ownerID uint) (int64, error) {
	var count int64
	err := r.db.Model(&DeveloperTask{}).
		Where("owner_id = ? AND end_date < ? AND status NOT IN ?",
			ownerID, time.Now(), []string{"completed", "cancelled"}).
		Count(&count).Error
	return count, err
}

// CountCompletedThisWeekByOwner returns tasks completed this week for a specific owner.
func (r *Repository) CountCompletedThisWeekByOwner(ownerID uint) (int64, error) {
	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	var count int64
	err := r.db.Model(&DeveloperTask{}).
		Where("owner_id = ? AND status = ? AND completed_date >= ?", ownerID, "completed", weekStart).
		Count(&count).Error
	return count, err
}

// CountBlockedByOwner returns blocked tasks for a specific owner.
func (r *Repository) CountBlockedByOwner(ownerID uint) (int64, error) {
	var count int64
	err := r.db.Model(&DeveloperTask{}).
		Where("owner_id = ? AND status = ?", ownerID, "blocked").
		Count(&count).Error
	return count, err
}

// --- Attachment methods ---

func (r *Repository) CreateAttachment(a *TaskAttachment) error {
	return r.db.Create(a).Error
}

func (r *Repository) FindAttachmentsByTaskID(taskID uint) ([]TaskAttachment, error) {
	var list []TaskAttachment
	err := r.db.Preload("Uploader").Where("task_id = ?", taskID).Order("created_at ASC").Find(&list).Error
	return list, err
}

func (r *Repository) FindAttachmentByID(id uint) (*TaskAttachment, error) {
	var a TaskAttachment
	err := r.db.Preload("Uploader").First(&a, id).Error
	return &a, err
}

func (r *Repository) SoftDeleteAttachment(id uint) error {
	return r.db.Delete(&TaskAttachment{}, id).Error
}

func (r *Repository) CountAttachmentsByTaskID(taskID uint) (int64, error) {
	var count int64
	err := r.db.Model(&TaskAttachment{}).Where("task_id = ?", taskID).Count(&count).Error
	return count, err
}
