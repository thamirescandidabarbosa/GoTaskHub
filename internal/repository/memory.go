package repository

import (
	"errors"
	"sync"

	"github.com/example/gotaskhub/internal/domain"
)

type userRepoMem struct {
	mu    sync.Mutex
	users map[string]*domain.User
	idSeq uint
}

type taskRepoMem struct {
	mu    sync.Mutex
	tasks map[uint][]domain.Task
	tid   uint
}

func NewUserRepoMem() *userRepoMem {
	return &userRepoMem{users: make(map[string]*domain.User)}
}
func NewTaskRepoMem() *taskRepoMem {
	return &taskRepoMem{tasks: make(map[uint][]domain.Task)}
}

func (r *userRepoMem) Create(u *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.idSeq++
	u.ID = r.idSeq
	r.users[u.Email] = u
	return nil
}
func (r *userRepoMem) FindByEmail(email string) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[email]
	if !ok {
		return nil, errors.New("not found")
	}
	return u, nil
}
func (r *userRepoMem) FindByID(id uint) (*domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}

func (r *taskRepoMem) ListByUser(userID uint) ([]domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tasks[userID], nil
}
func (r *taskRepoMem) Create(t *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tid++
	t.ID = r.tid
	r.tasks[t.UserID] = append(r.tasks[t.UserID], *t)
	return nil
}
func (r *taskRepoMem) Update(t *domain.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	ts := r.tasks[t.UserID]
	for i := range ts {
		if ts[i].ID == t.ID {
			ts[i] = *t
			return nil
		}
	}
	return errors.New("not found")
}
func (r *taskRepoMem) Delete(id uint, userID uint) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	ts := r.tasks[userID]
	for i := range ts {
		if ts[i].ID == id {
			r.tasks[userID] = append(ts[:i], ts[i+1:]...)
			return nil
		}
	}
	return errors.New("not found")
}
func (r *taskRepoMem) FindByID(id uint, userID uint) (*domain.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ts := r.tasks[userID]
	for i := range ts {
		if ts[i].ID == id {
			return &ts[i], nil
		}
	}
	return nil, errors.New("not found")
}
