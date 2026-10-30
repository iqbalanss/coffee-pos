package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string
	AppEnv  string

	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	JWTSecret      string
	JWTExpireHours int

	MidtransServerKey string
	MidtransClientKey string
	MidtransEnv       string
}

// Load reads configuration from .env file and environment variables.
func Load() (*Config, error) {
	// Memanggil godotenv.Load() untuk membaca file .env.
	// Kita abaikan error-nya (jika ada) karena di production biasanya menggunakan environment variable dari sistem, bukan file .env.
	_ = godotenv.Load()

	cfg := &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		AppEnv:  getEnv("APP_ENV", "development"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     os.Getenv("DB_NAME"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),

		RedisHost:     os.Getenv("REDIS_HOST"),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),

		JWTSecret:         os.Getenv("JWT_SECRET"),
		MidtransServerKey: os.Getenv("MIDTRANS_SERVER_KEY"),
		MidtransClientKey: os.Getenv("MIDTRANS_CLIENT_KEY"),
		MidtransEnv:       getEnv("MIDTRANS_ENV", "sandbox"),
	}

	// Parsing JWTExpireHours dengan default 24 jam
	if v := os.Getenv("JWT_EXPIRE_HOURS"); v != "" {
		hours, err := strconv.Atoi(v)
		if err != nil {
			cfg.JWTExpireHours = 24
		} else {
			cfg.JWTExpireHours = hours
		}
	} else {
		cfg.JWTExpireHours = 24
	}

	// Validasi field wajib
	required := map[string]string{
		"DB_HOST":             cfg.DBHost,
		"DB_NAME":             cfg.DBName,
		"DB_USER":             cfg.DBUser,
		"DB_PASSWORD":         cfg.DBPassword,
		"JWT_SECRET":          cfg.JWTSecret,
		"MIDTRANS_SERVER_KEY": cfg.MidtransServerKey,
	}

	for key, val := range required {
		if val == "" {
			return nil, fmt.Errorf("%s is required but empty", key)
		}
	}

	return cfg, nil
}

// Helper function untuk mengambil value env dengan fallback value
func getEnv(key, defaultValue string) string {
	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}
	return val
}

// MysqlDSN mengembalikan Data Source Name untuk koneksi MySQL
func (c *Config) MysqlDSN() string {
	// format: user:password@tcp(host:port)/dbname?parseTime=true
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}

// RedisAddr mengembalikan alamat Redis dalam format host:port
func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}
