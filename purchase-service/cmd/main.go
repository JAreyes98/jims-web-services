package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"purchase-service/internal/domain"
	"purchase-service/internal/handler"
	"purchase-service/internal/repository"
	"purchase-service/internal/service"
	"purchase-service/pkg/logger"
	"purchase-service/pkg/middleware"
	"strconv"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.Init(getEnv("LOG_LEVEL", "info"))
	defer logger.Sync()

	env := getEnv("APP_ENV", "development")
	jwtSecret := getEnv("JWT_SECRET", "super-secret-key-change-in-production")
	if env == "production" && jwtSecret == "super-secret-key-change-in-production" {
		logger.Fatal("JWT_SECRET must be set in production")
	}

	db := mustConnectDB()
	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal("failed to extract underlying sql.DB: " + err.Error())
	}

	if err := db.AutoMigrate(
		&domain.Supplier{},
		&domain.PurchaseOrder{},
		&domain.PurchaseOrderItem{},
		&domain.GoodsReceipt{},
		&domain.GoodsReceiptItem{},
	); err != nil {
		logger.Fatal("failed to run gorm auto migration: " + err.Error())
	}

	warehouseURL := getEnv("WAREHOUSE_SERVICE_URL", "")
	warehouseTimeout := getDurationEnv("WAREHOUSE_CLIENT_TIMEOUT_SECONDS", 5*time.Second)

	var warehouseClient service.WarehouseReceiver
	if warehouseURL != "" {
		warehouseClient = service.NewHTTPWarehouseClient(warehouseURL, warehouseTimeout)
		logger.Info("warehouse client enabled: " + warehouseURL)
	} else {
		logger.Info("WAREHOUSE_SERVICE_URL not set; running without remote warehouse stock sync")
	}

	pgRepo := repository.NewPgRepository(db)
	purchaseService := service.NewPurchaseService(pgRepo, warehouseClient)
	purchaseHandler := handler.NewPurchaseHandler(purchaseService)

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(middleware.RequestLogger())

	app.Get("/purchase/health", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()

		if err := sqlDB.PingContext(ctx); err != nil {
			return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
				"status":  "degraded",
				"service": "purchase-service",
				"db":      "unreachable",
			})
		}

		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "purchase-service",
		})
	})

	api := app.Group("/purchase/api/v1")
	protected := api.Group("/", middleware.Protected(jwtSecret))
	purchaseHandler.RegisterRoutes(protected)

	port := getEnv("PORT", "8082")
	serverErrCh := make(chan error, 1)

	go func() {
		logger.Info("purchase-service starting on :" + port)
		if err := app.Listen(":" + port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrCh <- err
		}
		close(serverErrCh)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrCh:
		if err != nil {
			logger.Fatal("server failed: " + err.Error())
		}
	case <-quit:
		logger.Info("shutting down purchase-service...")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Info("fiber shutdown error: " + err.Error())
	}

	if err := sqlDB.Close(); err != nil {
		logger.Info("database close error: " + err.Error())
	}

	logger.Info("purchase-service stopped cleanly")
}

func mustConnectDB() *gorm.DB {
	sslMode := getEnv("DB_SSLMODE", "disable")
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		mustEnv("DB_HOST"),
		getEnv("DB_PORT", "5432"),
		mustEnv("DB_USER"),
		mustEnv("DB_PASSWORD"),
		mustEnv("DB_NAME"),
		sslMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("db connect: " + err.Error())
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal("failed to get sql.DB: " + err.Error())
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetConnMaxIdleTime(2 * time.Minute)

	return db
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		logger.Fatal("required env var not set: " + key)
	}
	return v
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(v)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}
