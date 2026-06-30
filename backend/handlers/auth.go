package handlers

import (
	"log"
	"net/http"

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
