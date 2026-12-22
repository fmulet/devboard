package usecase

import (
	"context"
	"fmt"

	"github.com/fmulet/devboard/services/workspace/internal/domain"
)

// ProjectRepository define lo que ProjectUseCase necesita
type ProjectRepository interface {
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id string) (*domain.Project, error)
	ListByWorkspace(ctx context.Context, workspaceID string) ([]*domain.Project, error)
}

// ProjectUseCase orquesta las operaciones de proyecto
type ProjectUseCase struct {
	projectRepo   ProjectRepository
	workspaceRepo WorkspaceRepository
}

// NewProjectUseCase constructor
func NewProjectUseCase(projectRepo ProjectRepository, workspaceRepo WorkspaceRepository) *ProjectUseCase {
	return &ProjectUseCase{
		projectRepo:   projectRepo,
		workspaceRepo: workspaceRepo,
	}
}

// CreateProject crea un proyecto dentro de un workspace.
func (uc *ProjectUseCase) CreateProject(ctx context.Context, workspaceID, name, description, createdBy string) (*domain.Project, error) {
	_, err := uc.workspaceRepo.GetMember(ctx, workspaceID, createdBy)
	if err != nil {
		return nil, fmt.Errorf("user is not a member of the workspace")
	}

	project := domain.NewProject(workspaceID, name, description, createdBy)
	if err := uc.projectRepo.Create(ctx, project); err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}
	return project, nil
}

// GetProject obtiene un proyecto verificando membresía en el workspace
func (uc *ProjectUseCase) GetProject(ctx context.Context, projectID, requesterID string) (*domain.Project, error) {
	project, err := uc.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	_, err = uc.workspaceRepo.GetMember(ctx, project.WorkspaceID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("user is not a member of the workspace")
	}
	return project, nil
}

// ListWorkspaceProjects lista los proyectos de un workspace
func (uc *ProjectUseCase) ListWorkspaceProjects(ctx context.Context, workspaceID, requesterID string) ([]*domain.Project, error) {
	_, err := uc.workspaceRepo.GetMember(ctx, workspaceID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("user is not a member of the workspace")
	}

	projects, err := uc.projectRepo.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	return projects, nil
}
