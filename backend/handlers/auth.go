package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"goshop/backend/kafka"
	"goshop/backend/models"
	"goshop/backend/utils"
)

type AuthHandler struct {
	db            *gorm.DB
	kafkaProducer *kafka.Producer // thêm dòng này
}

func NewAuthHandler(db *gorm.DB, producer *kafka.Producer) *AuthHandler { // thêm producer
	return &AuthHandler{db: db, kafkaProducer: producer}
}

// POST /auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var input struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
		Phone    string `json:"phone"`
		Address  string `json:"address"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var existing models.User
	if err := h.db.Where("email = ?", input.Email).First(&existing).Error; err == nil {
		utils.Fail(c, http.StatusConflict, "Email already registered")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashed),
		Phone:    input.Phone,
		Address:  input.Address,
		Role:     models.RoleUser,
	}
	if err := h.db.Create(&user).Error; err != nil {
		log.Printf("Failed to create user: %v", err)
		utils.Fail(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Gửi event Kafka sau khi tạo user thành công
	go h.kafkaProducer.PublishUserRegistered(kafka.UserRegisteredEvent{
		UserID: user.ID,
		Name:   user.Name,
		Email:  user.Email,
	})

	token, _ := utils.GenerateToken(user.ID, user.Email, string(user.Role))
	utils.OK(c, http.StatusCreated, "Registered successfully", gin.H{
		"token": token,
		"user":  user,
	})
}

// POST /auth/login — giữ nguyên
func (h *AuthHandler) Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User
	if err := h.db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	token, _ := utils.GenerateToken(user.ID, user.Email, string(user.Role))
	utils.OK(c, http.StatusOK, "Login successful", gin.H{
		"token": token,
		"user":  user,
	})
}

// GET /auth/me — giữ nguyên
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get("userID")
	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User not found")
		return
	}
	utils.OK(c, http.StatusOK, "", user)
}

// PUT /auth/me — giữ nguyên
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	var input struct {
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User
	if err := h.db.First(&user, userID).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "User not found")
		return
	}

	h.db.Model(&user).Updates(models.User{
		Name:    input.Name,
		Phone:   input.Phone,
		Address: input.Address,
	})
	utils.OK(c, http.StatusOK, "Profile updated", user)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var input struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User
	if err := h.db.Where("email = ?", input.Email).First(&user).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "Email not registered")
		return
	}

	otp := utils.GenerateOTP()
	otpHash, _ := bcrypt.GenerateFromPassword([]byte(otp), bcrypt.DefaultCost)

	if err := h.db.Where("email = ?", input.Email).Delete(&models.PasswordResetToken{}).Error; err != nil {
		log.Printf("Failed to clear old reset tokens for %s: %v", input.Email, err)
	}

	token := models.PasswordResetToken{
		OTPHash:   string(otpHash),
		Email:     input.Email,
		ExpiresAt: utils.Now().Add(15 * time.Minute),
	}
	if err := h.db.Create(&token).Error; err != nil {
		log.Printf("Failed to create password reset token for %s: %v", input.Email, err)
		utils.Fail(c, http.StatusInternalServerError, "Failed to create password reset token")
		return
	}

	if h.kafkaProducer != nil {
		go h.kafkaProducer.PublishPasswordReset(kafka.PasswordResetEvent{
			Email: input.Email,
			OTP:   otp,
		})
	}

	utils.OK(c, http.StatusOK, "Password reset OTP sent to email", gin.H{"email": input.Email})
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var input struct {
		Email string `json:"email" binding:"required,email"`
		OTP   string `json:"otp" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var token models.PasswordResetToken
	if err := h.db.Where("email = ?", input.Email).Order("created_at desc").First(&token).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "No pending password reset request found")
		return
	}

	if token.Used || token.ExpiresAt.Before(utils.Now()) {
		utils.Fail(c, http.StatusBadRequest, "OTP is expired or already used")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(token.OTPHash), []byte(input.OTP)); err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Invalid OTP")
		return
	}

	utils.OK(c, http.StatusOK, "OTP verified successfully", gin.H{"email": input.Email})
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var input struct {
		Email       string `json:"email" binding:"required,email"`
		OTP         string `json:"otp" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.Fail(c, http.StatusBadRequest, err.Error())
		return
	}

	var token models.PasswordResetToken
	if err := h.db.Where("email = ?", input.Email).Order("created_at desc").First(&token).Error; err != nil {
		utils.Fail(c, http.StatusNotFound, "No pending password reset request found")
		return
	}

	if token.Used || token.ExpiresAt.Before(utils.Now()) {
		utils.Fail(c, http.StatusBadRequest, "OTP is expired or already used")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(token.OTPHash), []byte(input.OTP)); err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Invalid OTP")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	if err := h.db.Model(&models.User{}).Where("email = ?", input.Email).Update("password", string(hashed)).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Failed to update password")
		return
	}

	if err := h.db.Model(&token).Update("used", true).Error; err != nil {
		log.Printf("Failed to mark reset token as used for %s: %v", input.Email, err)
	}

	utils.OK(c, http.StatusOK, "Password reset successfully", nil)
}
