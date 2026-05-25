package tasks_test

import (
	"errors"
	"testing"
	"time"

	"github.com/dev-portal/backend/internal/modules/tasks"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
)

var errNotFound = errors.New("record not found")

// --- stub repository ---

type stubRepo struct {
	store map[uint]*tasks.DeveloperTask
	seq   uint
}

func newStubRepo() *stubRepo {
	return &stubRepo{store: map[uint]*tasks.DeveloperTask{}}
}

func (r *stubRepo) Create(t *tasks.DeveloperTask) error {
	r.seq++
	t.ID = r.seq
	r.store[t.ID] = t
	return nil
}

func (r *stubRepo) Update(t *tasks.DeveloperTask) error {
	r.store[t.ID] = t
	return nil
}

func (r *stubRepo) Delete(id uint) error {
	delete(r.store, id)
	return nil
}

func (r *stubRepo) FindByID(id uint) (*tasks.DeveloperTask, error) {
	if t, ok := r.store[id]; ok {
		return t, nil
	}
	return nil, errNotFound
}

func (r *stubRepo) FindAll(_ *uint, _ *uint, _, _ string) ([]tasks.DeveloperTask, error) {
	list := make([]tasks.DeveloperTask, 0, len(r.store))
	for _, t := range r.store {
		list = append(list, *t)
	}
	return list, nil
}

func (r *stubRepo) FindByOwnerOrCreator(userID uint, _, _ string) ([]tasks.DeveloperTask, error) {
	var list []tasks.DeveloperTask
	for _, t := range r.store {
		if (t.OwnerID != nil && *t.OwnerID == userID) || t.CreatedBy == userID {
			list = append(list, *t)
		}
	}
	return list, nil
}

// Stub attachment methods — unused by existing tests but required by the interface.
func (r *stubRepo) CreateAttachment(_ *tasks.TaskAttachment) error              { return nil }
func (r *stubRepo) FindAttachmentsByTaskID(_ uint) ([]tasks.TaskAttachment, error) { return nil, nil }
func (r *stubRepo) FindAttachmentByID(_ uint) (*tasks.TaskAttachment, error)    { return nil, errNotFound }
func (r *stubRepo) SoftDeleteAttachment(_ uint) error                            { return nil }
func (r *stubRepo) CountAttachmentsByTaskID(_ uint) (int64, error)               { return 0, nil }

func ownerID(id uint) *uint { return &id }

// --- tests ---

