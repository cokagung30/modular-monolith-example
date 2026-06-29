package attendance

import (
	pkg_cache "github.com/cokagung30/modular-monolith-example/pkg/cache"
	"github.com/cokagung30/modular-monolith-example/internal/shared/middleware"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// RegisterRoutes mendaftarkan route module Attendance.
// Module ini belum diimplementasikan — skeleton untuk ekspansi berikutnya.
func RegisterRoutes(router fiber.Router, authMw *middleware.Middleware, db *gorm.DB, c pkg_cache.Cache) {
	auth := authMw.Auth()
	rbac := middleware.RBAC(db, c)

	att := router.Group("/attendance")
	att.Get("/", auth, rbac("attendance", "read"), func(ctx *fiber.Ctx) error {
		return ctx.Status(fiber.StatusNotImplemented).JSON(fiber.Map{
			"success": false,
			"message": "module attendance belum diimplementasikan",
		})
	})
}
