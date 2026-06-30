package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type CategoryHandler struct{ db *gorm.DB }

func NewCategoryHandler(db *gorm.DB) *CategoryHandler { return &CategoryHandler{db} }

// GET /categories
func (h *CategoryHandler) List(c *gin.Context) {
	var categories []models.Category
	h.db.Find(&categories)
	utils.OK(c, http.StatusOK, "", categories)
}

// GET /categories/:id
func (h *CategoryHandler) Get(c *gin.Context) {
	var category models.Category	
	if err := h.db.Preload("Products").First(&category, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Category not found")
		return
	}
	utils.OK(c, http.StatusOK, "", category)
}

// POST /categories  [admin]	
func (h *CategoryHandler) Create(c *gin.Context) {
	var input struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	category := models.Category{Name: input.Name, Description: input.Description}
	if err := h.db.Create(&category).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Failed to create category")
		return
	}
	utils.OK(c, http.StatusCreated, "Category created", category)
}

// PUT /categories/:id  [admin]
func (h *CategoryHandler) Update(c *gin.Context) {
	var category models.Category
	if err := h.db.First(&category, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Category not found")
		return
	}

	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	c.ShouldBindJSON(&input)
	h.db.Model(&category).Updates(input)
	utils.OK(c, http.StatusOK, "Category updated", category)
}

// DELETE /categories/:id  [admin]
func (h *CategoryHandler) Delete(c *gin.Context) {
	var category models.Category
	if err := h.db.First(&category, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Category not found")
		return
	}
	h.db.Delete(&category)
	utils.OK(c, http.StatusOK, "Category deleted", nil)
}
