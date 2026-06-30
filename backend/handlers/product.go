package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type ProductHandler struct{ db *gorm.DB }

func NewProductHandler(db *gorm.DB) *ProductHandler { return &ProductHandler{db} }

// GET /products?search=&category_id=&min_price=&max_price=&page=&limit=
func (h *ProductHandler) List(c *gin.Context) {
	var products []models.Product

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	query := h.db.Model(&models.Product{}).Preload("Category")

	if search := c.Query("search"); search != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if catID := c.Query("category_id"); catID != "" {
		query = query.Where("category_id = ?", catID)
	}
	if minPrice := c.Query("min_price"); minPrice != "" {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice := c.Query("max_price"); maxPrice != "" {
		query = query.Where("price <= ?", maxPrice)
	}

	var total int64
	query.Count(&total)
	query.Offset(offset).Limit(limit).Find(&products)

	utils.OK(c, http.StatusOK, "", gin.H{
		"products": products,
		"total":    total,
		"page":     page,
		"limit":    limit,
	})
}

// GET /products/:id
func (h *ProductHandler) Get(c *gin.Context) {
	var product models.Product
	if err := h.db.Preload("Category").First(&product, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Product not found")
		return
	}
	utils.OK(c, http.StatusOK, "", product)
}

// POST /products  [admin]
func (h *ProductHandler) Create(c *gin.Context) {
	var input struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required,gt=0"`
		Stock       int     `json:"stock" binding:"gte=0"`
		ImageURL    string  `json:"image_url"`
		CategoryID  uint    `json:"category_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// Kiểm tra category tồn tại
	var cat models.Category
	if err := h.db.First(&cat, input.CategoryID).Error; err != nil {
		utils.Fail(c, http.StatusBadRequest, "Category not found")
		return
	}

	product := models.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		ImageURL:    input.ImageURL,
		CategoryID:  input.CategoryID,
	}
	if err := h.db.Create(&product).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Failed to create product")
		return
	}
	h.db.Preload("Category").First(&product, product.ID)
	utils.OK(c, http.StatusCreated, "Product created", product)
}

// PUT /products/:id  [admin]
func (h *ProductHandler) Update(c *gin.Context) {
	var product models.Product
	if err := h.db.First(&product, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Product not found")
		return
	}

	var input struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		Stock       int     `json:"stock"`
		ImageURL    string  `json:"image_url"`
		CategoryID  uint    `json:"category_id"`
	}
	c.ShouldBindJSON(&input)
	h.db.Model(&product).Updates(input)
	h.db.Preload("Category").First(&product, product.ID)
	utils.OK(c, http.StatusOK, "Product updated", product)
}

// DELETE /products/:id  [admin]
func (h *ProductHandler) Delete(c *gin.Context) {
	var product models.Product
	if err := h.db.First(&product, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Product not found")
		return
	}
	h.db.Delete(&product)
	utils.OK(c, http.StatusOK, "Product deleted", nil)
}
