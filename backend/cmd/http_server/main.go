package main

import (
	"backend/config"
	"backend/internal/handlers"
	"backend/internal/repository"
	"backend/internal/service"
	"backend/pkg/database"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	port         = ":8080"
	host         = "localhost"
	ReadTimeOut  = 10 * time.Second
	WriteTimeOut = 10 * time.Second
	idleTimeout  = 120 * time.Second
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	dbConfig := config.LoadConfigFromEnv()
	db, err := database.NewPostgresDB(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "projectManagement API is running"})
	})
	api := router.Group("/api/v1")
	{
		api.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "projectManagement API v1",
				"endpoints": gin.H{
					"users":         "/api/v1/users",
					"projects":      "/api/v1/projects",
					"projects/user": "/api/v1/projects/user",
				},
			})
		})
		users := api.Group("/users")
		{
			users.POST("/create", userHandler.CreateUserHandler)
			users.GET("/", userHandler.GetAllUsers)
		}
	}

	srv := &http.Server{
		Addr:         port,
		Handler:      router,
		WriteTimeout: WriteTimeOut,
		ReadTimeout:  ReadTimeOut,
		IdleTimeout:  idleTimeout,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutdown Server ...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server force shutdown:", err)
	}
	defer database.ClosePostgresDB(db)
}
