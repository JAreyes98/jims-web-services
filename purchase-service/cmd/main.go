package main

import (
	"fmt"
	"os"
	"time"

	"purchase-service/internal/domain"
	"purchase-service/internal/handler"
	"purchase-service/internal/repository"
	"purchase-service/internal/service"
	"purchase-service/pkg/logger"
	"purchase-service/pkg/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.Init(getEnv("LOG_LEVEL", "info"))

	db := mustConnectDB()

	// Migración automática exclusiva para la base de datos de Compras
	if err := db.AutoMigrate(
		&domain.Supplier{},
		&domain.PurchaseOrder{},
		&domain.PurchaseOrderItem{},
		&domain.GoodsReceipt{},
		&domain.GoodsReceiptItem{},
	); err != nil {
		logger.Fatal("failed to run gorm auto migration: " + err.Error())
	}

	jwtSecret := getEnv("JWT_SECRET", "super-secret-key-change-in-production")

	// Repositorio y Servicio de Compras
	pgRepo := repository.NewPgRepository(db)
	purchaseService := service.NewPurchaseService(pgRepo)
	purchaseHandler := handler.NewPurchaseHandler(purchaseService)

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(recover.New())

	// Health Check
	app.Get("/purchase/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "purchase-service",
		})
	})

	api := app.Group("/purchase/api/v1")
	protected := api.Group("/", middleware.Protected(jwtSecret))

	// 1. Proveedores (/api/v1/suppliers)
	suppliers := protected.Group("/suppliers")
	suppliers.Post("/", purchaseHandler.CreateSupplier)
	suppliers.Get("/", purchaseHandler.ListSuppliers)
	suppliers.Get("/:id", purchaseHandler.GetSupplierByID)
	suppliers.Put("/:id", purchaseHandler.UpdateSupplier)
	suppliers.Delete("/:id", purchaseHandler.DeleteSupplier)

	// 2. Órdenes de Compra (/api/v1/purchase-orders)
	orders := protected.Group("/purchase-orders")
	orders.Post("/", purchaseHandler.CreatePO)
	orders.Get("/", purchaseHandler.ListPOs)
	orders.Get("/:id", purchaseHandler.GetPOByID)
	orders.Put("/:id", purchaseHandler.UpdatePO)
	orders.Delete("/:id", purchaseHandler.DeletePO)
	orders.Post("/:id/approve", purchaseHandler.ApprovePO)
	orders.Post("/:id/cancel", purchaseHandler.CancelPO)

	// 3. Recepciones de Mercadería (/api/v1/goods-receipts)
	receipts := protected.Group("/goods-receipts")
	receipts.Post("/", purchaseHandler.CreateGoodsReceipt)
	receipts.Get("/", purchaseHandler.ListGoodsReceipts)
	receipts.Get("/:id", purchaseHandler.GetGoodsReceiptByID)

	port := getEnv("PORT", "8082")
	logger.Info("purchase-service starting on :" + port)
	if err := app.Listen(":" + port); err != nil {
		logger.Fatal("server failed: " + err.Error())
	}
}

func mustConnectDB() *gorm.DB {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		mustEnv("DB_HOST"), getEnv("DB_PORT", "5432"),
		mustEnv("DB_USER"), mustEnv("DB_PASSWORD"), mustEnv("DB_NAME"),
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
