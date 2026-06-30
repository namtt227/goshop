package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type CartHandler struct{ db *gorm.DB }

func NewCartHandler(db *gorm.DB) *CartHandler { return &CartHandler{db} }

// GET /cart
func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	var items []models.CartItem
	h.db.Preload("Product.Category").Where("user_id = ?", userID).Find(&items)

	// Tính tổng tiền
	var total float64
	for _, item := range items {
		total += item.Product.Price * float64(item.Quantity)
	}

	utils.OK(c, http.StatusOK, "", gin.H{
		"items": items,
		"total": total,
	})
}

	// POST /cart/items
	func (h *CartHandler) AddItem(c *gin.Context) {
		userID, _ := c.Get("userID")

		var input struct {
			ProductID uint `json:"product_id" binding:"required"`
			Quantity  int  `json:"quantity" binding:"required,gt=0"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			utils.Fail(c, http.StatusBadRequest, err.Error())
			return
		}

	// Kiểm tra product tồn tại và còn hàng
	var product models.Product
	if err := h.db.First(&product, input.ProductID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Product not found")
		return
	}
	if product.Stock < input.Quantity {
		utils.Fail(c, http.StatusBadRequest, "Not enough stock")
		return
	}

	// Nếu sản phẩm đã có trong giỏ → cộng thêm số lượng
	var existing models.CartItem
	err := h.db.Where("user_id = ? AND product_id = ?", userID, input.ProductID).First(&existing).Error
	if err == nil {
		newQty := existing.Quantity + input.Quantity
		if product.Stock < newQty {
			utils.Fail(c, http.StatusBadRequest, "Not enough stock")
			return
		}
		h.db.Model(&existing).Update("quantity", newQty)
		h.db.Preload("Product").First(&existing, existing.ID)
		utils.OK(c, http.StatusOK, "Cart updated", existing)
		return
	}

	item := models.CartItem{
		UserID:    userID.(uint),
		ProductID: input.ProductID,
		Quantity:  input.Quantity,
	}
	h.db.Create(&item)
	h.db.Preload("Product").First(&item, item.ID)
	utils.OK(c, http.StatusCreated, "Item added to cart", item)
}

// PATCH /cart/items/:id
func (h *CartHandler) UpdateItem(c *gin.Context) {
	userID, _ := c.Get("userID")

	var item models.CartItem
	if err := h.db.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&item).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Cart item not found")
		return
	}

	var input struct {
		Quantity int `json:"quantity" binding:"required,gt=0"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var product models.Product
	h.db.First(&product, item.ProductID)
	if product.Stock < input.Quantity {
		utils.Fail(c, http.StatusBadRequest, "Not enough stock")
		return
	}

	h.db.Model(&item).Update("quantity", input.Quantity)
	utils.OK(c, http.StatusOK, "Cart item updated", item)
}

// DELETE /cart/items/:id
func (h *CartHandler) RemoveItem(c *gin.Context) {
	userID, _ := c.Get("userID")

	var item models.CartItem
	if err := h.db.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&item).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Cart item not found")
		return
	}

	h.db.Delete(&item)
	utils.OK(c, http.StatusOK, "Item removed from cart", nil)
}

// DELETE /cart
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	h.db.Where("user_id = ?", userID).Delete(&models.CartItem{})
	utils.OK(c, http.StatusOK, "Cart cleared", nil)
}


