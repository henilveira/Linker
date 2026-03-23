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
	"github.com/henilveira/linker/pkg/config"
	"github.com/henilveira/linker/pkg/database"
	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/connection-service/internal/consumer"
	"github.com/henilveira/linker/services/connection-service/internal/handler"
	"github.com/henilveira/linker/services/connection-service/internal/repository"
	"github.com/henilveira/linker/services/connection-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Database
	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Migrations
	if err := database.RunMigrations(pool, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("[connection-service] migrations completed")

	// Kafka producer
	producer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer producer.Close()

	// Wiring
	repo := repository.NewPostgresConnectionRepository(pool)
	svc := service.NewConnectionService(repo, producer)
	hdl := handler.NewConnectionHandler(svc)

	// Kafka consumers
	idempotencyChecker := consumer.NewPostgresIdempotencyChecker(pool)
	dlqProducer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer dlqProducer.Close()

	requestedConsumer := consumer.NewConnectionRequestedConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID,
		svc,
		idempotencyChecker,
		dlqProducer,
	)
	defer requestedConsumer.Close()

	acceptedConsumer := consumer.NewConnectionAcceptedConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID,
		idempotencyChecker,
		dlqProducer,
	)
	defer acceptedConsumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consumers in goroutines
	go func() {
		log.Println("[connection-service] starting connection.requested consumer")
		if err := requestedConsumer.Start(ctx); err != nil {
			log.Printf("[connection-service] connection.requested consumer stopped: %v", err)
		}
	}()

	go func() {
		log.Println("[connection-service] starting connection.accepted consumer")
		if err := acceptedConsumer.Start(ctx); err != nil {
			log.Printf("[connection-service] connection.accepted consumer stopped: %v", err)
		}
	}()

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "connection-service",
		ErrorHandler: fiber.DefaultErrorHandler,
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

	// Routes
	authMiddleware := auth.AuthMiddleware(cfg.JWT.Secret)
	protected := app.Group("/api/v1/connections", authMiddleware)
	protected.Get("/", hdl.HandleListConnections)
	protected.Get("/pending", hdl.HandleGetPendingRequests)
	protected.Get("/:id", hdl.HandleGetConnection)
	protected.Post("/accept/:id", hdl.HandleAcceptRequest)
	protected.Post("/reject/:id", hdl.HandleRejectRequest)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("[connection-service] shutting down...")
		cancel()
		_ = app.Shutdown()
	}()

	port := cfg.Server.Port
	if port == 0 {
		port = 3004
	}
	addr := fmt.Sprintf(":%d", port)
	log.Printf("[connection-service] starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
