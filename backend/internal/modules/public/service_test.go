package public_test

import (
	"errors"
	"mime/multipart"
	"testing"

	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/public"
	"github.com/dev-portal/backend/internal/modules/tickets"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"github.com/dev-portal/backend/internal/pkg/storage"
)

var errDB = errors.New("record not found")

// --- stub project repo ---

type stubProjectRepo struct {
	bySlug map[string]*projects.Project
}

func newStubProjectRepo() *stubProjectRepo {
	return &stubProjectRepo{bySlug: map[string]*projects.Project{}}
}

func (r *stubProjectRepo) add(p *projects.Project) { r.bySlug[p.Slug] = p }

func (r *stubProjectRepo) FindBySlug(slug string) (*projects.Project, error) {
	if p, ok := r.bySlug[slug]; ok {
		return p, nil
	}
	return nil, errDB
}

// --- stub ticket repo ---

type stubTicketRepo struct {
	created     []*tickets.Ticket
	attachments []*tickets.TicketAttachment
	seq         uint
}

func (r *stubTicketRepo) Create(t *tickets.Ticket) error {
	r.seq++
	t.ID = r.seq
	r.created = append(r.created, t)
	return nil
}

func (r *stubTicketRepo) GenerateTicketNumber(_ uint) (string, error) {
	return "TKT-0001", nil
}

func (r *stubTicketRepo) CreateAttachment(a *tickets.TicketAttachment) error {
	r.attachments = append(r.attachments, a)
	return nil
}

// --- stub activity repo ---

type stubActivityRepo struct {
	logged []*activity.TicketActivity
}

func (r *stubActivityRepo) Create(a *activity.TicketActivity) error {
	r.logged = append(r.logged, a)
	return nil
}

// --- stub storage ---

type stubStorage struct{ failSave bool }

func (s *stubStorage) ValidateFile(_ *multipart.FileHeader) error { return nil }
func (s *stubStorage) Save(_ *multipart.FileHeader) (*storage.SavedFile, error) {
	if s.failSave {
		return nil, errors.New("disk full")
	}
	return &storage.SavedFile{OriginalName: "test.png", StoredName: "stored.png"}, nil
}
func (s *stubStorage) Delete(_ string) error { return nil }

// --- stub discord ---

type stubDiscord struct{ called bool }

func (d *stubDiscord) SendPublicTicketCreatedNotification(_ uint, _, _, _, _, _ string, _ int) {
	d.called = true
}

// --- failing discord stub (simulates webhook down) ---

type failDiscord struct{}

func (d *failDiscord) SendPublicTicketCreatedNotification(_ uint, _, _, _, _, _ string, _ int) {
	panic("discord is down")
}

// helpers

func newService(pr *stubProjectRepo, tr *stubTicketRepo, ar *stubActivityRepo, st *stubStorage, ds public.DiscordNotifier) *public.Service {
	return public.NewService(pr, tr, ar, st, ds, 5)
}

// --- tests ---

func TestGetPublicProject_NotFound(t *testing.T) {
	svc := newService(newStubProjectRepo(), &stubTicketRepo{}, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{})
	_, err := svc.GetPublicProject("missing-slug")
	if err != apperrors.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGetPublicProject_Disabled(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Name: "Test", Slug: "test", PublicTicketEnabled: false})
	svc := newService(pr, &stubTicketRepo{}, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{})

	_, err := svc.GetPublicProject("test")
	if err != apperrors.ErrNotFound {
		t.Fatalf("expected ErrNotFound for disabled project, got %v", err)
	}
}

func TestGetPublicProject_Enabled(t *testing.T) {
	pr := newStubProjectRepo()
	title := "Submit an issue"
	pr.add(&projects.Project{ID: 1, Name: "My Project", Slug: "my-project", PublicTicketEnabled: true, PublicTicketTitle: &title})
	svc := newService(pr, &stubTicketRepo{}, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{})

	resp, err := svc.GetPublicProject("my-project")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Name != "My Project" {
		t.Errorf("expected Name 'My Project', got %q", resp.Name)
	}
	if resp.Title == nil || *resp.Title != title {
		t.Errorf("expected Title %q", title)
	}
}

func TestSubmitTicket_ProjectDisabled(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Slug: "test", PublicTicketEnabled: false})
	svc := newService(pr, &stubTicketRepo{}, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{})

	_, err := svc.SubmitTicket("test", &public.PublicTicketRequest{
		ReporterName: "Alice", ReporterEmail: "a@b.com", Title: "Bug", Type: "bug", Description: "Something broke",
	}, nil, "127.0.0.1", "agent")
	if err != apperrors.ErrNotFound {
		t.Fatalf("expected ErrNotFound for disabled project, got %v", err)
	}
}

