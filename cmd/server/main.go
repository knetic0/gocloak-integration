package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/knetic0/gocloak-integration/internal/auth"
	"github.com/knetic0/gocloak-integration/pkg/config"
	"go.uber.org/zap"
)

func init() {
	var logger *zap.Logger
	var err error

	if os.Getenv("PROFILE") == "production" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}

	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}

	zap.ReplaceGlobals(logger)
}

func main() {
	configuration := config.Read()
	defer zap.L().Sync()

	zap.L().Info("Server is starting...")

	app := fiber.New(fiber.Config{
		IdleTimeout:  5 * time.Second,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		Concurrency:  256 * 1024,
	})

	authMiddleware, err := auth.NewKeycloakMiddleware(&configuration.KeycloakConfig)
	if err != nil {
		zap.L().Error("Failed to initialize Keycloak middleware", zap.Error(err))
		os.Exit(1)
	}

	app.Use(authMiddleware.JwtMiddleware())

	app.Get("/greeting", func(c fiber.Ctx) error {
		user := c.Locals(auth.ContextKey).(*auth.KeycloakClaims)
		return c.JSON(fiber.Map{
			"message": fmt.Sprintf("Hello, %s!", user.PreferredUsername),
		})
	})

	app.Get("/greeting/:name", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": fmt.Sprintf("Hello, %s!", c.Params("name")),
		})
	})

	go func() {
		if err := app.Listen(fmt.Sprintf("0.0.0.0:%s", configuration.ServerConfig.Port)); err != nil {
			zap.L().Error("Failed to start server", zap.Error(err))
			os.Exit(1)
		}
	}()

	zap.L().Info("Server is running", zap.String("port", configuration.ServerConfig.Port))
	gracefulShutdown(app)
}

func gracefulShutdown(app *fiber.App) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan

	zap.L().Info("Shutting down gracefully...")

	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		zap.L().Error("Error during shutdown", zap.Error(err))
	}

	zap.L().Info("Server gracefully stopped")
}
