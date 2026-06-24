package main

import (
	"database/sql"
	"exam-allocation/config"
	"exam-allocation/internal/handler"
	"exam-allocation/internal/repository"
	"exam-allocation/internal/service"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load config
	cfg := config.Load()

	// Connect to MySQL with retry
	db := connectMySQL(cfg)
	defer db.Close()

	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr(),
		Password: cfg.RedisPassword,
		DB:       0,
	})

	// Setup layers
	repo := repository.NewRepository(db)
	svc := service.NewAllocationService(repo, rdb)
	h := handler.NewHandler(svc)

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Exam Allocation Engine is running",
		})
	})

	// Routes
	setupRoutes(r, h)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// connectMySQL retries DB connection until MySQL is ready
func connectMySQL(cfg *config.Config) *sql.DB {
	var db *sql.DB
	var err error

	for i := 1; i <= 10; i++ {
		db, err = sql.Open("mysql", cfg.DSN())
		if err == nil {
			if pingErr := db.Ping(); pingErr == nil {
				log.Println("Connected to MySQL successfully")
				return db
			}
		}
		log.Printf("MySQL not ready, retrying... (%d/10)", i)
		time.Sleep(3 * time.Second)
	}

	log.Fatalf("Failed to connect to MySQL after 10 attempts: %v", err)
	return nil
}
