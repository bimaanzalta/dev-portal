package projects

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"github.com/dev-portal/backend/internal/pkg/validator"
	"github.com/gosimple/slug"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(req *CreateProjectRequest, createdBy uint) (*ProjectResponse, error) {
	if !validator.IsValidProjectStatus(req.Status) {
		return nil, fmt.Errorf("invalid project status: %s", req.Status)
	}
	if !validator.IsValidTicketPriority(req.Priority) {
		return nil, fmt.Errorf("invalid priority: %s", req.Priority)
	}

	projectSlug := slug.Make(req.Name)
	// Ensure unique slug
	if s.repo.SlugExists(projectSlug) {
		projectSlug = fmt.Sprintf("%s-%d", projectSlug, time.Now().Unix())
	}

	project := &Project{
		Name:        req.Name,
		Slug:        projectSlug,
		Description: req.Description,
		ClientName:  req.ClientName,
		Status:      req.Status,
		Priority:    req.Priority,
		CreatedBy:   createdBy,
	}

	if req.StartDate != nil {
		t, err := time.Parse("2006-01-02", *req.StartDate)
		if err == nil {
			project.StartDate = &t
		}
	}
	if req.Deadline != nil {
		t, err := time.Parse("2006-01-02", *req.Deadline)
		if err == nil {
			project.Deadline = &t
		}
	}

	if err := s.repo.Create(project); err != nil {
		return nil, err
	}

	project, _ = s.repo.FindByID(project.ID)
	resp := ToProjectResponse(project)
	return &resp, nil
}

func (s *Service) Update(id uint, req *UpdateProjectRequest) (*ProjectResponse, error) {
	project, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	if req.Name != nil {
		project.Name = *req.Name
		newSlug := slug.Make(*req.Name)
		if newSlug != project.Slug && !s.repo.SlugExists(newSlug) {
			project.Slug = newSlug
		}
	}
	if req.Description != nil {
		project.Description = req.Description
	}
	if req.ClientName != nil {
		project.ClientName = req.ClientName
	}
	if req.Status != nil {
		if !validator.IsValidProjectStatus(*req.Status) {
			return nil, fmt.Errorf("invalid project status: %s", *req.Status)
		}
		project.Status = *req.Status
	}
	if req.Priority != nil {
		if !validator.IsValidTicketPriority(*req.Priority) {
			return nil, fmt.Errorf("invalid priority: %s", *req.Priority)
		}
		project.Priority = *req.Priority
	}
	if req.StartDate != nil {
		t, err := time.Parse("2006-01-02", *req.StartDate)
		if err == nil {
			project.StartDate = &t
		}
	}
	if req.Deadline != nil {
		t, err := time.Parse("2006-01-02", *req.Deadline)
		if err == nil {
			project.Deadline = &t
		}
	}

	if req.PublicTicketEnabled != nil {
		if *req.PublicTicketEnabled && !project.PublicTicketEnabled {
			// Generate token on first enable
			token, err := generateToken()
			if err == nil && project.PublicTicketToken == nil {
				project.PublicTicketToken = &token
			}
		}
		project.PublicTicketEnabled = *req.PublicTicketEnabled
	}
	if req.PublicTicketTitle != nil {
		project.PublicTicketTitle = req.PublicTicketTitle
	}
	if req.PublicTicketDescription != nil {
		project.PublicTicketDescription = req.PublicTicketDescription
	}
	if req.PublicTicketSuccessMessage != nil {
		project.PublicTicketSuccessMessage = req.PublicTicketSuccessMessage
	}

	if err := s.repo.Update(project); err != nil {
		return nil, err
	}

	resp := ToProjectResponse(project)
	return &resp, nil
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Service) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return apperrors.ErrNotFound
	}
	return s.repo.Delete(id)
}

func (s *Service) GetByID(id uint) (*ProjectDetailResponse, error) {
	project, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	return s.buildDetailResponse(project)
}

func (s *Service) GetBySlug(projectSlug string) (*ProjectDetailResponse, error) {
	project, err := s.repo.FindBySlug(projectSlug)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	return s.buildDetailResponse(project)
}

