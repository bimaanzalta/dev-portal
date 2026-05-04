package auth_test

import (
	"errors"
	"testing"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/modules/auth"
	"github.com/dev-portal/backend/internal/modules/roles"
	"github.com/dev-portal/backend/internal/modules/users"
	"golang.org/x/crypto/bcrypt"
)

var errNotFound = errors.New("record not found")

// stubUserRepo implements auth.UserRepository.
type stubUserRepo struct {
	byEmail    map[string]*users.User
	byUsername map[string]*users.User
	byID       map[uint]*users.User
}

func newStubRepo() *stubUserRepo {
	return &stubUserRepo{
		byEmail:    map[string]*users.User{},
		byUsername: map[string]*users.User{},
		byID:       map[uint]*users.User{},
	}
}

func (r *stubUserRepo) add(u *users.User) {
	r.byEmail[u.Email] = u
	r.byID[u.ID] = u
	if u.Username != nil {
		r.byUsername[*u.Username] = u
	}
}

func (r *stubUserRepo) FindByGitHubID(_ int64) (*users.User, error) {
	return nil, errNotFound
}

func (r *stubUserRepo) FindByEmail(email string) (*users.User, error) {
	if u, ok := r.byEmail[email]; ok {
		return u, nil
	}
	return nil, errNotFound
}

func (r *stubUserRepo) FindByIDWithRole(id uint) (*users.User, error) {
	if u, ok := r.byID[id]; ok {
		return u, nil
	}
	return nil, errNotFound
}

func (r *stubUserRepo) FindByEmailOrUsername(identifier string) (*users.User, error) {
	if u, ok := r.byEmail[identifier]; ok {
		return u, nil
	}
	if u, ok := r.byUsername[identifier]; ok {
		return u, nil
	}
	return nil, errNotFound
}

func (r *stubUserRepo) Create(u *users.User) error {
	u.ID = uint(len(r.byID) + 1)
	r.byID[u.ID] = u
	r.byEmail[u.Email] = u
	return nil
}

func (r *stubUserRepo) Update(u *users.User) error { return nil }

// helpers

func testCfg() *config.Config {
	return &config.Config{JWT: config.JWTConfig{Secret: "test-secret"}}
}

func hashPw(pw string) string {
	h, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	return string(h)
}

func ptr[T any](v T) *T { return &v }

// --- tests ---

func TestLogin_Success(t *testing.T) {
	repo := newStubRepo()
	clientRole := &roles.Role{ID: 5, Slug: "client", Name: "Client"}
	hash := hashPw("secret123")
	repo.add(&users.User{
		ID:           10,
		Email:        "client@example.com",
		Username:     ptr("client"),
		PasswordHash: &hash,
		Status:       users.StatusActive,
		RoleID:       &clientRole.ID,
		Role:         clientRole,
	})

	svc := auth.NewServiceWithRepo(testCfg(), repo)
	user, token, err := svc.Login("client@example.com", "secret123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if user.Email != "client@example.com" {
		t.Fatalf("expected client email, got %s", user.Email)
	}
}

func TestLogin_ByUsername(t *testing.T) {
	repo := newStubRepo()
	hash := hashPw("pass123")
	repo.add(&users.User{
		ID:           11,
		Email:        "rep@example.com",
		Username:     ptr("reporter"),
		PasswordHash: &hash,
		Status:       users.StatusActive,
	})

	svc := auth.NewServiceWithRepo(testCfg(), repo)
	_, _, err := svc.Login("reporter", "pass123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := newStubRepo()
	hash := hashPw("correct")
	repo.add(&users.User{
		ID:           12,
		Email:        "u@example.com",
		PasswordHash: &hash,
		Status:       users.StatusActive,
	})

	svc := auth.NewServiceWithRepo(testCfg(), repo)
	_, _, err := svc.Login("u@example.com", "wrong")
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
}

func TestLogin_PendingUser(t *testing.T) {
	repo := newStubRepo()
	hash := hashPw("pass")
	repo.add(&users.User{
		ID:           13,
		Email:        "pending@example.com",
		PasswordHash: &hash,
		Status:       users.StatusPendingApproval,
	})

	svc := auth.NewServiceWithRepo(testCfg(), repo)
	_, _, err := svc.Login("pending@example.com", "pass")
	if err == nil {
		t.Fatal("expected error for pending user")
	}
}

func TestLogin_SuspendedUser(t *testing.T) {
	repo := newStubRepo()
	hash := hashPw("pass")
	repo.add(&users.User{
		ID:           14,
		Email:        "suspended@example.com",
		PasswordHash: &hash,
		Status:       users.StatusSuspended,
	})

	svc := auth.NewServiceWithRepo(testCfg(), repo)
	_, _, err := svc.Login("suspended@example.com", "pass")
	if err == nil {
		t.Fatal("expected error for suspended user")
	}
}

func TestLogin_NoPasswordHash(t *testing.T) {
	repo := newStubRepo()
	repo.add(&users.User{
		ID:           15,
		Email:        "github@example.com",
		PasswordHash: nil, // GitHub-only user
		Status:       users.StatusActive,
	})

	svc := auth.NewServiceWithRepo(testCfg(), repo)
	_, _, err := svc.Login("github@example.com", "anything")
	if err == nil {
		t.Fatal("expected error for account without password")
	}
}

func TestLogin_NotFound(t *testing.T) {
	repo := newStubRepo()
	svc := auth.NewServiceWithRepo(testCfg(), repo)
	_, _, err := svc.Login("nobody@example.com", "pass")
	if err == nil {
		t.Fatal("expected error for unknown user")
	}
}
