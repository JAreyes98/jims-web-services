package logger

import (
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

var Log *zap.Logger

func Init(level string) {
	var err error
	if level == "debug" {
		Log, err = zap.NewDevelopment()
	} else {
		Log, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
}

func Info(msg string) {
	if Log != nil {
		Log.Info(msg)
	}
}

func Fatal(msg string) {
	if Log != nil {
		Log.Fatal(msg)
	} else {
		os.Exit(1)
	}
}

func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		status := c.Response().StatusCode()
		latency := time.Since(start)

		if Log != nil {
			Log.Info("http request",
				zap.String("method", c.Method()),
				zap.String("path", c.Path()),
				zap.Int("status", status),
				zap.Duration("latency", latency),
				zap.String("ip", c.IP()),
			)
		}

		return err
	}
}
