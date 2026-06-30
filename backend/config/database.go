package config

import (
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"goshop/backend/models"
)

func ConnectDB() *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Ho_Chi_Minh",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "password"),
		getEnv("DB_NAME", "goshop"),
		getEnv("DB_PORT", "5432"),
	)
	fmt.Println("Connecting to database with DSN:", dsn) // Debugging line

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	log.Println("✅ Database connected")
	return db
}

func MigrateDB(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatalf("❌ Migration failed: %v", err)
	}
	log.Println("✅ Database migrated")
}

func SeedDB(db *gorm.DB) {
	// Seed admin user
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := models.User{
		Name:     "Admin",
		Email:    "admin@goshop.com",
		Password: string(hashed),
		Role:     models.RoleAdmin,
	}
	db.Create(&admin)

	// Seed categories
	categories := []models.Category{
		{Name: "Điện tử", Description: "Điện thoại, laptop, phụ kiện"},
		{Name: "Thời trang", Description: "Quần áo, giày dép, túi xách"},
		{Name: "Thực phẩm", Description: "Đồ ăn, thức uống"},
	}
	db.Create(&categories)

	// Seed products
	products := []models.Product{
		{Name: "iPhone 15 Pro", Description: "Apple iPhone 15 Pro 256GB", Price: 28990000, Stock: 50, CategoryID: categories[0].ID},
		{Name: "Laptop Dell XPS 13", Description: "Dell XPS 13 Intel Core i7", Price: 35000000, Stock: 20, CategoryID: categories[0].ID},
		{Name: "Tai nghe Sony WH-1000XM5", Description: "Chống ồn cao cấp", Price: 7990000, Stock: 100, CategoryID: categories[0].ID},
		{Name: "Áo thun Uniqlo", Description: "Cotton 100%, nhiều màu", Price: 299000, Stock: 200, CategoryID: categories[1].ID},
		{Name: "Giày Nike Air Max", Description: "Running shoes", Price: 2500000, Stock: 80, CategoryID: categories[1].ID},
		{Name: "Cà phê Highlands", Description: "Gói 500g", Price: 95000, Stock: 500, CategoryID: categories[2].ID},
	}
	db.Create(&products)

	log.Println("✅ Database seeded")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
