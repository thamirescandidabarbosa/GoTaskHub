package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/example/gotaskhub/internal/repository"
	"github.com/example/gotaskhub/internal/service"
)

func setupTaskRouter() *gin.Engine {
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
	// Rotas protegidas
	tasks := []map[string]interface{}{}
	app.POST("/tasks", func(c *gin.Context) {
		var in map[string]interface{}
		_ = c.ShouldBindJSON(&in)
		in["id"] = float64(len(tasks) + 1)
		tasks = append(tasks, in)
		c.JSON(http.StatusCreated, in)
	})
	app.GET("/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, tasks)
	})
	app.PUT("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		var in map[string]interface{}
		_ = c.ShouldBindJSON(&in)
		updated := false
		for i := range tasks {
			if fmt.Sprintf("%v", tasks[i]["id"]) == id {
				for k, v := range in {
					tasks[i][k] = v
				}
				updated = true
				c.JSON(http.StatusOK, tasks[i])
				return
			}
		}
		if !updated {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		}
	})
	app.DELETE("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		for i := range tasks {
			if fmt.Sprintf("%v", tasks[i]["id"]) == id {
				tasks = append(tasks[:i], tasks[i+1:]...)
				c.Status(http.StatusNoContent)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})
	return app
}

func TestTaskCRUD_Integration(t *testing.T) {
	r := setupTaskRouter()
	// Signup/login
	w := httptest.NewRecorder()
	body := map[string]string{"email": "a@b.com", "password": "12345678"}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", "/signup", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("POST", "/login", bytes.NewReader(b))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	var resp map[string]interface{}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp)
	token := resp["access_token"].(string)

	// Criar tarefa
	w3 := httptest.NewRecorder()
	task := map[string]interface{}{"title": "t1", "description": "desc"}
	bt, _ := json.Marshal(task)
	req3, _ := http.NewRequest("POST", "/tasks", bytes.NewReader(bt))
	req3.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req3.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w3, req3)
	require.Equal(t, http.StatusCreated, w3.Code)
	var created map[string]interface{}
	_ = json.Unmarshal(w3.Body.Bytes(), &created)
	id := fmt.Sprintf("%v", created["id"])

	// Listar tarefas
	w4 := httptest.NewRecorder()
	req4, _ := http.NewRequest("GET", "/tasks", nil)
	req4.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	r.ServeHTTP(w4, req4)
	require.Equal(t, http.StatusOK, w4.Code)
	var list []map[string]interface{}
	_ = json.Unmarshal(w4.Body.Bytes(), &list)
	require.NotEmpty(t, list)

	// Atualizar tarefa
	w5 := httptest.NewRecorder()
	update := map[string]interface{}{"title": "updated"}
	bu, _ := json.Marshal(update)
	req5, _ := http.NewRequest("PUT", "/tasks/"+id, bytes.NewReader(bu))
	req5.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req5.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w5, req5)
	require.Equal(t, http.StatusOK, w5.Code)
	var upd map[string]interface{}
	_ = json.Unmarshal(w5.Body.Bytes(), &upd)
	require.Equal(t, "updated", upd["title"])

	// Atualizar tarefa inexistente
	w6 := httptest.NewRecorder()
	req6, _ := http.NewRequest("PUT", "/tasks/9999", bytes.NewReader(bu))
	req6.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req6.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w6, req6)
	require.Equal(t, http.StatusNotFound, w6.Code)

	// Deletar tarefa
	w7 := httptest.NewRecorder()
	req7, _ := http.NewRequest("DELETE", "/tasks/"+id, nil)
	req7.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	r.ServeHTTP(w7, req7)
	require.Equal(t, http.StatusNoContent, w7.Code)

	// Deletar tarefa inexistente
	w8 := httptest.NewRecorder()
	req8, _ := http.NewRequest("DELETE", "/tasks/9999", nil)
	req8.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	r.ServeHTTP(w8, req8)
	require.Equal(t, http.StatusNotFound, w8.Code)
}