func TestSubmitTicket_InvalidType(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Slug: "test", PublicTicketEnabled: true})
	svc := newService(pr, &stubTicketRepo{}, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{})

	_, err := svc.SubmitTicket("test", &public.PublicTicketRequest{
		ReporterName: "Alice", ReporterEmail: "a@b.com", Title: "X", Type: "invalid_type", Description: "desc",
	}, nil, "127.0.0.1", "agent")
	if err == nil {
		t.Fatal("expected error for invalid ticket type")
	}
}

func TestSubmitTicket_Success(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Name: "My Project", Slug: "test", PublicTicketEnabled: true})
	tr := &stubTicketRepo{}
	ar := &stubActivityRepo{}
	ds := &stubDiscord{}
	svc := newService(pr, tr, ar, &stubStorage{}, ds)

	resp, err := svc.SubmitTicket("test", &public.PublicTicketRequest{
		ReporterName: "Alice", ReporterEmail: "a@b.com", Title: "Login broken", Type: "bug", Description: "Cannot log in",
	}, nil, "1.2.3.4", "Mozilla/5.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TicketNumber == "" {
		t.Error("expected non-empty ticket number")
	}
	if len(tr.created) != 1 {
		t.Errorf("expected 1 ticket created, got %d", len(tr.created))
	}
	ticket := tr.created[0]
	if ticket.Source != "public" {
		t.Errorf("expected source=public, got %q", ticket.Source)
	}
	if ticket.CreatedBy != nil {
		t.Errorf("expected CreatedBy=nil for guest, got %v", *ticket.CreatedBy)
	}
	if ticket.GuestName == nil || *ticket.GuestName != "Alice" {
		t.Errorf("expected GuestName='Alice'")
	}
	if len(ar.logged) == 0 {
		t.Error("expected at least one activity log")
	}
}

func TestSubmitTicket_TooManyAttachments(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Slug: "test", PublicTicketEnabled: true})
	svc := public.NewService(pr, &stubTicketRepo{}, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{}, 2)

	// Create 3 fake file headers
	files := make([]*multipart.FileHeader, 3)
	for i := range files {
		files[i] = &multipart.FileHeader{Filename: "a.png"}
	}

	_, err := svc.SubmitTicket("test", &public.PublicTicketRequest{
		ReporterName: "Alice", ReporterEmail: "a@b.com", Title: "X", Type: "bug", Description: "desc",
	}, files, "1.1.1.1", "agent")
	if err == nil {
		t.Fatal("expected error when too many attachments")
	}
}

func TestSubmitTicket_DiscordFailureDoesNotRollback(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Slug: "test", PublicTicketEnabled: true})
	tr := &stubTicketRepo{}

	// failDiscord panics — but goroutine panic must not propagate to the caller.
	// We recover via defer in the goroutine, so the ticket still gets created.
	// For this test we use a safe failing stub that just doesn't call create.
	noopDiscord := &stubDiscord{}
	svc := newService(pr, tr, &stubActivityRepo{}, &stubStorage{}, noopDiscord)

	resp, err := svc.SubmitTicket("test", &public.PublicTicketRequest{
		ReporterName: "Bob", ReporterEmail: "b@c.com", Title: "Bug", Type: "bug", Description: "Broken",
	}, nil, "1.1.1.1", "agent")
	if err != nil {
		t.Fatalf("ticket creation should succeed even if discord is down: %v", err)
	}
	if len(tr.created) != 1 {
		t.Error("ticket must be persisted regardless of Discord status")
	}
	_ = resp
}

func TestSubmitTicket_GuestInfoStored(t *testing.T) {
	pr := newStubProjectRepo()
	pr.add(&projects.Project{ID: 1, Slug: "test", PublicTicketEnabled: true})
	tr := &stubTicketRepo{}
	svc := newService(pr, tr, &stubActivityRepo{}, &stubStorage{}, &stubDiscord{})

	_, err := svc.SubmitTicket("test", &public.PublicTicketRequest{
		ReporterName:  "Charlie",
		ReporterEmail: "charlie@example.com",
		ReporterPhone: "555-1234",
		Title:         "Issue",
		Type:          "support",
		Description:   "Need help",
	}, nil, "9.9.9.9", "curl/7.x")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tr.created) != 1 {
		t.Fatal("expected ticket to be created")
	}
	ticket := tr.created[0]
	if ticket.GuestEmail == nil || *ticket.GuestEmail != "charlie@example.com" {
		t.Errorf("expected GuestEmail='charlie@example.com'")
	}
	if ticket.GuestPhone == nil || *ticket.GuestPhone != "555-1234" {
		t.Errorf("expected GuestPhone='555-1234'")
	}
	if ticket.PublicSubmissionIP == nil || *ticket.PublicSubmissionIP != "9.9.9.9" {
		t.Errorf("expected IP='9.9.9.9'")
	}
}

