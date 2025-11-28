package main

import (
    "log"
    "warehouse/internal/config"
    "warehouse/internal/server"
)

func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("config load: %v", err)
    }

    s := server.NewServer(cfg)
    if err := s.Run(); err != nil {
        log.Fatalf("server run: %v", err)
    }
}
