package main

import (
	"database/sql"
	"log/slog"
	"os"

	"substack-pki/openapi-dona/internal/handler"
	"substack-pki/openapi-dona/pkg/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found, using default values")
	}

	port := os.Getenv("DONA_PORT")
	if port == "" {
		port = "9000"
	}

	db, err := connectDB()
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	server := service.NewServer(db)

	// Initialize Gin router
	router := gin.Default()
	router.Use(middleware.PayloadLogger())

	// API routes
	router.POST("/v1.0/emoney/topup.htm", middleware.AuthMiddleware(db), server.HandleTopup)

	router.POST("/v1.0/simulation/init-member", server.HandleInitMember)
	router.POST("/v1.0/simulation/init-partner", server.HandleInitPartner)
	router.GET("/v1.0/simulation/members/:phone", server.HandleDetailMember)
	router.POST("/v1.0/simulation/sign", server.HandleValidateSignature)

	slog.Info("Starting dona service", "port", port)
	if err := router.Run(":" + port); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func connectDB() (*sql.DB, error) {
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=substack_pki sslmode=disable"
	return sql.Open("postgres", connStr)
}
