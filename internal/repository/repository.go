package repository

import "github.com/example/gotaskhub/internal/domain"

type UserRepository interface {
	Create(u *domain.User) error
	FindByEmail(email string) (*domain.User, error)
	FindByID(id uint) (*domain.User, error)
}

type TaskRepository interface {
	ListByUser(userID uint) ([]domain.Task, error)
	Create(t *domain.Task) error
	Update(t *domain.Task) error
	Delete(id uint, userID uint) error
	FindByID(id uint, userID uint) (*domain.Task, error)
}
