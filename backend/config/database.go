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
		&models.PasswordResetToken{},
	)
	if err != nil {
		log.Fatalf("❌ Migration failed: %v", err)
	}
	log.Println("✅ Database migrated")
}

func SeedDB(db *gorm.DB) {
	// Seed admin user if no users exist
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := models.User{
			Name:     "Admin",
			Email:    "admin@goshop.com",
			Password: string(hashed),
			Role:     models.RoleAdmin,
		}
		db.Create(&admin)
	}

	// Seed categories if empty
	var catCount int64
	db.Model(&models.Category{}).Count(&catCount)
	var categories []models.Category
	if catCount == 0 {
		categories = []models.Category{
			{Name: "Điện tử", Description: "Điện thoại, laptop, phụ kiện"},
			{Name: "Thời trang", Description: "Quần áo, giày dép, túi xách"},
			{Name: "Thực phẩm", Description: "Đồ ăn, thức uống"},
			{Name: "Gia dụng", Description: "Thiết bị nhà cửa, đời sống"},
		}
		db.Create(&categories)
	} else {
		db.Find(&categories)
	}

	// Seed products if empty
	var prodCount int64
	db.Model(&models.Product{}).Count(&prodCount)
	if prodCount == 0 && len(categories) > 0 {
		catMap := make(map[string]uint)
		for _, c := range categories {
			catMap[c.Name] = c.ID
		}

		elecID := catMap["Điện tử"]
		fashionID := catMap["Thời trang"]
		foodID := catMap["Thực phẩm"]
		homeID := catMap["Gia dụng"]
		if homeID == 0 {
			homeID = elecID
		}

		products := []models.Product{
			// Electronics
			{Name: "iPhone 15 Pro Max", Description: "Apple iPhone 15 Pro Max 256GB Titan Tự Nhiên", Price: 29990000, Stock: 35, ImageURL: "https://images.unsplash.com/photo-1695048133142-1a20484d2569?w=500", CategoryID: elecID},
			{Name: "MacBook Pro 14 M3", Description: "Apple MacBook Pro 14 inch M3 Pro 18GB/512GB", Price: 49990000, Stock: 15, ImageURL: "https://images.unsplash.com/photo-1517336714731-489689fd1ca8?w=500", CategoryID: elecID},
			{Name: "Laptop Dell XPS 13", Description: "Dell XPS 13 Intel Core i7 16GB RAM 512GB SSD", Price: 35000000, Stock: 20, ImageURL: "https://images.unsplash.com/photo-1593642632823-8f785ba67e45?w=500", CategoryID: elecID},
			{Name: "Tai nghe Sony WH-1000XM5", Description: "Tai nghe chụp tai chống ồn chủ động không dây", Price: 7990000, Stock: 50, ImageURL: "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=500", CategoryID: elecID},
			{Name: "Apple Watch Series 9", Description: "Đồng hồ thông minh Apple Watch Series 9 GPS 41mm", Price: 10490000, Stock: 40, ImageURL: "https://images.unsplash.com/photo-1546868871-7041f2a55e12?w=500", CategoryID: elecID},
			{Name: "Bàn phím cơ Keychron K2", Description: "Bàn phím cơ không dây Bluetooth RGB Swappable", Price: 1950000, Stock: 60, ImageURL: "https://images.unsplash.com/photo-1587829741301-dc798b83add3?w=500", CategoryID: elecID},
			{Name: "Chuột Logitech MX Master 3S", Description: "Chuột không dây công cơ học chuẩn văn phòng cao cấp", Price: 2490000, Stock: 80, ImageURL: "https://images.unsplash.com/photo-1615663245857-ac93bb7c39e7?w=500", CategoryID: elecID},

			// Fashion
			{Name: "Áo thun Uniqlo Oversized", Description: "Áo thun Uniqlo AIRism Cotton 100% thoáng mát", Price: 399000, Stock: 150, ImageURL: "https://images.unsplash.com/photo-1521572267360-ee0c2909d518?w=500", CategoryID: fashionID},
			{Name: "Giày Nike Air Max 270", Description: "Giày thể thao nam Nike Air Max 270 phong cách năng động", Price: 3890000, Stock: 45, ImageURL: "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=500", CategoryID: fashionID},
			{Name: "Áo khoác Blazer Nam", Description: "Áo khoác Blazer phong cách Hàn Quốc trẻ trung", Price: 850000, Stock: 30, ImageURL: "https://images.unsplash.com/photo-1591047139829-d91aecb6caea?w=500", CategoryID: fashionID},
			{Name: "Balo Laptop Waterproof", Description: "Balo chống nước thời trang có ngăn đựng laptop 15.6 inch", Price: 550000, Stock: 90, ImageURL: "https://images.unsplash.com/photo-1553062407-98eeb64c6a62?w=500", CategoryID: fashionID},
			{Name: "Mũ bảo hiểm Royal M20", Description: "Mũ bảo hiểm 3/4 chính hãng phong cách Vintage", Price: 450000, Stock: 70, ImageURL: "https://images.unsplash.com/photo-1558981806-ec527fa84c39?w=500", CategoryID: fashionID},

			// Food & Drink
			{Name: "Cà phê Arabica Highlands", Description: "Cà phê hạt nguyên chất Highlands Coffee gói 500g", Price: 145000, Stock: 200, ImageURL: "https://images.unsplash.com/photo-1559056199-641a0ac8b55e?w=500", CategoryID: foodID},
			{Name: "Trà xanh Thái Nguyên thượng hạng", Description: "Trà đinh Thái Nguyên sấy khô tự nhiên 200g", Price: 220000, Stock: 100, ImageURL: "https://images.unsplash.com/photo-1576092768241-dec231879fc3?w=500", CategoryID: foodID},
			{Name: "Hạt Macca Úc nứt vỏ", Description: "Hạt Macca Úc sấy giòn gói 500g kèm dụng cụ tách vỏ", Price: 180000, Stock: 120, ImageURL: "https://images.unsplash.com/photo-1544145945-f90425340c7e?w=500", CategoryID: foodID},

			// Home Appliances
			{Name: "Nồi chiên không dầu Philips 6.2L", Description: "Nồi chiên không dầu dung tích lớn công nghệ Rapid Air", Price: 2990000, Stock: 25, ImageURL: "https://images.unsplash.com/photo-1585515320310-259814833e62?w=500", CategoryID: homeID},
			{Name: "Máy lọc không khí Xiaomi 4 Compact", Description: "Máy lọc không khí thông minh cho phòng 27m2", Price: 1890000, Stock: 35, ImageURL: "https://images.unsplash.com/photo-1585771724684-38269d6639fd?w=500", CategoryID: homeID},
		}
		db.Create(&products)
	}

	log.Println("✅ Database seeded successfully")
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
