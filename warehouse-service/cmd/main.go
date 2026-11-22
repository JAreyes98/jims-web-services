package main

import (
	"fmt"
	"os"
	"time"

	"warehouse-service/internal/domain"
	"warehouse-service/internal/handler"
	"warehouse-service/internal/repository"
	"warehouse-service/internal/service"
	"warehouse-service/pkg/logger"
	"warehouse-service/pkg/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.Init(getEnv("LOG_LEVEL", "info"))

	db := mustConnectDB()

	// Migración automática con GORM
	if err := db.AutoMigrate(
		&domain.Warehouse{},
		&domain.Zone{},
		&domain.Bin{},
		&domain.StockLevel{},
		&domain.StockAdjustment{},
		&domain.TransferLog{},
		&domain.InventoryLedger{},
	); err != nil {
		logger.Fatal("failed to run gorm auto migration: " + err.Error())
	}

	jwtSecret := getEnv("JWT_SECRET", "super-secret-key-change-in-production")

	// Repositorio y Servicio usando *gorm.DB
	pgRepo := repository.NewPgRepository(db)
	warehouseService := service.NewWarehouseService(pgRepo)
	inventoryHandler := handler.NewInventoryHandler(warehouseService)

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(recover.New())

	// Health Check
	app.Get("/warehouse/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "warehouse-service",
		})
	})

	api := app.Group("/warehouse/api/v1")
	protected := api.Group("/", middleware.Protected(jwtSecret))

	// 1. Almacenes (/api/v1/warehouses)
	warehouses := protected.Group("/warehouses")
	warehouses.Post("/", inventoryHandler.CreateWarehouse)
	warehouses.Get("/", inventoryHandler.ListWarehouses)
	warehouses.Get("/:id", inventoryHandler.GetWarehouseByID)
	warehouses.Get("/:id/zones", inventoryHandler.ListZones)
	warehouses.Put("/:id", inventoryHandler.UpdateWarehouse)
	warehouses.Get("/:warehouse_id/report", inventoryHandler.GenerateStockReportHTML)

	// 2. Zonas (/api/v1/zones)
	zones := protected.Group("/zones")
	zones.Post("/", inventoryHandler.CreateZone)
	zones.Get("/:id", inventoryHandler.GetZoneByID)

	// 3. Ubicaciones / Bins (/api/v1/bins o mantenido en /warehouses-bins)
	bins := protected.Group("/bins")
	bins.Post("/", inventoryHandler.CreateBin)
	bins.Get("/", inventoryHandler.ListBins)
	bins.Get("/:id", inventoryHandler.GetBinByID)
	bins.Put("/:id", inventoryHandler.UpdateBin)

	// Endpoints de Inventario y Ajustes
	stock := protected.Group("/stock")
	stock.Get("/", inventoryHandler.ListStock)
	stock.Get("/:id", inventoryHandler.GetStock)
	stock.Post("/adjustments", inventoryHandler.AdjustStock)
	stock.Post("/adjustments/revert", inventoryHandler.RevertAdjustment)
	stock.Get("/reports/pdf", inventoryHandler.ExportStockReportPdf)
	stock.Get("/reports/excel", inventoryHandler.ExportStockInventoryExcel)

	// Endpoints de Transferencias
	transfers := protected.Group("/transfers")
	transfers.Post("/", inventoryHandler.InitiateTransfer)
	transfers.Get("/", inventoryHandler.ListTransfers)
	transfers.Get("/:id", inventoryHandler.GetTransferByID)
	transfers.Post("/:id/confirm", inventoryHandler.ConfirmTransfer)
	transfers.Post("/revert", inventoryHandler.RevertTransfer)

	port := getEnv("PORT", "8082")
	logger.Info("warehouse-service starting on :" + port)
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
