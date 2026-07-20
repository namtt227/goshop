package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type SearchHandler struct {
	db *gorm.DB
}

func NewSearchHandler(db *gorm.DB) *SearchHandler {
	return &SearchHandler{db: db}
}

// GET /api/v1/products/search?q=iphone&limit=10
func (h *SearchHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.Fail(c, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	if h.db == nil {
		utils.Fail(c, http.StatusServiceUnavailable, "Search is unavailable")
		return
	}

	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	var products []models.Product
	searchPattern := "%" + query + "%"
	searchQuery := h.db.Model(&models.Product{}).Preload("Category").Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)

	var total int64
	searchQuery.Count(&total)
	if limit > 0 {
		searchQuery.Limit(limit).Find(&products)
	}

	utils.OK(c, http.StatusOK, "", gin.H{
		"query":   query,
		"results": products,
		"total":   len(products),
		"matched": total,
	})
}
