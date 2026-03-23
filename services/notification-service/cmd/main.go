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
	"github.com/henilveira/linker/services/notification-service/internal/consumer"
	"github.com/henilveira/linker/services/notification-service/internal/handler"
	"github.com/henilveira/linker/services/notification-service/internal/repository"
	"github.com/henilveira/linker/services/notification-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := database.RunMigrations(pool, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	// Repositories
	pushTokenRepo := repository.NewPostgresPushTokenRepository(pool)
	idempotencyChecker := repository.NewPostgresIdempotencyChecker(pool)

	// Services
	pushService := service.NewPushService(pushTokenRepo)

	// Handlers
	deviceHandler := handler.NewDeviceHandler(pushService)

	// Kafka consumers
	connectionConsumer := consumer.NewConnectionConsumer(pushService)
	dlqProducer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer dlqProducer.Close()

	requestedConsumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID+"-notification-requested",
		kafka.TopicConnectionRequested,
		connectionConsumer.HandleConnectionRequested,
		idempotencyChecker,
		dlqProducer,
	)
	defer requestedConsumer.Close()

	createdConsumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID+"-notification-created",
		kafka.TopicConnectionCreated,
		connectionConsumer.HandleConnectionCreated,
		idempotencyChecker,
		dlqProducer,
	)
	defer createdConsumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Printf("[consumer] starting connection.requested consumer")
		if err := requestedConsumer.Start(ctx); err != nil {
			log.Printf("[consumer] connection.requested consumer stopped: %v", err)
		}
	}()

	go func() {
		log.Printf("[consumer] starting connection.created consumer")
		if err := createdConsumer.Start(ctx); err != nil {
			log.Printf("[consumer] connection.created consumer stopped: %v", err)
		}
	}()

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "notification-service",
		ErrorHandler: fiber.DefaultErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "notification-service"})
	})

	// Routes
	authMiddleware := auth.AuthMiddleware(cfg.JWT.Secret)
	protected := app.Group("/api/v1/devices", authMiddleware)
	protected.Post("/", deviceHandler.HandleRegisterToken)
	protected.Delete("/:token", deviceHandler.HandleUnregisterToken)

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("[main] shutting down...")
		cancel()
		_ = app.Shutdown()
	}()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("[main] notification-service starting on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
