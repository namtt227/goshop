package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type UserHandler struct{ db *gorm.DB }

func NewUserHandler(db *gorm.DB) *UserHandler { return &UserHandler{db} }

// GET /admin/users
func (h *UserHandler) List(c *gin.Context) {
	var users []models.User
	h.db.Find(&users)
	utils.OK(c, http.StatusOK, "", users)
}

// GET /admin/users/:id
func (h *UserHandler) Get(c *gin.Context) {
	var user models.User
	if err := h.db.First(&user, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	utils.OK(c, http.StatusOK, "", user)
}

// PATCH /admin/users/:id/role
func (h *UserHandler) UpdateRole(c *gin.Context) {
	var input struct {
		Role models.Role `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}
	if input.Role != models.RoleUser && input.Role != models.RoleAdmin {
		utils.Fail(c, http.StatusBadRequest, "Invalid role")
		return
	}

	var user models.User
	if err := h.db.First(&user, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	h.db.Model(&user).Update("role", input.Role)
	utils.OK(c, http.StatusOK, "Role updated", user)
}
