package repository

import "github.com/parth5404/collab-cli/internal/domain"

type TaskRepository interface {
    Create(task domain.Task) error
    GetByID(id string) (domain.Task, error)
    Update(task domain.Task) error
    Delete(id string) error
}
