package handlers

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"goshop/backend/models"
	"goshop/backend/utils"
)

type PaymentHandler struct {
	db *gorm.DB
}

func NewPaymentHandler(db *gorm.DB) *PaymentHandler {
	return &PaymentHandler{db: db}
}

// POST /payment/vnpay-url
func (h *PaymentHandler) CreateVNPayURL(c *gin.Context) {
	userID, _ := c.Get("userID")

	var input struct {
		OrderID uint `json:"order_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var order models.Order
	if err := h.db.First(&order, input.OrderID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Order not found")
		return
	}

	if order.UserID != userID.(uint) {
		utils.Fail(c, http.StatusForbidden, "You do not own this order")
		return
	}

	tmnCode := os.Getenv("VNPAY_TMN_CODE")
	hashSecret := os.Getenv("VNPAY_HASH_SECRET")
	vnpayURL := os.Getenv("VNPAY_URL")
	returnURL := os.Getenv("VNPAY_RETURN_URL")

	if tmnCode == "" || hashSecret == "" || vnpayURL == "" || returnURL == "" {
		log.Println("VNPAY credentials are missing in env configuration")
		utils.Fail(c, http.StatusInternalServerError, "VNPAY configuration is incomplete")
		return
	}

	createDate := time.Now().Format("20060102150405")
	amount := int64(order.TotalAmount * 100)

	params := map[string]string{
		"vnp_Version":    "2.1.0",
		"vnp_Command":    "pay",
		"vnp_TmnCode":    tmnCode,
		"vnp_Amount":     strconv.FormatInt(amount, 10),
		"vnp_CreateDate": createDate,
		"vnp_CurrCode":   "VND",
		"vnp_IpAddr":     c.ClientIP(),
		"vnp_Locale":     "vn",
		"vnp_OrderInfo":  fmt.Sprintf("Thanh toan don hang %d", order.ID),
		"vnp_OrderType":  "other",
		"vnp_ReturnUrl":  returnURL,
		"vnp_TxnRef":     strconv.FormatUint(uint64(order.ID), 10),
	}

	queryString, secureHash := buildSecureHash(hashSecret, params)
	paymentURL := fmt.Sprintf("%s?%s&vnp_SecureHash=%s", vnpayURL, queryString, secureHash)

	utils.OK(c, http.StatusOK, "Payment URL generated successfully", gin.H{"payment_url": paymentURL})
}

// GET /payment/vnpay-return
func (h *PaymentHandler) VNPayReturn(c *gin.Context) {
	queryParams := c.Request.URL.Query()
	hashSecret := os.Getenv("VNPAY_HASH_SECRET")

	params := make(map[string]string)
	var secureHashReceived string

	for key, values := range queryParams {
		if len(values) > 0 {
			if key == "vnp_SecureHash" {
				secureHashReceived = values[0]
			} else if strings.HasPrefix(key, "vnp_") {
				params[key] = values[0]
			}
		}
	}

	_, secureHashCalculated := buildSecureHash(hashSecret, params)

	orderIDStr := queryParams.Get("vnp_TxnRef")
	responseCode := queryParams.Get("vnp_ResponseCode")

	frontendURL := "http://localhost:5173/orders"

	if !strings.EqualFold(secureHashReceived, secureHashCalculated) {
		log.Printf("VNPAY: Signature verification failed. Calculated: %s, Received: %s", secureHashCalculated, secureHashReceived)
		c.Redirect(http.StatusFound, fmt.Sprintf("%s?payment=error&message=invalid_signature", frontendURL))
		return
	}

	var orderID uint64
	if id, err := strconv.ParseUint(orderIDStr, 10, 64); err == nil {
		orderID = id
	}

	if responseCode == "00" {
		// Update Order Status to Processing (paid)
		var order models.Order
		if err := h.db.First(&order, uint(orderID)).Error; err == nil {
			if order.Status == models.StatusPending {
				order.Status = models.StatusProcessing
				h.db.Save(&order)
				log.Printf("VNPAY: Order #%d paid successfully via Return callback", orderID)
			}
			c.Redirect(http.StatusFound, fmt.Sprintf("%s?payment=success&id=%d", frontendURL, orderID))
			return
		}
	}

	log.Printf("VNPAY: Payment failed/cancelled for order #%d with code %s", orderID, responseCode)
	c.Redirect(http.StatusFound, fmt.Sprintf("%s?payment=failed&id=%d&code=%s", frontendURL, orderID, responseCode))
}

// GET /payment/vnpay-ipn (Server-to-server callback)
func (h *PaymentHandler) VNPayIPN(c *gin.Context) {
	queryParams := c.Request.URL.Query()
	hashSecret := os.Getenv("VNPAY_HASH_SECRET")

	params := make(map[string]string)
	var secureHashReceived string

	for key, values := range queryParams {
		if len(values) > 0 {
			if key == "vnp_SecureHash" {
				secureHashReceived = values[0]
			} else if strings.HasPrefix(key, "vnp_") {
				params[key] = values[0]
			}
		}
	}

	_, secureHashCalculated := buildSecureHash(hashSecret, params)

	if !strings.EqualFold(secureHashReceived, secureHashCalculated) {
		c.JSON(http.StatusOK, gin.H{"RspCode": "97", "Message": "Invalid signature"})
		return
	}

	orderIDStr := queryParams.Get("vnp_TxnRef")
	amountStr := queryParams.Get("vnp_Amount")
	responseCode := queryParams.Get("vnp_ResponseCode")

	orderIDParsed, err := strconv.ParseUint(orderIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"RspCode": "01", "Message": "Order not found"})
		return
	}

	var order models.Order
	if err := h.db.First(&order, uint(orderIDParsed)).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"RspCode": "01", "Message": "Order not found"})
		return
	}

	// Verify amount (VNPAY amount is * 100)
	amountReceived, _ := strconv.ParseInt(amountStr, 10, 64)
	expectedAmount := int64(order.TotalAmount * 100)
	if amountReceived != expectedAmount {
		c.JSON(http.StatusOK, gin.H{"RspCode": "04", "Message": "Invalid amount"})
		return
	}

	// Verify status
	if order.Status != models.StatusPending {
		c.JSON(http.StatusOK, gin.H{"RspCode": "02", "Message": "Order already confirmed"})
		return
	}

	if responseCode == "00" {
		order.Status = models.StatusProcessing
		h.db.Save(&order)
		log.Printf("VNPAY: Order #%d paid successfully via IPN", order.ID)
	} else {
		order.Status = models.StatusCancelled
		h.db.Save(&order)
		log.Printf("VNPAY: Order #%d payment failed via IPN with code: %s", order.ID, responseCode)
	}

	c.JSON(http.StatusOK, gin.H{"RspCode": "00", "Message": "Confirm success"})
}

// Helper to build signature string and HMAC-SHA512 hash
func buildSecureHash(secretKey string, params map[string]string) (string, string) {
	var keys []string
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, url.QueryEscape(params[k])))
	}

	queryString := strings.Join(parts, "&")
	// VNPay requires "%20" instead of "+" for spaces in url encoding
	queryString = strings.ReplaceAll(queryString, "+", "%20")

	h := hmac.New(sha512.New, []byte(secretKey))
	h.Write([]byte(queryString))
	return queryString, strings.ToUpper(hex.EncodeToString(h.Sum(nil)))
}
