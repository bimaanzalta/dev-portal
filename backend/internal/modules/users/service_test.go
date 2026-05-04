package users_test

import (
	"errors"
	"testing"

	"github.com/dev-portal/backend/internal/modules/roles"
	"github.com/dev-portal/backend/internal/modules/users"
	"golang.org/x/crypto/bcrypt"
)

var errNotFound = errors.New("record not found")

// stubRepo implements just enough of users.Repository for unit tests.
type stubRepo struct {
	store map[uint]*users.User
	seq   uint
	roles map[string]*roles.Role
}

func newStubRepo() *stubRepo {
	r := &stubRepo{
		store: map[uint]*users.User{},
		roles: map[string]*roles.Role{
			"client":   {ID: 5, Name: "Client", Slug: "client"},
			"reporter": {ID: 4, Name: "Reporter", Slug: "reporter"},
		},
	}
	return r
}

func (r *stubRepo) addUser(u *users.User) {
	r.seq++
	if u.ID == 0 {
		u.ID = r.seq
	}
	r.store[u.ID] = u
}

func (r *stubRepo) Create(u *users.User) error {
	r.seq++
	u.ID = r.seq
	r.store[u.ID] = u
	return nil
}

func (r *stubRepo) Update(u *users.User) error {
	r.store[u.ID] = u
	return nil
}

func (r *stubRepo) FindByID(id uint) (*users.User, error) {
	if u, ok := r.store[id]; ok {
		return u, nil
	}
	return nil, errNotFound
}

func (r *stubRepo) FindByIDWithRole(id uint) (*users.User, error) {
	if u, ok := r.store[id]; ok {
		return u, nil
	}
	return nil, errNotFound
}

func (r *stubRepo) FindByGitHubID(_ int64) (*users.User, error) { return nil, errNotFound }

func (r *stubRepo) FindByEmail(_ string) (*users.User, error) { return nil, errNotFound }

func (r *stubRepo) FindAll() ([]users.User, error) {
	list := make([]users.User, 0, len(r.store))
	for _, u := range r.store {
		list = append(list, *u)
	}
	return list, nil
}

func (r *stubRepo) FindByStatus(status string) ([]users.User, error) {
	var list []users.User
	for _, u := range r.store {
		if u.Status == status {
			list = append(list, *u)
		}
	}
	return list, nil
}

func (r *stubRepo) FindDevelopers() ([]users.User, error) { return nil, nil }

func (r *stubRepo) FindActiveUsers() ([]users.User, error) { return nil, nil }

func (r *stubRepo) FindByUsername(_ string) (*users.User, error) { return nil, errNotFound }

func (r *stubRepo) FindByEmailOrUsername(_ string) (*users.User, error) { return nil, errNotFound }

func (r *stubRepo) FindRoleBySlug(slug string) (*roles.Role, error) {
	if role, ok := r.roles[slug]; ok {
		return role, nil
	}
	return nil, errNotFound
}

func (r *stubRepo) Delete(_ uint) error { return nil }

func ptr[T any](v T) *T { return &v }

// --- tests ---

func TestApproveUser_Success(t *testing.T) {
	repo := newStubRepo()
	u := &users.User{Email: "pending@test.com", Status: users.StatusPendingApproval}
	repo.addUser(u)

	svc := users.NewService(repo, nil)
	if err := svc.ApproveUser(u.ID, 1, 99); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	updated := repo.store[u.ID]
	if updated.Status != users.StatusActive {
		t.Errorf("expected active, got %s", updated.Status)
	}
	if updated.RoleID == nil || *updated.RoleID != 1 {
		t.Error("expected role_id to be set")
	}
}

func TestApproveUser_NotPending(t *testing.T) {
	repo := newStubRepo()
	u := &users.User{Email: "active@test.com", Status: users.StatusActive}
	repo.addUser(u)

	svc := users.NewService(repo, nil)
	err := svc.ApproveUser(u.ID, 1, 99)
	if err == nil {
		t.Fatal("expected error approving non-pending user")
	}
}

func TestCreateUser_Client(t *testing.T) {
	repo := newStubRepo()
	svc := users.NewService(repo, nil)

	req := &users.CreateUserRequest{
		Name:     "Test Client",
		Email:    "testclient@example.com",
		Username: "testclient",
		Password: "password123",
		RoleSlug: "client",
	}

	resp, err := svc.CreateUser(req, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Email != req.Email {
		t.Errorf("expected %s, got %s", req.Email, resp.Email)
	}
	if resp.Status != users.StatusActive {
		t.Errorf("expected active status, got %s", resp.Status)
	}

	// Verify password was hashed
	created := repo.store[resp.ID]
	if created.PasswordHash == nil {
		t.Fatal("expected password hash to be set")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*created.PasswordHash), []byte("password123")); err != nil {
		t.Error("password hash mismatch")
	}
}

func TestCreateUser_InvalidRole(t *testing.T) {
	repo := newStubRepo()
	svc := users.NewService(repo, nil)

	req := &users.CreateUserRequest{
		Name:     "Developer",
		Email:    "dev@example.com",
		Username: "devuser",
		Password: "password123",
		RoleSlug: "developer", // not allowed via this endpoint
	}

	_, err := svc.CreateUser(req, 0)
	if err == nil {
		t.Fatal("expected error for invalid role")
	}
}

func TestSetPassword(t *testing.T) {
	repo := newStubRepo()
	u := &users.User{Email: "user@test.com", Status: users.StatusActive}
	repo.addUser(u)

	svc := users.NewService(repo, nil)
	err := svc.SetPassword(u.ID, &users.SetPasswordRequest{Password: "newpassword"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	updated := repo.store[u.ID]
	if updated.PasswordHash == nil {
		t.Fatal("expected password hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*updated.PasswordHash), []byte("newpassword")); err != nil {
		t.Error("password hash mismatch")
	}
}

func TestSuspendUser(t *testing.T) {
	repo := newStubRepo()
	u := &users.User{Email: "active@test.com", Status: users.StatusActive}
	repo.addUser(u)

	svc := users.NewService(repo, nil)
	if err := svc.SuspendUser(u.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.store[u.ID].Status != users.StatusSuspended {
		t.Error("expected suspended status")
	}
}

func TestActivateUser(t *testing.T) {
	repo := newStubRepo()
	u := &users.User{Email: "suspended@test.com", Status: users.StatusSuspended}
	repo.addUser(u)

	svc := users.NewService(repo, nil)
	if err := svc.ActivateUser(u.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.store[u.ID].Status != users.StatusActive {
		t.Error("expected active status")
	}
}