func (s *Service) buildDetailResponse(project *Project) (*ProjectDetailResponse, error) {
	developers, _ := s.repo.FindDevelopers(project.ID)
	devResponses := make([]ProjectDeveloperResponse, len(developers))
	for i, d := range developers {
		devResponses[i] = ProjectDeveloperResponse{
			ID:            d.ID,
			DeveloperID:   d.DeveloperID,
			Name:          d.Developer.Name,
			Email:         d.Developer.Email,
			AvatarURL:     d.Developer.AvatarURL,
			RoleInProject: d.RoleInProject,
			JoinedAt:      d.JoinedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return &ProjectDetailResponse{
		ProjectResponse: ToProjectResponse(project),
		Developers:      devResponses,
	}, nil
}

func (s *Service) GetAll(status string) ([]ProjectResponse, error) {
	if status != "" && !validator.IsValidProjectStatus(status) {
		return nil, fmt.Errorf("invalid status filter: %s", status)
	}
	projects, err := s.repo.FindAll(status)
	if err != nil {
		return nil, err
	}
	return ToProjectResponseList(projects), nil
}

func (s *Service) AddDeveloper(projectID uint, req *AddDeveloperRequest) error {
	_, err := s.repo.FindByID(projectID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if s.repo.IsDeveloperInProject(projectID, req.DeveloperID) {
		return fmt.Errorf("developer is already in this project")
	}

	roleInProject := req.RoleInProject
	if roleInProject == "" {
		roleInProject = "developer"
	}
	roleInProject = strings.ToLower(roleInProject)

	pd := &ProjectDeveloper{
		ProjectID:     projectID,
		DeveloperID:   req.DeveloperID,
		RoleInProject: roleInProject,
		JoinedAt:      time.Now(),
	}

	return s.repo.AddDeveloper(pd)
}

func (s *Service) RemoveDeveloper(projectID, developerID uint) error {
	if !s.repo.IsDeveloperInProject(projectID, developerID) {
		return fmt.Errorf("developer is not in this project")
	}
	return s.repo.RemoveDeveloper(projectID, developerID)
}

func (s *Service) GetDevelopers(projectID uint) ([]ProjectDeveloperResponse, error) {
	developers, err := s.repo.FindDevelopers(projectID)
	if err != nil {
		return nil, err
	}

	responses := make([]ProjectDeveloperResponse, len(developers))
	for i, d := range developers {
		responses[i] = ProjectDeveloperResponse{
			ID:            d.ID,
			DeveloperID:   d.DeveloperID,
			Name:          d.Developer.Name,
			Email:         d.Developer.Email,
			AvatarURL:     d.Developer.AvatarURL,
			RoleInProject: d.RoleInProject,
			JoinedAt:      d.JoinedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	return responses, nil
}

func (s *Service) AddClient(projectID uint, req *AddClientRequest, createdBy uint) error {
	_, err := s.repo.FindByID(projectID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if s.repo.IsClientInProject(projectID, req.ClientID) {
		return fmt.Errorf("client already has access to this project")
	}

	pc := &ProjectClient{
		ProjectID: projectID,
		ClientID:  req.ClientID,
		CreatedBy: createdBy,
	}
	return s.repo.AddClient(pc)
}

func (s *Service) RemoveClient(projectID, clientID uint) error {
	if !s.repo.IsClientInProject(projectID, clientID) {
		return fmt.Errorf("client does not have access to this project")
	}
	return s.repo.RemoveClient(projectID, clientID)
}

func (s *Service) GetClients(projectID uint) ([]ProjectClientResponse, error) {
	clients, err := s.repo.FindClients(projectID)
	if err != nil {
		return nil, err
	}

	responses := make([]ProjectClientResponse, len(clients))
	for i, c := range clients {
		responses[i] = ProjectClientResponse{
			ID:        c.ID,
			ClientID:  c.ClientID,
			Name:      c.Client.Name,
			Email:     c.Client.Email,
			AvatarURL: c.Client.AvatarURL,
			Username:  c.Client.Username,
		}
	}
	return responses, nil
}

func (s *Service) GetProjectsForClient(clientID uint) ([]ProjectResponse, error) {
	projectList, err := s.repo.FindProjectsForClient(clientID)
	if err != nil {
		return nil, err
	}
	return ToProjectResponseList(projectList), nil
}
