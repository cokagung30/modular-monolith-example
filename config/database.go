package config

import (
	"fmt"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDatabase membuat koneksi GORM ke PostgreSQL dan menjalankan migrasi schema.
func NewDatabase(cfg DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode, cfg.Timezone,
	)

	gormCfg := &gorm.Config{
		// Wajib: cegah GORM membuat FK constraint otomatis (tidak reliable di multi-schema)
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger: logger.Default.LogMode(logger.Silent),
	}

	db, err := gorm.Open(postgres.Open(dsn), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	log.Info().Msg("koneksi database berhasil")

	if err := createSchemas(db); err != nil {
		return nil, err
	}

	return db, nil
}

// createSchemas membuat schema PostgreSQL yang dibutuhkan jika belum ada.
// Urutan wajib: auth → hr → attendance → payroll
func createSchemas(db *gorm.DB) error {
	schemas := []string{"auth", "hr", "attendance", "payroll"}

	for _, schema := range schemas {
		sql := fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s", schema)
		if err := db.Exec(sql).Error; err != nil {
			return fmt.Errorf("gagal membuat schema %s: %w", schema, err)
		}
		log.Info().Str("schema", schema).Msg("schema siap")
	}

	return nil
}

// RunMigrations menjalankan AutoMigrate untuk semua entity.
// Dipanggil dari main.go setelah semua entity terdaftar.
func RunMigrations(db *gorm.DB, models ...interface{}) error {
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("migrasi gagal: %w", err)
	}
	log.Info().Msg("migrasi database selesai")
	return nil
}
