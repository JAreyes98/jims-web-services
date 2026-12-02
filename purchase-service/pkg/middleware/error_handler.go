package middleware

import (
	"time"

	"purchase-service/pkg/logger"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		reqID := c.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		c.Set("X-Request-ID", reqID)

		start := time.Now()
		err := c.Next()

		status := c.Response().StatusCode()
		if err != nil {
			if fe, ok := err.(*fiber.Error); ok {
				status = fe.Code
			} else {
				status = fiber.StatusInternalServerError
			}
		}

		latency := time.Since(start)
		tenantID := c.Get("X-Tenant-ID")

		fields := []zap.Field{
			zap.String("request_id", reqID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Duration("latency", latency),
			zap.String("ip", c.IP()),
		}
		if tenantID != "" {
			fields = append(fields, zap.String("tenant_id", tenantID))
		}

		switch {
		case status >= fiber.StatusInternalServerError:
			logger.Error("http request failed", fields...)
		case status >= fiber.StatusBadRequest:
			logger.Warn("http request client error", fields...)
		default:
			logger.Info("http request completed", fields...)
		}

		return err
	}
}

func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "internal server error"

	if err != nil {
		message = err.Error()
		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
		}
	}

	reqID, _ := c.Locals("request_id").(string)
	if reqID == "" {
		reqID = c.GetRespHeader("X-Request-ID")
	}

	fields := []zap.Field{
		zap.String("request_id", reqID),
		zap.String("method", c.Method()),
		zap.String("path", c.Path()),
		zap.Int("status", code),
		zap.Error(err),
	}

	if code >= fiber.StatusInternalServerError {
		logger.Error("unhandled error in request", fields...)
	} else {
		logger.Warn("request error response", fields...)
	}

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}
