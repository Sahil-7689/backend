package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"github.com/username/backend-ass/internal/logger"
)

func RequestLogger() fiber.Handler {
	log := logger.GetLogger()

	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		latency := time.Since(start)
		status := c.Response().StatusCode()

		logFields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.String("ip", c.IP()),
			zap.Duration("latency", latency),
		}

		if err != nil {
			logFields = append(logFields, zap.Error(err))
			log.Error("HTTP request failed", logFields...)
			return err
		}

		if status >= 500 {
			log.Error("HTTP request server error", logFields...)
		} else if status >= 400 {
			log.Warn("HTTP request client error", logFields...)
		} else {
			log.Info("HTTP request success", logFields...)
		}

		return nil
	}
}
