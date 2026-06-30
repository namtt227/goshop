package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type OrderHandler struct{ db *gorm.DB }

func NewOrderHandler(db *gorm.DB) *OrderHandler { return &OrderHandler{db} }

// POST /orders  — tạo đơn từ giỏ hàng hiện tại
func (h *OrderHandler) Create(c *gin.Context) {
	userID, _ := c.Get("userID")

	var input struct {
		ShippingAddress string `json:"shipping_address" binding:"required"`
		Note            string `json:"note"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	// Lấy giỏ hàng
	var cartItems []models.CartItem
	h.db.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)
	if len(cartItems) == 0 {
		utils.Fail(c, http.StatusBadRequest, "Cart is empty")
		return
	}

	// Dùng transaction để đảm bảo tính toàn vẹn dữ liệu
	err := h.db.Transaction(func(tx *gorm.DB) error {
		var total float64
		var orderItems []models.OrderItem

		for _, ci := range cartItems {
			// Kiểm tra & trừ tồn kho (lock row để tránh oversell)
			var product models.Product
			if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&product, ci.ProductID).Error; err != nil {
				return err
			}
			if product.Stock < ci.Quantity {
				return &StockError{ProductName: product.Name}
			}
			tx.Model(&product).Update("stock", product.Stock-ci.Quantity)

			total += product.Price * float64(ci.Quantity)
			orderItems = append(orderItems, models.OrderItem{
				ProductID: ci.ProductID,
				Quantity:  ci.Quantity,
				UnitPrice: product.Price, // snapshot giá lúc mua
			})
		}

		// Tạo order
		order := models.Order{
			UserID:          userID.(uint),
			TotalAmount:     total,
			Status:          models.StatusPending,
			ShippingAddress: input.ShippingAddress,
			Note:            input.Note,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		// Gán order ID cho từng item
		for i := range orderItems {
			orderItems[i].OrderID = order.ID
		}
		if err := tx.Create(&orderItems).Error; err != nil {
			return err
		}

		// Xoá giỏ hàng sau khi đặt thành công
		tx.Where("user_id = ?", userID).Delete(&models.CartItem{})
		return nil
	})

	if err != nil {
		if se, ok := err.(*StockError); ok {
			utils.Fail(c, http.StatusBadRequest, "Not enough stock for: "+se.ProductName)
			return
		}
		utils.Fail(c, http.StatusInternalServerError, "Failed to create order")
		return
	}

	// Trả về order vừa tạo
	var order models.Order
	h.db.Preload("Items.Product").Where("user_id = ?", userID).Last(&order)
	utils.OK(c, http.StatusCreated, "Order placed successfully", order)
}

// GET /orders  — lịch sử đơn hàng của user
func (h *OrderHandler) ListMine(c *gin.Context) {
	userID, _ := c.Get("userID")
	var orders []models.Order
	h.db.Preload("Items.Product").Where("user_id = ?", userID).Order("created_at DESC").Find(&orders)
	utils.OK(c, http.StatusOK, "", orders)
}

// GET /orders/:id
func (h *OrderHandler) Get(c *gin.Context) {
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")

	var order models.Order
	query := h.db.Preload("Items.Product").Preload("User")

	// Admin xem được tất cả, user chỉ xem của mình
	if role != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	if err := query.First(&order, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Order not found")
		return
	}
	utils.OK(c, http.StatusOK, "", order)
}

// PATCH /orders/:id/cancel  — user tự huỷ đơn (chỉ khi pending)
func (h *OrderHandler) Cancel(c *gin.Context) {
	userID, _ := c.Get("userID")

	var order models.Order
	if err := h.db.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&order).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Order not found")
		return
	}
	if order.Status != models.StatusPending {
		utils.Fail(c, http.StatusBadRequest, "Can only cancel pending orders")
		return
	}

	// Hoàn trả tồn kho
	h.db.Transaction(func(tx *gorm.DB) error {
		var items []models.OrderItem
		tx.Where("order_id = ?", order.ID).Find(&items)
		for _, item := range items {
			tx.Model(&models.Product{}).Where("id = ?", item.ProductID).
				UpdateColumn("stock", gorm.Expr("stock + ?", item.Quantity))
		}
		tx.Model(&order).Update("status", models.StatusCancelled)
		return nil
	})

	utils.OK(c, http.StatusOK, "Order cancelled", nil)
}

// ── Admin endpoints ──────────────────────────────────────

// GET /admin/orders
func (h *OrderHandler) AdminList(c *gin.Context) {
	var orders []models.Order
	status := c.Query("status")
	query := h.db.Preload("Items.Product").Preload("User").Order("created_at DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query.Find(&orders)
	utils.OK(c, http.StatusOK, "", orders)
}

// PATCH /admin/orders/:id/status
func (h *OrderHandler) AdminUpdateStatus(c *gin.Context) {
	var input struct {
		Status models.OrderStatus `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	validStatuses := map[models.OrderStatus]bool{
		models.StatusPending:    true,
		models.StatusProcessing: true,
		models.StatusShipping:   true,
		models.StatusDelivered:  true,
		models.StatusCancelled:  true,
	}
	if !validStatuses[input.Status] {
		utils.Fail(c, http.StatusBadRequest, "Invalid status")
		return
	}

	var order models.Order
	if err := h.db.First(&order, c.Param("id")).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Order not found")
		return
	}

	h.db.Model(&order).Update("status", input.Status)
	utils.OK(c, http.StatusOK, "Order status updated", order)
}

// ── Custom error ─────────────────────────────────────────
type StockError struct{ ProductName string }

func (e *StockError) Error() string { return "not enough stock: " + e.ProductName }
