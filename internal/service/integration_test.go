package service

import (
	"os"
	"testing"
	"github.com/stretchr/testify/require"
	"github.com/example/gotaskhub/internal/repository"
)

func TestUserRepoGorm_CreateAndFind(t *testing.T) {
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		t.Skip("TEST_DSN not set")
	}
	db, err := repository.NewPostgres(dsn)
	require.NoError(t, err)
	db.Exec("DROP TABLE IF EXISTS users")
	db.AutoMigrate(&User{})
	repo := repository.NewUserRepoGorm(db)
	u := &User{Email: "int@e.com", Password: "hash"}
	require.NoError(t, repo.Create(u))
	got, err := repo.FindByEmail("int@e.com")
	require.NoError(t, err)
	require.Equal(t, u.Email, got.Email)
}

func TestTaskRepoGorm_CRUD(t *testing.T) {
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		t.Skip("TEST_DSN not set")
	}
	db, err := repository.NewPostgres(dsn)
	require.NoError(t, err)
	db.Exec("DROP TABLE IF EXISTS tasks")
	db.AutoMigrate(&Task{})
	repo := repository.NewTaskRepoGorm(db)
	task := &Task{UserID: 1, Title: "t", Description: "d"}
	require.NoError(t, repo.Create(task))
	list, err := repo.ListByUser(1)
	require.NoError(t, err)
	require.NotEmpty(t, list)
	task.Title = "updated"
	require.NoError(t, repo.Update(task))
	got, err := repo.FindByID(task.ID, 1)
	require.NoError(t, err)
	require.Equal(t, "updated", got.Title)
	require.NoError(t, repo.Delete(task.ID, 1))
}
