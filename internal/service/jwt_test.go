package service

import (
	"testing"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndParseJWT(t *testing.T) {
	token, err := GenerateJWT(123)
	require.NoError(t, err)
	userID, err := ParseJWT(token)
	require.NoError(t, err)
	require.Equal(t, uint(123), userID)
}

func TestParseJWT_Invalid(t *testing.T) {
	_, err := ParseJWT("invalid.token")
	require.Error(t, err)
}
