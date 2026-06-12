package main

import (
	"database/sql"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "modernc.org/sqlite"
	"go.uber.org/zap"

	"github.com/username/backend-ass/config"
	"github.com/username/backend-ass/internal/handler"
	"github.com/username/backend-ass/internal/logger"
	"github.com/username/backend-ass/internal/repository"
	"github.com/username/backend-ass/internal/routes"
	"github.com/username/backend-ass/internal/service"
)

func main() {
	logger.InitLogger()
	log := logger.GetLogger()
	defer func() {
		_ = log.Sync()
	}()

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration", zap.Error(err))
	}

	log.Info("Connecting to SQLite database...", zap.String("file", cfg.DBName))
	db, err := sql.Open("sqlite", cfg.DBName)
	if err != nil {
		log.Fatal("Database connection initialization failed", zap.Error(err))
	}
	defer db.Close()

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Error("Database connection validation failed (Ping failure)", zap.Error(err))
		os.Exit(1)
	}
	log.Info("Database connection validation successful")

	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		dob DATE NOT NULL
	);
	`
	log.Info("Ensuring database schema exists...")
	if _, err := db.Exec(schema); err != nil {
		log.Fatal("Failed to initialize database schema", zap.Error(err))
	}
	log.Info("Database schema validated successfully")

	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			log.Error("Unhandled request error", zap.Error(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "internal server error",
			})
		},
	})

	routes.SetupRoutes(app, userHandler)

	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Info("Server startup sequence complete", zap.String("port", cfg.AppPort))
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			log.Info("Server is shutting down...", zap.Error(err))
		}
	}()

	sig := <-shutdownChan
	log.Info("Shutdown signal received, shutting down gracefully", zap.String("signal", sig.String()))

	const shutdownTimeout = 5 * time.Second
	log.Info("Waiting for pending requests to resolve...", zap.Duration("timeout", shutdownTimeout))

	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
		log.Error("Server shutdown failed or timed out", zap.Error(err))
	} else {
		log.Info("Server shutdown completed successfully")
	}
}
