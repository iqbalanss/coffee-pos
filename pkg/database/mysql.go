package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// NewMySQL membuat dan mengonfigurasi koneksi ke database MySQL
func NewMySQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi mysql: %w", err)
	}

	// Konfigurasi connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(3 * time.Minute)

	// Verifikasi koneksi benar-benar terbentuk
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping ke database mysql gagal (dsn tidak valid atau server mati): %w", err)
	}

	return db, nil
}
