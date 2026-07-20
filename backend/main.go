package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"goshop/backend/config"
	"goshop/backend/kafka"
	"goshop/backend/routes"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file, using environment variables")
	}

	db := config.ConnectDB()
	config.MigrateDB(db)
	config.SeedDB(db)
	redisClient := config.ConnectRedis()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	producer := kafka.NewProducer(config.LoadKafkaConfig())
	routes.SetupRoutes(r, db, producer, redisClient)
	port := os.Getenv("PORT")
	log.Printf("GoShop API running on http://localhost:%s/api/v1", port)
	r.Run(":" + port)
}