func TestCreate_ValidRequest(t *testing.T) {
	svc := tasks.NewService(newStubRepo(), nil, 10)
	req := &tasks.CreateTaskRequest{
		Title:    "Fix login bug",
		Priority: "p1",
	}
	resp, err := svc.Create(req, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Title != req.Title {
		t.Errorf("expected title %q, got %q", req.Title, resp.Title)
	}
	if resp.Status != "todo" {
		t.Errorf("expected default status todo, got %s", resp.Status)
	}
}

func TestCreate_InvalidPriority(t *testing.T) {
	svc := tasks.NewService(newStubRepo(), nil, 10)
	req := &tasks.CreateTaskRequest{Title: "Bad priority", Priority: "urgent"}
	_, err := svc.Create(req, 1)
	if err == nil {
		t.Fatal("expected error for invalid priority")
	}
}

func TestCreate_CompletedDateAutoSet(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)
	req := &tasks.CreateTaskRequest{
		Title:    "Already done",
		Priority: "p2",
		Status:   "completed",
	}
	resp, err := svc.Create(req, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.CompletedDate == nil {
		t.Error("expected completed_date to be auto-set when status is completed")
	}
}

func TestUpdateStatus_ManagerCanUpdateAnyTask(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	owID := uint(99) // some other user
	task := &tasks.DeveloperTask{Title: "Task", Priority: "p1", Status: "todo", OwnerID: &owID, CreatedBy: 99}
	repo.Create(task)

	resp, err := svc.UpdateStatus(task.ID, "in_progress", 1, "lead_developer")
	if err != nil {
		t.Fatalf("manager should be able to update any task, got: %v", err)
	}
	if resp.Status != "in_progress" {
		t.Errorf("expected in_progress, got %s", resp.Status)
	}
}

func TestUpdateStatus_DeveloperCanUpdateOwnTask(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	devID := uint(5)
	task := &tasks.DeveloperTask{Title: "My task", Priority: "p2", Status: "todo", OwnerID: &devID, CreatedBy: 5}
	repo.Create(task)

	resp, err := svc.UpdateStatus(task.ID, "in_progress", devID, "developer")
	if err != nil {
		t.Fatalf("developer should update their own task, got: %v", err)
	}
	if resp.Status != "in_progress" {
		t.Errorf("expected in_progress, got %s", resp.Status)
	}
}

func TestUpdateStatus_DeveloperCannotUpdateOthersTask(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	owID := uint(10)
	task := &tasks.DeveloperTask{Title: "Someone else's task", Priority: "p2", Status: "todo", OwnerID: &owID, CreatedBy: 10}
	repo.Create(task)

	_, err := svc.UpdateStatus(task.ID, "in_progress", 5 /* different user */, "developer")
	if !errors.Is(err, apperrors.ErrForbidden) {
		t.Errorf("expected ErrForbidden, got: %v", err)
	}
}

func TestUpdateStatus_CompletedDateAutoSet(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	devID := uint(3)
	task := &tasks.DeveloperTask{Title: "Task", Priority: "p0", Status: "in_progress", OwnerID: &devID, CreatedBy: 3}
	repo.Create(task)

	resp, err := svc.UpdateStatus(task.ID, "completed", devID, "developer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.CompletedDate == nil {
		t.Error("expected completed_date to be set when status transitions to completed")
	}
}

func TestUpdateStatus_CompletedDateClearedOnReopen(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	now := time.Now()
	devID := uint(3)
	task := &tasks.DeveloperTask{
		Title:         "Completed task",
		Priority:      "p1",
		Status:        "completed",
		CompletedDate: &now,
		OwnerID:       &devID,
		CreatedBy:     3,
	}
	repo.Create(task)

	resp, err := svc.UpdateStatus(task.ID, "in_progress", devID, "developer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.CompletedDate != nil {
		t.Error("expected completed_date to be cleared when task moves out of completed")
	}
}

func TestUpdatePriority_DeveloperForbidden(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	task := &tasks.DeveloperTask{Title: "Task", Priority: "p2", Status: "todo", CreatedBy: 1}
	repo.Create(task)

	_, err := svc.UpdatePriority(task.ID, "p0", "developer")
	if !errors.Is(err, apperrors.ErrForbidden) {
		t.Errorf("expected ErrForbidden for developer updating priority, got: %v", err)
	}
}

func TestUpdateOwner_DeveloperForbidden(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	task := &tasks.DeveloperTask{Title: "Task", Priority: "p1", Status: "todo", CreatedBy: 1}
	repo.Create(task)

	newOwner := uint(7)
	_, err := svc.UpdateOwner(task.ID, &newOwner, "developer")
	if !errors.Is(err, apperrors.ErrForbidden) {
		t.Errorf("expected ErrForbidden for developer updating owner, got: %v", err)
	}
}

func TestDelete_ManagerCanDelete(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	task := &tasks.DeveloperTask{Title: "Delete me", Priority: "p3", Status: "todo", CreatedBy: 1}
	repo.Create(task)

	if err := svc.Delete(task.ID, "project_manager"); err != nil {
		t.Fatalf("manager should delete tasks, got: %v", err)
	}
}

func TestDelete_DeveloperForbidden(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	task := &tasks.DeveloperTask{Title: "Task", Priority: "p2", Status: "todo", CreatedBy: 1}
	repo.Create(task)

	if err := svc.Delete(task.ID, "developer"); !errors.Is(err, apperrors.ErrForbidden) {
		t.Errorf("expected ErrForbidden for developer deleting tasks, got: %v", err)
	}
}

func TestGetAll_DeveloperSeesOwnTasks(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	devID := uint(5)
	otherID := uint(9)

	// dev's task
	repo.Create(&tasks.DeveloperTask{Title: "My task", Priority: "p1", Status: "todo", OwnerID: &devID, CreatedBy: 5})
	// someone else's task
	repo.Create(&tasks.DeveloperTask{Title: "Other task", Priority: "p2", Status: "todo", OwnerID: &otherID, CreatedBy: 9})

	result, err := svc.GetAll(devID, "developer", nil, "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Errorf("developer should only see 1 task (their own), got %d", len(result))
	}
}

func TestIsOverdue(t *testing.T) {
	repo := newStubRepo()
	svc := tasks.NewService(repo, nil, 10)

	past := time.Now().AddDate(0, 0, -1)
	pastStr := past.Format("2006-01-02")

	req := &tasks.CreateTaskRequest{
		Title:    "Overdue task",
		Priority: "p0",
		EndDate:  &pastStr,
	}
	resp, err := svc.Create(req, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.IsOverdue {
		t.Error("expected task to be marked as overdue")
	}
}
