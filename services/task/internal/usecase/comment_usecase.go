// Package usecase define las operaciones de comentarios.
package usecase

import (
	"context"
	"fmt"

	"github.com/fmulet/devboard/services/task/internal/domain"
)

// CommentRepository define lo que CommentUseCase necesita
type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	GetByID(ctx context.Context, id string) (*domain.Comment, error)
	ListByTask(ctx context.Context, taskID string) ([]*domain.Comment, error)
	Delete(ctx context.Context, id string) error
}

type AuthorizedTaskReader interface {
	GetTask(ctx context.Context, taskID string, requesterID string) (*domain.Task, error)
}

// CommentUseCase orquesta las operaciones de comentarios
type CommentUseCase struct {
	commentRepo CommentRepository
	taskAccess  AuthorizedTaskReader
}

// NewCommentUseCase constructor
func NewCommentUseCase(commentRepo CommentRepository, taskAccess AuthorizedTaskReader) *CommentUseCase {
	return &CommentUseCase{
		commentRepo: commentRepo,
		taskAccess:  taskAccess,
	}
}

// CreateComment agrega un comentario a una tarea.
func (uc *CommentUseCase) CreateComment(ctx context.Context, taskID, authorID, content string) (*domain.Comment, error) {
	if authorID == "" {
		return nil, domain.ErrUnauthorized
	}
	task, err := uc.taskAccess.GetTask(ctx, taskID, authorID)
	if err != nil {
		return nil, fmt.Errorf("task not found")
	}

	comment, err := domain.NewComment(task.ID, authorID, content)
	if err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	if err := uc.commentRepo.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}
	return comment, nil
}

// ListTaskComments lista los comentarios de una tarea
func (uc *CommentUseCase) ListTaskComments(ctx context.Context, taskID string, requesterID string) ([]*domain.Comment, error) {
	if requesterID == "" {
		return nil, domain.ErrUnauthorized
	}

	task, err := uc.taskAccess.GetTask(ctx, taskID, requesterID)
	if err != nil {
		return nil, fmt.Errorf("validando acceso a la tarea: %w", err)
	}
	comments, err := uc.commentRepo.ListByTask(ctx, task.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments: %w", err)
	}
	return comments, nil
}

// DeleteComment elimina un comentario.
func (uc *CommentUseCase) DeleteComment(ctx context.Context, commentID, requesterID string) error {
	if requesterID == "" {
		return domain.ErrUnauthorized
	}
	comment, err := uc.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return fmt.Errorf("comment not found")
	}
	_, err = uc.taskAccess.GetTask(ctx, comment.TaskID, requesterID)
	if err != nil {
		return fmt.Errorf("validando acceso a la tarea del comentario: %w", err)
	}
	if comment.AuthorID != requesterID {
		return fmt.Errorf("solo el autor puede borrar su comentario: %w", domain.ErrForbidden)
	}
	return uc.commentRepo.Delete(ctx, commentID)
}
