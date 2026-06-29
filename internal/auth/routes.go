package auth

import (
	"context"

	"github.com/cokagung30/modular-monolith-example/internal/auth/entity"
	"github.com/cokagung30/modular-monolith-example/internal/auth/handler"
	"github.com/cokagung30/modular-monolith-example/internal/auth/repository"
	"github.com/cokagung30/modular-monolith-example/internal/shared/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

// RegisterRoutes mendaftarkan semua route untuk module Auth.
func RegisterRoutes(router fiber.Router, h *handler.AuthHandler) {
	auth := router.Group("/auth")
	auth.Post("/login", h.Login)
}

// Seed membuat data awal roles dan super admin user jika belum ada.
// Dipanggil sekali saat startup setelah AutoMigrate selesai.
func Seed(db *gorm.DB) {
	ctx := context.Background()
	roleRepo := repository.NewRoleRepository(db)
	userRepo := repository.NewUserRepository(db)

	seedRoles(ctx, roleRepo)
	seedSuperAdmin(ctx, userRepo, roleRepo)
}

func seedRoles(ctx context.Context, roleRepo repository.RoleRepository) {
	roles := []struct {
		name        string
		slug        string
		description string
		accesses    []struct {
			module    string
			canRead   bool
			canWrite  bool
			canDelete bool
		}
	}{
		{
			name:        "Super Admin",
			slug:        "super_admin",
			description: "Akses penuh ke semua module",
			accesses: []struct {
				module    string
				canRead   bool
				canWrite  bool
				canDelete bool
			}{
				{"hr", true, true, true},
				{"attendance", true, true, true},
				{"payroll", true, true, true},
			},
		},
		{
			name:        "HR Manager",
			slug:        "hr_manager",
			description: "Akses penuh ke module HR",
			accesses: []struct {
				module    string
				canRead   bool
				canWrite  bool
				canDelete bool
			}{
				{"hr", true, true, true},
				{"attendance", true, false, false},
			},
		},
		{
			name:        "HR Staff",
			slug:        "hr_staff",
			description: "Akses read dan write ke module HR, tanpa delete",
			accesses: []struct {
				module    string
				canRead   bool
				canWrite  bool
				canDelete bool
			}{
				{"hr", true, true, false},
			},
		},
	}

	for _, r := range roles {
		exists, err := roleRepo.ExistsBySlug(ctx, r.slug)
		if err != nil {
			log.Error().Err(err).Str("slug", r.slug).Msg("gagal cek role")
			continue
		}
		if exists {
			continue
		}

		role := &entity.Role{Name: r.name, Slug: r.slug, Description: r.description}
		if err := roleRepo.Create(ctx, role); err != nil {
			log.Error().Err(err).Str("slug", r.slug).Msg("gagal membuat role")
			continue
		}

		for _, a := range r.accesses {
			access := &entity.RoleModuleAccess{
				RoleID:     role.ID,
				ModuleName: a.module,
				CanRead:    a.canRead,
				CanWrite:   a.canWrite,
				CanDelete:  a.canDelete,
			}
			if err := roleRepo.CreateModuleAccess(ctx, access); err != nil {
				log.Error().Err(err).Str("role", r.slug).Str("module", a.module).Msg("gagal membuat role module access")
			}
		}

		log.Info().Str("slug", r.slug).Msg("role berhasil dibuat")
	}
}

func seedSuperAdmin(ctx context.Context, userRepo repository.UserRepository, roleRepo repository.RoleRepository) {
	exists, err := userRepo.ExistsByUsername(ctx, "superadmin")
	if err != nil {
		log.Error().Err(err).Msg("gagal cek super admin")
		return
	}
	if exists {
		return
	}

	role, err := roleRepo.FindBySlug(ctx, "super_admin")
	if err != nil {
		log.Error().Err(err).Msg("role super_admin tidak ditemukan, skip seed user")
		return
	}

	hashedPassword, err := utils.HashPassword("Admin@1234")
	if err != nil {
		log.Error().Err(err).Msg("gagal hash password super admin")
		return
	}

	user := &entity.User{
		Username: "superadmin",
		Password: hashedPassword,
		FullName: "Super Administrator",
		RoleID:   role.ID,
		IsActive: true,
	}

	if err := userRepo.Create(ctx, user); err != nil {
		log.Error().Err(err).Msg("gagal membuat super admin")
		return
	}

	log.Info().Msg("super admin berhasil dibuat (username: superadmin, password: Admin@1234)")
}
