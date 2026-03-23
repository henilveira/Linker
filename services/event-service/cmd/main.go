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

	"github.com/henilveira/linker/services/event-service/internal/consumer"
	"github.com/henilveira/linker/services/event-service/internal/handler"
	"github.com/henilveira/linker/services/event-service/internal/repository"
	"github.com/henilveira/linker/services/event-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if cfg.Server.Port == 0 || cfg.Server.Port == 3000 {
		cfg.Server.Port = 3002
	}

	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := database.RunMigrations(pool, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("[event-service] migrations applied successfully")

	producer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer producer.Close()

	repo := repository.NewPostgresEventRepository(pool)
	svc := service.NewEventService(repo, producer)
	hdl := handler.NewEventHandler(svc)

	app := fiber.New(fiber.Config{
		AppName:      "event-service",
		ErrorHandler: fiber.DefaultErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		if err := database.HealthCheck(c.Context(), pool); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}
		return c.JSON(fiber.Map{"status": "healthy"})
	})

	authMiddleware := auth.AuthMiddleware(cfg.JWT.Secret)

	app.Get("/api/v1/events", hdl.HandleListEvents)
	app.Get("/api/v1/events/:id", hdl.HandleGetEvent)
	app.Get("/api/v1/events/:id/participants", hdl.HandleGetParticipants)

	protected := app.Group("/api/v1", authMiddleware)
	protected.Post("/events", hdl.HandleCreateEvent)
	protected.Post("/events/:id/join", hdl.HandleJoinEvent)
	protected.Get("/users/:userId/events", hdl.HandleListUserEvents)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	idempotencyChecker := consumer.NewPostgresIdempotencyChecker(pool)

	userRegisteredConsumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID+"-user-registered",
		kafka.TopicUserRegistered,
		consumer.HandleUserRegistered,
		idempotencyChecker,
		nil,
	)

	braceletLinkedConsumer := kafka.NewConsumer(
		cfg.Kafka.Brokers,
		cfg.Kafka.GroupID+"-bracelet-linked",
		kafka.TopicBraceletLinked,
		consumer.HandleBraceletLinked,
		idempotencyChecker,
		nil,
	)

	go func() {
		log.Printf("[event-service] starting consumer for topic: %s", kafka.TopicUserRegistered)
		if err := userRegisteredConsumer.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("[event-service] user registered consumer error: %v", err)
		}
	}()

	go func() {
		log.Printf("[event-service] starting consumer for topic: %s", kafka.TopicBraceletLinked)
		if err := braceletLinkedConsumer.Start(ctx); err != nil && err != context.Canceled {
			log.Printf("[event-service] bracelet linked consumer error: %v", err)
		}
	}()

	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		log.Printf("[event-service] starting on %s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[event-service] shutting down...")

	cancel()

	if err := userRegisteredConsumer.Close(); err != nil {
		log.Printf("[event-service] error closing user registered consumer: %v", err)
	}
	if err := braceletLinkedConsumer.Close(); err != nil {
		log.Printf("[event-service] error closing bracelet linked consumer: %v", err)
	}

	if err := app.Shutdown(); err != nil {
		log.Printf("[event-service] error shutting down server: %v", err)
	}

	log.Println("[event-service] shutdown complete")
}
