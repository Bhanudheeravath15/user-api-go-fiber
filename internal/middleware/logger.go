package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// ZapLogger returns a Fiber middleware that logs every HTTP request via
// Uber Zap. Status code selects the log level (error/warn/info).
func ZapLogger(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process the request.
		err := c.Next()

		duration := time.Since(start)
		requestID, _ := c.Locals(RequestIDHeader).(string)
		status := c.Response().StatusCode()

		logFn := logger.Info
		switch {
		case status >= 500:
			logFn = logger.Error
		case status >= 400:
			logFn = logger.Warn
		}

		logFn("http request",
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Duration("duration", duration),
			zap.String("ip", c.IP()),
			zap.String("user_agent", c.Get("User-Agent")),
		)

		return err
	}
}
