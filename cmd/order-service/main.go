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

	"github.com/eic-project-demo/internal/handlers"
	"github.com/eic-project-demo/internal/services"
	"github.com/eic-project-demo/internal/repository"
	"github.com/eic-project-demo/pkg/database"
	"github.com/eic-project-demo/pkg/events"
	"github.com/eic-project-demo/pkg/auth"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/logger"
	"github.com/sirupsen/logrus"
	"github.com/joho/godotenv"
)

var (
	version = "dev"
	port    = flag.Int("port", 8080, "Port to run the server on")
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

	// Initialize repositories
	orderRepo := repository.NewOrderRepository(db)

	// Initialize services
	orderService := services.NewOrderService(orderRepo, eventBus)

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)

	// Initialize router
	router := initRouter(orderHandler, logger)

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
		logger.Infof("Starting Order Service on port %d (version: %s)", *port, version)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Order Service...")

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

	logger.Info("Order Service exited")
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
func initRouter(orderHandler *handlers.OrderHandler, logger *logrus.Logger) *gin.Engine {
	router := gin.New()

	// Add middleware
	router.Use(gin.Recovery())
	router.Use(logger.SetStream(&gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			return fmt.Sprintf("%s | %s | %d | %s | %s | %s\n",
				param.TimeStamp.Format("2006/01/02 - 15:04:05"),
				param.Method,
				param.StatusCode,
				param.Latency,
				param.ClientIP,
				param.Path,
			)
		},
		Output: gin.DefaultWriter,
	}))

	// CORS middleware
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"http://localhost:3000", "http://localhost:8080"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(corsConfig))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "order-service",
			"version":   version,
			"timestamp": time.Now().UTC(),
		})
	})

	// Metrics endpoint
	router.GET("/metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "order-service",
			"version": version,
			"uptime":  time.Since(startTime).String(),
		})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Order routes
		orders := api.Group("/orders")
		{
			orders.POST("/", orderHandler.CreateOrder)
			orders.GET("/", orderHandler.ListOrders)
			orders.GET("/:id", orderHandler.GetOrder)
			orders.PUT("/:id", orderHandler.UpdateOrder)
			orders.DELETE("/:id", orderHandler.CancelOrder)
		}

		// Customer routes
		customers := api.Group("/customers")
		{
			customers.GET("/:id/orders", orderHandler.GetCustomerOrders)
		}
	}

	return router
}

var startTime = time.Now()
