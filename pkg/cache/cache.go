package cache

import (
	"context"
	"time"
)

// Cache mendefinisikan kontrak operasi cache yang digunakan di seluruh aplikasi.
type Cache interface {
	// Get mengambil nilai dari cache berdasarkan key. Mengembalikan error jika key tidak ditemukan.
	Get(ctx context.Context, key string) (string, error)

	// Set menyimpan nilai ke cache dengan TTL tertentu.
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Del menghapus satu atau lebih key dari cache.
	Del(ctx context.Context, keys ...string) error

	// Keys mengembalikan daftar key yang cocok dengan pattern (mendukung wildcard *).
	Keys(ctx context.Context, pattern string) ([]string, error)
}
