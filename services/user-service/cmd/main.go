package main

import (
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
	"github.com/henilveira/linker/services/user-service/internal/event"
	"github.com/henilveira/linker/services/user-service/internal/handler"
	"github.com/henilveira/linker/services/user-service/internal/repository"
	"github.com/henilveira/linker/services/user-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	if cfg.Server.Port == 3000 {
		cfg.Server.Port = 3001
	}

	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	if err := database.RunMigrations(pool, "migrations"); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	log.Println("database migrations applied successfully")

	redisClient := cache.NewClient(cfg.Redis)
	defer redisClient.Close()

	producer := kafka.NewProducer(cfg.Kafka.Brokers)
	defer producer.Close()

	publisher := event.NewPublisher(producer)

	userRepo := repository.NewPostgresUserRepository(pool)
	userService := service.NewUserService(userRepo, publisher, redisClient, cfg.JWT)

	authHandler := handler.NewAuthHandler(userService, cfg.JWT)
	userHandler := handler.NewUserHandler(userService)

	app := fiber.New(fiber.Config{
		AppName:      "Linker User Service",
		ErrorHandler: defaultErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		if err := database.HealthCheck(c.Context(), pool); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"status": "unhealthy",
				"error":  err.Error(),
			})
		}
		return c.JSON(fiber.Map{"status": "healthy"})
	})

	// Public routes
	app.Post("/api/v1/auth/:provider", authHandler.HandleOAuthLogin)
	app.Post("/api/v1/auth/refresh", authHandler.HandleRefresh)

	// Protected routes
	api := app.Group("/api/v1", auth.AuthMiddleware(cfg.JWT.Secret))
	api.Post("/users", userHandler.HandleCreateUser)
	api.Get("/users/me", userHandler.HandleGetMe)
	api.Get("/users/:id", userHandler.HandleGetUser)
	api.Patch("/users/:id", userHandler.HandleUpdateUser)
	api.Get("/users/:id/social", userHandler.HandleGetSocialLinks)
	api.Put("/users/:id/social", userHandler.HandleSetSocialLinks)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		log.Printf("user-service starting on %s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down user-service...")

	if err := app.Shutdown(); err != nil {
		log.Printf("error during server shutdown: %v", err)
	}

	log.Println("user-service stopped")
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
