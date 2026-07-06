package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"goshop/backend/cache"
	"goshop/backend/models"
	"goshop/backend/utils"
)

type CategoryHandler struct {
	db          *gorm.DB
	redisClient *redis.Client
}

func NewCategoryHandler(db *gorm.DB, redisClient *redis.Client) *CategoryHandler {
	return &CategoryHandler{db: db, redisClient: redisClient}
}

// GET /categories
func (h *CategoryHandler) List(c *gin.Context) {
	const key = "categories:list"
	var categories []models.Category

	if cache.GetJSON(c.Request.Context(), h.redisClient, key, &categories) {
		utils.OK(c, http.StatusOK, "", categories)
		return
	}

	h.db.Find(&categories)
	cache.SetJSON(c.Request.Context(), h.redisClient, key, categories, cache.CatalogTTL)
	utils.OK(c, http.StatusOK, "", categories)
}

// GET /categories/:id
func (h *CategoryHandler) Get(c *gin.Context) {
	key := "categories:" + c.Param("id")
	var category models.Category

	if cache.GetJSON(c.Request.Context(), h.redisClient, key, &category) {
		utils.OK(c, http.StatusOK, "", category)
		return
	}

	if err := h.db.Preload("Products").First(&category, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Category not found")
		return
	}
	cache.SetJSON(c.Request.Context(), h.redisClient, key, category, cache.CatalogTTL)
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
	cache.Delete(c.Request.Context(), h.redisClient, "categories:list")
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
	cache.Delete(c.Request.Context(), h.redisClient, "categories:list", "categories:"+c.Param("id"))
	cache.DeleteByPattern(c.Request.Context(), h.redisClient, "products:*")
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
	cache.Delete(c.Request.Context(), h.redisClient, "categories:list", "categories:"+c.Param("id"))
	cache.DeleteByPattern(c.Request.Context(), h.redisClient, "products:*")
	utils.OK(c, http.StatusOK, "Category deleted", nil)
}
