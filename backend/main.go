package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"editutor-tracker/internal/config"
	"editutor-tracker/internal/database"
	"editutor-tracker/internal/handlers"
	"editutor-tracker/internal/watcher"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file (from backend dir or parent dir)
	_ = godotenv.Load()
	_ = godotenv.Load("../.env")

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Start JSON file watcher
	w, err := watcher.New(cfg.KnowledgePath, db)
	if err != nil {
		log.Fatalf("Failed to create watcher: %v", err)
	}
	go w.Start()
	defer w.Stop()

	// Initial import of existing files
	if err := w.ImportAll(); err != nil {
		log.Printf("Warning: Failed to import existing files: %v", err)
	}

	// Setup Gin router
	router := gin.Default()

	// CORS middleware
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// Initialize handlers
	h := handlers.New(db, cfg)

	// API routes
	api := router.Group("/api")
	{
		// Knowledge
		api.GET("/knowledge", h.ListKnowledge)
		api.GET("/knowledge/stats", h.GetKnowledgeStats)

		// Tests
		api.POST("/test/generate", h.GenerateTest)
		api.POST("/test/submit", h.SubmitTest)
		api.GET("/test/history", h.GetTestHistory)
		api.GET("/test/:id", h.GetTest)

		// Progress
		api.GET("/progress", h.GetProgress)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutting down...")
		w.Stop()
		db.Close()
		os.Exit(0)
	}()

	// Start server
	log.Printf("Server starting on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
