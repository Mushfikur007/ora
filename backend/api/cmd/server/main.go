package main

import (
    "fmt"
    "log"
    "net/http"

    "ora-erp/backend/api/internal/config"
    apihttp "ora-erp/backend/api/internal/http"
)

func main() {
    cfg := config.Load()

    addr := fmt.Sprintf(":%s", cfg.Port)
    log.Printf("starting API gateway on %s", addr)

    if err := http.ListenAndServe(addr, apihttp.NewRouter()); err != nil {
        log.Fatalf("server failed: %v", err)
    }
}
