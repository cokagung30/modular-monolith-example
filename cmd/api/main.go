package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/cokagung30/modular-monolith-example/config"
	"github.com/cokagung30/modular-monolith-example/internal/attendance"
	"github.com/cokagung30/modular-monolith-example/internal/auth"
	"github.com/cokagung30/modular-monolith-example/internal/swagger"
	auth_entity "github.com/cokagung30/modular-monolith-example/internal/auth/entity"
	auth_handler "github.com/cokagung30/modular-monolith-example/internal/auth/handler"
	auth_repo "github.com/cokagung30/modular-monolith-example/internal/auth/repository"
	auth_service "github.com/cokagung30/modular-monolith-example/internal/auth/service"
	"github.com/cokagung30/modular-monolith-example/internal/hr"
	hr_entity "github.com/cokagung30/modular-monolith-example/internal/hr/entity"
	hr_handler "github.com/cokagung30/modular-monolith-example/internal/hr/handler"
	hr_repo "github.com/cokagung30/modular-monolith-example/internal/hr/repository"
	hr_service "github.com/cokagung30/modular-monolith-example/internal/hr/service"
	"github.com/cokagung30/modular-monolith-example/internal/payroll"
	"github.com/cokagung30/modular-monolith-example/internal/shared/middleware"
	"github.com/cokagung30/modular-monolith-example/internal/shared/validator"
	"github.com/cokagung30/modular-monolith-example/pkg/cache"
	"github.com/cokagung30/modular-monolith-example/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gagal memuat konfigurasi: %v\n", err)
		os.Exit(1)
	}

	logger.Init(cfg.App.Env)

	db, err := config.NewDatabase(cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("gagal menghubungkan ke database")
	}

	redisClient, err := config.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("gagal menghubungkan ke Redis")
	}
	appCache := cache.NewRedisCache(redisClient)

	// AutoMigrate semua entity — urutan penting: parent sebelum child
	if err := config.RunMigrations(db,
		&auth_entity.Role{},
		&auth_entity.RoleModuleAccess{},
		&auth_entity.User{},
		&hr_entity.Department{},
		&hr_entity.Position{},
		&hr_entity.Employee{},
		&hr_entity.Project{},
		&hr_entity.WarningLetter{},
	); err != nil {
		log.Fatal().Err(err).Msg("gagal menjalankan migrasi database")
	}

	// Seed data awal (idempotent)
	auth.Seed(db)

	// Shared dependencies
	v := validator.New()
	authMw := middleware.New(cfg.JWT.Secret)

	// Auth module
	userRepo := auth_repo.NewUserRepository(db)
	authSvc := auth_service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.ExpiresHours)
	authH := auth_handler.NewAuthHandler(authSvc, v)

	// HR module
	deptRepo := hr_repo.NewDepartmentRepository(db)
	posRepo := hr_repo.NewPositionRepository(db)
	empRepo := hr_repo.NewEmployeeRepository(db, appCache)
	projRepo := hr_repo.NewProjectRepository(db)
	wlRepo := hr_repo.NewWarningLetterRepository(db)

	deptSvc := hr_service.NewDepartmentService(deptRepo)
	posSvc := hr_service.NewPositionService(posRepo)
	empSvc := hr_service.NewEmployeeService(empRepo)
	projSvc := hr_service.NewProjectService(projRepo)
	wlSvc := hr_service.NewWarningLetterService(wlRepo)

	hrHandlers := &hr.Handlers{
		Department:    hr_handler.NewDepartmentHandler(deptSvc, v),
		Position:      hr_handler.NewPositionHandler(posSvc, v),
		Employee:      hr_handler.NewEmployeeHandler(empSvc, v),
		Project:       hr_handler.NewProjectHandler(projSvc, v),
		WarningLetter: hr_handler.NewWarningLetterHandler(wlSvc, v),
	}

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ErrorHandler: defaultErrorHandler,
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Authorization",
	}))

	api := app.Group("/api/v1")

	// Swagger UI
	swagger.RegisterRoutes(app)

	// Register routes semua module
	auth.RegisterRoutes(api, authH)
	hr.RegisterRoutes(api, hrHandlers, authMw, db, appCache)
	attendance.RegisterRoutes(api, authMw, db, appCache)
	payroll.RegisterRoutes(api, authMw, db, appCache)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "app": cfg.App.Name})
	})

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		log.Info().Str("addr", addr).Str("env", cfg.App.Env).Msg("server dimulai")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("server berhenti dengan error")
		}
	}()

	<-quit
	log.Info().Msg("menerima sinyal shutdown, menghentikan server...")
	if err := app.Shutdown(); err != nil {
		log.Error().Err(err).Msg("error saat shutdown server")
	}
	log.Info().Msg("server berhasil dihentikan")
}

func defaultErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"message": err.Error(),
	})
}
