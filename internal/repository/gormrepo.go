package repository

import (
	"gorm.io/gorm"
	"github.com/example/gotaskhub/internal/domain"
)

type UserRepoGorm struct{ db *gorm.DB }
type TaskRepoGorm struct{ db *gorm.DB }

func NewUserRepoGorm(db *gorm.DB) *UserRepoGorm { return &UserRepoGorm{db: db} }
func NewTaskRepoGorm(db *gorm.DB) *TaskRepoGorm { return &TaskRepoGorm{db: db} }

func (r *UserRepoGorm) Create(u *domain.User) error {
	return r.db.Create(u).Error
}
func (r *UserRepoGorm) FindByEmail(email string) (*domain.User, error) {
	var u domain.User
	err := r.db.Where("email = ?", email).First(&u).Error
	return &u, err
}
func (r *UserRepoGorm) FindByID(id uint) (*domain.User, error) {
	var u domain.User
	err := r.db.First(&u, id).Error
	return &u, err
}

func (r *TaskRepoGorm) ListByUser(userID uint) ([]domain.Task, error) {
	var list []domain.Task
	err := r.db.Where("user_id = ?", userID).Order("id desc").Find(&list).Error
	return list, err
}
func (r *TaskRepoGorm) Create(t *domain.Task) error {
	return r.db.Create(t).Error
}
func (r *TaskRepoGorm) Update(t *domain.Task) error {
	return r.db.Save(t).Error
}
func (r *TaskRepoGorm) Delete(id uint, userID uint) error {
	return r.db.Where("id=? AND user_id=?", id, userID).Delete(&domain.Task{}).Error
}
func (r *TaskRepoGorm) FindByID(id uint, userID uint) (*domain.Task, error) {
	var t domain.Task
	err := r.db.Where("id=? AND user_id=?", id, userID).First(&t).Error
	return &t, err
}
