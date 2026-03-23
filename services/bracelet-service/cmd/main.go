package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/cache"
	"github.com/henilveira/linker/pkg/config"
	"github.com/henilveira/linker/pkg/database"
	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/bracelet-service/internal/consumer"
	"github.com/henilveira/linker/services/bracelet-service/internal/handler"
	"github.com/henilveira/linker/services/bracelet-service/internal/repository"
	"github.com/henilveira/linker/services/bracelet-service/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Connect to PostgreSQL
	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Run migrations
	if err := database.RunMigrations(pool, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("migrations completed successfully")

	// Connect to Redis
	redisClient := cache.NewClient(cfg.Redis)
	defer redisClient.Close()

	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	log.Println("connected to redis")

	// Create Kafka producer
	producer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer producer.Close()

	// Wire dependencies
	braceletRepo := repository.NewPostgresBraceletRepository(pool)
	braceletSvc := service.NewBraceletService(braceletRepo, producer, redisClient)
	braceletHandler := handler.NewBraceletHandler(braceletSvc)

	// Set up Kafka consumer for NFC scanned events
	idempotencyChecker := consumer.NewPostgresIdempotencyChecker(pool)
	nfcHandler := consumer.NewNFCConsumerHandler(braceletSvc, producer)
	dlqProducer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer dlqProducer.Close()

	nfcConsumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID,
		kafka.TopicNFCScanned,
		nfcHandler.Handle,
		idempotencyChecker,
		dlqProducer,
	)
	defer nfcConsumer.Close()

	// Start Kafka consumer in a goroutine
	consumerCtx, consumerCancel := context.WithCancel(context.Background())
	defer consumerCancel()

	go func() {
		log.Printf("starting NFC consumer on topic %s", kafka.TopicNFCScanned)
		if err := nfcConsumer.Start(consumerCtx); err != nil {
			if consumerCtx.Err() == nil {
				log.Printf("NFC consumer error: %v", err)
			}
		}
	}()

	// Set up Fiber
	app := fiber.New(fiber.Config{
		AppName:      "bracelet-service",
		ErrorHandler: defaultErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		if err := database.HealthCheck(c.Context(), pool); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}
		return c.JSON(fiber.Map{"status": "healthy"})
	})

	// Auth middleware
	authMiddleware := auth.AuthMiddleware(cfg.JWT.Secret)

	// Routes
	app.Post("/api/v1/nfc/scan", authMiddleware, braceletHandler.HandleNFCScan)

	protected := app.Group("/api/v1/bracelets", authMiddleware)
	protected.Post("/link", braceletHandler.HandleLinkBracelet)
	protected.Post("/", braceletHandler.HandleCreateBracelet)
	protected.Delete("/:id/link", braceletHandler.HandleUnlinkBracelet)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		log.Printf("bracelet-service starting on %s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down bracelet-service...")

	consumerCancel()

	if err := app.Shutdown(); err != nil {
		log.Printf("error shutting down server: %v", err)
	}

	log.Println("bracelet-service stopped")
}

func defaultErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    "INTERNAL_ERROR",
			"message": err.Error(),
		},
	})
}
