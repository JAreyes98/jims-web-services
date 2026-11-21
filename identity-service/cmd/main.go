package main

import (
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"inventory/identity-service/internal/domain"
	"inventory/identity-service/internal/handler"
	"inventory/identity-service/internal/repository"
	"inventory/identity-service/internal/service"
	"inventory/identity-service/pkg/logger"
	"inventory/identity-service/pkg/middleware"
)

func main() {
	logger.Init(getEnv("LOG_LEVEL", "info"))

	db := mustConnectDB()
	autoMigrateDB(db)

	jwtSecret := getEnv("JWT_SECRET", "super-secret-key-change-in-production")

	userRepo := repository.NewUserRepository(db)
	permRepo := repository.NewPermissionRepository(db)

	authService := service.NewAuthService(userRepo, jwtSecret)
	permService := service.NewPermissionService(permRepo)

	authHandler := handler.NewAuthHandler(authService)
	permHandler := handler.NewPermissionHandler(permService)

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(recover.New())

	app.Use(fiberlogger.New(fiberlogger.Config{
		Format: "[${time}] ${status} - ${latency} ${method} ${path} | Error: ${error}\n",
	}))
	app.Get("/identity/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "identity-service",
		})
	})

	api := app.Group("/identity/api/v1")

	// Autenticación Pública / Protegida por Key
	auth := api.Group("/auth")
	auth.Post("/register-tenant", middleware.ValidateRegistrationKey(), authHandler.RegisterTenant)
	auth.Post("/login", authHandler.Login)

	rolesProtected := api.Group("/roles", middleware.Protected(jwtSecret))
	rolesProtected.Post("/", permHandler.CreateRole)
	rolesProtected.Get("/", permHandler.ListRoles)
	rolesProtected.Get("/:id", permHandler.GetRoleByID)
	rolesProtected.Put("/:id", permHandler.UpdateRole)
	rolesProtected.Post("/assign-permissions", permHandler.AssignPermissionsToRole)

	// Rutas Protegidas por JWT (Usuarios del Tenant)
	userProtected := api.Group("/users", middleware.Protected(jwtSecret))
	userProtected.Post("/", authHandler.CreateUser)
	userProtected.Put("/:id", authHandler.UpdateUser)
	userProtected.Get("/:id", authHandler.GetUserInfo)
	userProtected.Get("/", authHandler.ListUsers)
	userProtected.Patch("/:id/status", authHandler.UpdateUserStatus)

	userProtected.Get("/export/pdf", authHandler.ExportUsersPdf)
	userProtected.Get("/export/excel", authHandler.ExportUsersExcel)

	// Rutas Administrativas Protegidas por JWT (SuperAdmin)
	admin := api.Group("/admin", middleware.Protected(jwtSecret))
	admin.Get("/tenants", permHandler.ListTenants)
	admin.Patch("/tenants/:id/status", permHandler.UpdateTenantStatus)
	admin.Post("/applications", permHandler.CreateApplication)
	admin.Get("/applications", permHandler.ListApplications)
	admin.Post("/permissions", permHandler.CreatePermission)
	admin.Post("/tenants/assign-apps", permHandler.AssignAppsToTenant)

	port := getEnv("PORT", "8081")
	logger.Info("identity-service starting on :" + port)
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
		&domain.Tenant{},
		&domain.Role{},
		&domain.User{},
		&domain.Application{},
		&domain.Permission{},
	)
	if err != nil {
		logger.Fatal("database migration failed: " + err.Error())
	}

	roles := []domain.Role{
		{ID: 1, Name: domain.RoleAdmin, Description: "Full access to all system features"},
		{ID: 2, Name: domain.RoleManager, Description: "Manage inventory, catalog and view reports"},
		{ID: 3, Name: domain.RoleOperator, Description: "Perform stock check-in, check-out and transfers"},
		{ID: 4, Name: domain.RoleViewer, Description: "Read-only access to inventory and analytics"},
	}

	for _, role := range roles {
		db.FirstOrCreate(&role, domain.Role{Name: role.Name})
	}

	logger.Info("database migration and seed completed successfully")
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
