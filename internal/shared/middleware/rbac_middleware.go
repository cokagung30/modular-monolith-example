package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cokagung30/modular-monolith-example/internal/shared/response"
	"github.com/cokagung30/modular-monolith-example/pkg/cache"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// roleAccess merepresentasikan akses yang dimiliki sebuah role ke module tertentu.
type roleAccess struct {
	ModuleName string `json:"module_name"`
	CanRead    bool   `json:"can_read"`
	CanWrite   bool   `json:"can_write"`
	CanDelete  bool   `json:"can_delete"`
}

const roleAccessTTL = 1 * time.Hour

// RBAC mengembalikan middleware yang memvalidasi apakah role user memiliki akses ke module dan action yang diminta.
// Wajib dipasang setelah Auth middleware.
func RBAC(db *gorm.DB, c cache.Cache) func(module, action string) fiber.Handler {
	return func(module, action string) fiber.Handler {
		return func(ctx *fiber.Ctx) error {
			claims := GetClaims(ctx)
			if claims == nil {
				return response.Error(ctx, fiber.StatusUnauthorized, "tidak terautentikasi", nil)
			}

			accesses, err := getRoleAccesses(ctx.Context(), db, c, claims.RoleSlug)
			if err != nil {
				return response.Error(ctx, fiber.StatusInternalServerError, "gagal memuat akses role", nil)
			}

			for _, a := range accesses {
				if a.ModuleName != module {
					continue
				}
				switch action {
				case "read":
					if a.CanRead {
						return ctx.Next()
					}
				case "write":
					if a.CanWrite {
						return ctx.Next()
					}
				case "delete":
					if a.CanDelete {
						return ctx.Next()
					}
				}
			}

			return response.Error(ctx, fiber.StatusForbidden, "akses ditolak", nil)
		}
	}
}

// getRoleAccesses mengambil daftar akses module untuk role tertentu dari cache atau database.
func getRoleAccesses(ctx context.Context, db *gorm.DB, c cache.Cache, roleSlug string) ([]roleAccess, error) {
	cacheKey := fmt.Sprintf("hr-system:auth:role_access:%s", roleSlug)

	// Cache hit
	if val, err := c.Get(ctx, cacheKey); err == nil {
		var accesses []roleAccess
		if err := json.Unmarshal([]byte(val), &accesses); err == nil {
			return accesses, nil
		}
	}

	// Cache miss — query database
	type result struct {
		ModuleName string
		CanRead    bool
		CanWrite   bool
		CanDelete  bool
	}

	var rows []result
	err := db.WithContext(ctx).Raw(`
		SELECT rma.module_name, rma.can_read, rma.can_write, rma.can_delete
		FROM auth.role_module_access rma
		JOIN auth.roles r ON r.id = rma.role_id
		WHERE r.slug = ? AND r.deleted_at IS NULL
	`, roleSlug).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	accesses := make([]roleAccess, len(rows))
	for i, r := range rows {
		accesses[i] = roleAccess{
			ModuleName: r.ModuleName,
			CanRead:    r.CanRead,
			CanWrite:   r.CanWrite,
			CanDelete:  r.CanDelete,
		}
	}

	// Simpan ke cache
	if data, err := json.Marshal(accesses); err == nil {
		c.Set(ctx, cacheKey, string(data), roleAccessTTL)
	}

	return accesses, nil
}
