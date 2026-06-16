// Package main is the entry point for the user-api server.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/config"
	sqlcdb "github.com/Bhanudheeravath15/user-api-go-fiber/internal/db/sqlc"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/handler"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/repository"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/router"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/service"
	"go.uber.org/zap"
)

func main() {
	// --- Config ---
	cfg := config.Load()

	// --- Logger ---
	var logger *zap.Logger
	var err error
	if cfg.AppEnv == "production" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}
	if err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer func() { _ = logger.Sync() }()

	// --- Database ---
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("database ping failed", zap.Error(err))
	}
	logger.Info("database connected successfully")

	// --- Wire up layers ---
	queries := sqlcdb.New(pool)
	userRepo := repository.NewUserRepository(queries)
	userSvc := service.NewUserService(userRepo, logger, cfg.PageSize)
	userHdlr := handler.NewUserHandler(userSvc, logger)

	// --- Fiber App ---
	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Recover from panics and return 500.
	app.Use(recover.New())

	// --- Routes ---
	router.Setup(app, userHdlr, logger)

	// --- Run + Graceful shutdown ---
	go func() {
		logger.Info("server starting", zap.String("port", cfg.ServerPort))
		if err := app.Listen(":" + cfg.ServerPort); err != nil {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		logger.Error("shutdown error", zap.Error(err))
	}
	logger.Info("server stopped cleanly")
}
