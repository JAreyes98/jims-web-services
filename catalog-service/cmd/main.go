package main

import (
	"fmt"
	"os"
	"time"

	"catalog-service/internal/client"
	"catalog-service/internal/domain"
	"catalog-service/internal/handler"
	"catalog-service/internal/repository"
	"catalog-service/internal/service"
	"catalog-service/pkg/logger"
	"catalog-service/pkg/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.Init(getEnv("LOG_LEVEL", "info"))

	db := mustConnectDB()
	autoMigrateDB(db)

	jwtSecret := getEnv("JWT_SECRET", "super-secret-key-change-in-production")
	storageURL := getEnv("STORAGE_SERVICE_URL", "http://storage-service:8083")
	storageAPIKey := getEnv("STORAGE_API_KEY", "")
	storageAPISecret := getEnv("STORAGE_API_SECRET", "")
	storageBucketName := getEnv("STORAGE_BUCKET_NAME", "default")

	catalogRepo := repository.NewCatalogRepository(db)
	storageClient := client.NewStorageClient(storageURL, storageAPIKey, storageAPISecret, storageBucketName)
	catalogService := service.NewCatalogService(catalogRepo, storageClient)
	catalogHandler := handler.NewCatalogHandler(catalogService)

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.RequestLogger())

	app.Use(recover.New())

	app.Get("/catalog/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "catalog-service",
		})
	})

	api := app.Group("/catalog/api/v1")

	// Middleware JWT centralizado
	protected := api.Group("", middleware.Protected(jwtSecret))

	//Images
	api.Get("/images/:id", catalogHandler.ServeProductImage)

	protected.Post("/products/bulk-import", catalogHandler.BulkImportProducts)

	// Categorías
	protected.Post("/categories", catalogHandler.CreateCategory)
	protected.Get("/categories", catalogHandler.ListCategories)

	// Productos e Imágenes
	protected.Post("/products", catalogHandler.CreateProduct)
	protected.Get("/products", catalogHandler.ListProducts)
	protected.Post("/products/:id/images", catalogHandler.UploadProductImages)

	protected.Get("/products/report/pdf", catalogHandler.ExportProductsCatalogPdf)
	protected.Get("/products/report/excel", catalogHandler.ExportProductsCatalogExcel)

	// Reportes de Categorías
	protected.Get("/categories/report/pdf", catalogHandler.ExportCategoriesPdf)
	protected.Get("/categories/report/excel", catalogHandler.ExportCategoriesExcel)

	port := getEnv("PORT", "8082")
	logger.Info("catalog-service starting on :" + port)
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
	return db
}

func autoMigrateDB(db *gorm.DB) {
	err := db.AutoMigrate(
		&domain.Category{},
		&domain.Product{},
	)
	if err != nil {
		logger.Fatal("database migration failed: " + err.Error())
	}
	logger.Info("database migration completed successfully")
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
