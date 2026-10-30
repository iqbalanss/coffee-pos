package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// NewRedis membuat dan mengonfigurasi koneksi ke server Redis
func NewRedis(addr, password string) (*goredis.Client, error) {
	client := goredis.NewClient(&goredis.Options{
		Addr:     addr,
		Password: password,
		DB:       0, // Default DB
	})

	// Verifikasi koneksi dengan Ping
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("ping ke server redis gagal (alamat tidak valid atau server mati): %w", err)
	}

	return client, nil
}
