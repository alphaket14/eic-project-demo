package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eic-project-demo/internal/events"
	"github.com/eic-project-demo/pkg/database"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/joho/godotenv"
)

var (
	version = "dev"
	port    = flag.Int("port", 8081, "Port to run the server on")
	env     = flag.String("env", "development", "Environment (development, staging, production)")
)

func main() {
	flag.Parse()

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Set Gin mode based on environment
	if *env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize logger
	logger := initLogger()

	// Load configuration
	dbConfig, err := database.LoadConfig()
	if err != nil {
		logger.Fatalf("Failed to load database config: %v", err)
	}

	natsConfig := events.LoadNATSConfig()

	// Initialize database
	db, err := database.NewPostgresDB(dbConfig)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize event bus
	eventBus, err := events.NewNATSEventBus(natsConfig)
	if err != nil {
		logger.Fatalf("Failed to create event bus: %v", err)
	}
	defer eventBus.Stop()

	// Initialize router
	router := initRouter(logger)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", *port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start event bus
	if err := eventBus.Start(); err != nil {
		logger.Fatalf("Failed to start event bus: %v", err)
	}

	// Start server in a goroutine
	go func() {
		logger.Infof("Starting Inventory Service on port %d (version: %s)", *port, version)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Inventory Service...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		logger.Errorf("Server forced to shutdown: %v", err)
	}

	// Stop event bus
	if err := eventBus.Stop(); err != nil {
		logger.Errorf("Failed to stop event bus: %v", err)
	}

	logger.Info("Inventory Service exited")
}

// initLogger initializes the logger
func initLogger() *logrus.Logger {
	logger := logrus.New()
	
	// Set log level based on environment
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		level = "info"
	}
	
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	
	logger.SetLevel(logLevel)
	
	// Set formatter
	if os.Getenv("APP_ENV") == "production" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}
	
	return logger
}

// initRouter initializes the Gin router with middleware and routes
func initRouter(logger *logrus.Logger) *gin.Engine {
	router := gin.New()

	// Add middleware
	router.Use(gin.Recovery())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "inventory-service",
			"version":   version,
			"timestamp": time.Now().UTC(),
		})
	})

	// Metrics endpoint
	router.GET("/metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "inventory-service",
			"version": version,
			"uptime":  time.Since(startTime).String(),
		})
	})

	return router
}

var startTime = time.Now()
