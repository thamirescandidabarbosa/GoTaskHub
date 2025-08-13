package service

import (
	"github.com/example/gotaskhub/internal/domain"
	"github.com/example/gotaskhub/internal/repository"
)

type TaskService struct {
	repo  repository.TaskRepository
	cache *TaskCache
}

func NewTaskService(r repository.TaskRepository, c *TaskCache) *TaskService {
	return &TaskService{repo: r, cache: c}
}

func (s *TaskService) List(userID uint) ([]domain.Task, error) {
	if s.cache != nil {
		if tasks, err := s.cache.GetTasks(userID); err == nil {
			return tasks, nil
		}
	}
	list, err := s.repo.ListByUser(userID)
	if err == nil && s.cache != nil {
		_ = s.cache.SetTasks(userID, list)
	}
	return list, err
}

func (s *TaskService) Create(t *domain.Task) error {
	err := s.repo.Create(t)
	if err == nil && s.cache != nil {
		s.cache.Invalidate(t.UserID)
	}
	return err
}

func (s *TaskService) Update(t *domain.Task) error {
	err := s.repo.Update(t)
	if err == nil && s.cache != nil {
		s.cache.Invalidate(t.UserID)
	}
	return err
}

func (s *TaskService) Delete(id, userID uint) error {
	err := s.repo.Delete(id, userID)
	if err == nil && s.cache != nil {
		s.cache.Invalidate(userID)
	}
	return err
}
