package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct{}

func NewTaskHandler() *TaskHandler {
	return &TaskHandler{}
}

// List godoc
// @Summary List tasks for the authenticated user
// @Tags tasks
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /v1/tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, []map[string]interface{}{})
}

// Create godoc
// @Summary Create a new task
// @Tags tasks
// @Accept json
// @Produce json
// @Param task body map[string]interface{} true "Task info"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /v1/tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	c.JSON(http.StatusCreated, map[string]interface{}{})
}

// Update godoc
// @Summary Update a task
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Param task body map[string]interface{} true "Task info"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /v1/tasks/{id} [put]
func (h *TaskHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_ = id
	c.JSON(http.StatusOK, map[string]interface{}{})
}

// Delete godoc
// @Summary Delete a task
// @Tags tasks
// @Param id path int true "Task ID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Security BearerAuth
// @Router /v1/tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
