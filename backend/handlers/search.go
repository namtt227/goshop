package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"goshop/backend/search"
	"goshop/backend/utils"
)

type SearchHandler struct {
	esClient *search.Client
}

func NewSearchHandler(esClient *search.Client) *SearchHandler {
	return &SearchHandler{esClient: esClient}
}

// GET /api/v1/products/search?q=iphone&limit=10
func (h *SearchHandler) SearchProducts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		utils.Fail(c, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	if h.esClient == nil {
		utils.Fail(c, http.StatusServiceUnavailable, "Search is unavailable")
		return
	}

	limit := 10
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	products, err := h.esClient.SearchProducts(query, limit)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Search failed: "+err.Error())
		return
	}

	utils.OK(c, http.StatusOK, "", gin.H{
		"query":   query,
		"results": products,
		"total":   len(products),
	})
}
