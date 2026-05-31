package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Deepansusingh/leetcode-tracker/internal/auth"
	"github.com/Deepansusingh/leetcode-tracker/internal/config"
	"github.com/Deepansusingh/leetcode-tracker/internal/database"
	"github.com/Deepansusingh/leetcode-tracker/internal/middleware"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	authRepo := auth.NewRepository(db)
	authHandler := auth.NewHandler(authRepo, cfg)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "server running",
		})
	})

	// Public routes
	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		protected.GET("/me", authHandler.Me)
	}

	log.Println("Server running on port", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}