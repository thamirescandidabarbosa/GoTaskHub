package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/example/gotaskhub/internal/repository"
	"github.com/example/gotaskhub/internal/service"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	userRepo := repository.NewUserRepoMem()
	taskRepo := repository.NewTaskRepoMem()
	authSvc := service.NewAuthService(userRepo)
	taskSvc := service.NewTaskService(taskRepo, nil)
	app := gin.New()
	app.POST("/signup", func(c *gin.Context) {
		var in map[string]string
		_ = c.ShouldBindJSON(&in)
		err := authSvc.Signup(in["email"], in["password"])
		if err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusCreated)
	})
	app.POST("/login", func(c *gin.Context) {
		var in map[string]string
		_ = c.ShouldBindJSON(&in)
		token, userID, err := authSvc.Login(in["email"], in["password"])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"access_token": token, "user_id": userID})
	})
	return app
}

func TestSignupAndLogin_Integration(t *testing.T) {
	r := setupRouter()
	w := httptest.NewRecorder()
	body := map[string]string{"email": "a@b.com", "password": "12345678"}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/signup", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/login", bytes.NewReader(b))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
	var resp map[string]interface{}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp)
	require.NotEmpty(t, resp["access_token"])
}
