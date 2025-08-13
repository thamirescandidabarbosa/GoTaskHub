package service

import (
	"testing"
	"github.com/stretchr/testify/require"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("secret123")
	require.NoError(t, err)
	require.NotEmpty(t, hash)
	require.NoError(t, CheckPassword(hash, "secret123"))
	require.Error(t, CheckPassword(hash, "wrong"))
}

func TestSignupAndLogin(t *testing.T) {
	repo := &mockUserRepo{users: map[string]string{}}
	svc := NewAuthService(repo)
	email := "a@b.com"
	pass := "abc12345"
	require.NoError(t, svc.Signup(email, pass))
	_, _, err := svc.Login(email, pass)
	require.NoError(t, err)
	_, _, err = svc.Login(email, "wrong")
	require.Error(t, err)
}

type mockUserRepo struct {
	users map[string]string
	idSeq uint
}

func (m *mockUserRepo) Create(u *User) error {
	m.idSeq++
	u.ID = m.idSeq
	m.users[u.Email] = u.Password
	return nil
}
func (m *mockUserRepo) FindByEmail(email string) (*User, error) {
	p, ok := m.users[email]
	if !ok {
		return nil, ErrNotFound
	}
	return &User{Email: email, Password: p, ID: 1}, nil
}
func (m *mockUserRepo) FindByID(id uint) (*User, error) { return nil, ErrNotFound }

var ErrNotFound = require.AnError
