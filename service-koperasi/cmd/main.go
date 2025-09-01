package main

import (
	"database/sql"
	"log/slog"
	"os"
	"substack-pki/openapi-dona/pkg/middleware"

	"substack-pki/service-koperasi/internal/handler"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found, using default values")
	}

	port := os.Getenv("KOPERASI_PORT")
	if port == "" {
		port = "8000"
	}

	// Initialize Gin router
	router := gin.Default()
	router.Use(middleware.PayloadLogger())

	db, err := connectDB()
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	// Initialize service
	server := handler.NewServer(db)

	// API routes
	router.POST("/allowance/transfer", server.HandleAllowanceTransfer)
	router.GET("/member/:phone", server.HandleMemberDetail)

	slog.Info("Starting koperasi service", "port", port)
	if err := router.Run(":" + port); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func connectDB() (*sql.DB, error) {
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=substack_pki sslmode=disable"
	return sql.Open("postgres", connStr)
}
