package main

import (
	"fmt"
	"log"
	"net/http"

	"ora-erp/backend/api/internal/cache"
	"ora-erp/backend/api/internal/config"
	"ora-erp/backend/api/internal/db"
	apihttp "ora-erp/backend/api/internal/http"
)

func main() {
	cfg := config.Load()

	db.Connect(cfg.DatabaseURL)
	cache.Connect(cfg.RedisURL)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("ORA API Gateway listening on %s", addr)

	if err := http.ListenAndServe(addr, apihttp.NewRouter()); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
