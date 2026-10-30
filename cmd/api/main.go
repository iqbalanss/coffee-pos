package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/iqbalans/coffee-pos/config"
	"github.com/iqbalans/coffee-pos/internal/handler"
	"github.com/iqbalans/coffee-pos/pkg/database"
	"github.com/iqbalans/coffee-pos/pkg/redis"
	"github.com/iqbalans/coffee-pos/pkg/validator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	db, err := database.NewMySQL(cfg.MysqlDSN())
	if err != nil {
		log.Fatalf("Error connecting to MySQL: %v", err)
	}
	defer db.Close()
	log.Println("MySQL connected.")

	rdb, err := redis.NewRedis(cfg.RedisAddr(), cfg.RedisPassword)
	if err != nil {
		log.Fatalf("Error connecting to Redis: %v", err)
	}
	defer rdb.Close()

	v := validator.New()
	r := handler.NewRouter(db, cfg, v)

	log.Printf("Starting server on port :%s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("Failed to start server: %v", err)
	}

}
