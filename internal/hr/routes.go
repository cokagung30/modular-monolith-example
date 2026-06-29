package hr

import (
	pkg_cache "github.com/cokagung30/modular-monolith-example/pkg/cache"
	"github.com/cokagung30/modular-monolith-example/internal/hr/handler"
	"github.com/cokagung30/modular-monolith-example/internal/shared/middleware"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// Handlers mengelompokkan semua handler module HR.
type Handlers struct {
	Department    *handler.DepartmentHandler
	Position      *handler.PositionHandler
	Employee      *handler.EmployeeHandler
	Project       *handler.ProjectHandler
	WarningLetter *handler.WarningLetterHandler
}

// RegisterRoutes mendaftarkan semua route HR dengan Auth dan RBAC per-route.
func RegisterRoutes(router fiber.Router, h *Handlers, authMw *middleware.Middleware, db *gorm.DB, c pkg_cache.Cache) {
	auth := authMw.Auth()
	rbac := middleware.RBAC(db, c)

	dept := router.Group("/hr/departments")
	dept.Get("/", auth, rbac("hr", "read"), h.Department.GetAll)
	dept.Get("/:id", auth, rbac("hr", "read"), h.Department.GetByID)
	dept.Post("/", auth, rbac("hr", "write"), h.Department.Create)
	dept.Put("/:id", auth, rbac("hr", "write"), h.Department.Update)
	dept.Delete("/:id", auth, rbac("hr", "delete"), h.Department.Delete)

	pos := router.Group("/hr/positions")
	pos.Get("/", auth, rbac("hr", "read"), h.Position.GetAll)
	pos.Get("/:id", auth, rbac("hr", "read"), h.Position.GetByID)
	pos.Post("/", auth, rbac("hr", "write"), h.Position.Create)
	pos.Put("/:id", auth, rbac("hr", "write"), h.Position.Update)
	pos.Delete("/:id", auth, rbac("hr", "delete"), h.Position.Delete)

	emp := router.Group("/hr/employees")
	emp.Get("/", auth, rbac("hr", "read"), h.Employee.GetAll)
	emp.Get("/:id", auth, rbac("hr", "read"), h.Employee.GetByID)
	emp.Post("/", auth, rbac("hr", "write"), h.Employee.Create)
	emp.Put("/:id", auth, rbac("hr", "write"), h.Employee.Update)
	emp.Delete("/:id", auth, rbac("hr", "delete"), h.Employee.Delete)

	proj := router.Group("/hr/projects")
	proj.Get("/", auth, rbac("hr", "read"), h.Project.GetAll)
	proj.Get("/:id", auth, rbac("hr", "read"), h.Project.GetByID)
	proj.Post("/", auth, rbac("hr", "write"), h.Project.Create)
	proj.Put("/:id", auth, rbac("hr", "write"), h.Project.Update)
	proj.Delete("/:id", auth, rbac("hr", "delete"), h.Project.Delete)

	wl := router.Group("/hr/warning-letters")
	wl.Get("/", auth, rbac("hr", "read"), h.WarningLetter.GetAll)
	wl.Get("/:id", auth, rbac("hr", "read"), h.WarningLetter.GetByID)
	wl.Post("/", auth, rbac("hr", "write"), h.WarningLetter.Create)
	wl.Put("/:id", auth, rbac("hr", "write"), h.WarningLetter.Update)
	wl.Delete("/:id", auth, rbac("hr", "delete"), h.WarningLetter.Delete)
}
