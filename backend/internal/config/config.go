package config

import (
    "errors"
    "os"
)

type Config struct {
    Port        string
    DBUrl       string
    JwtSecret   string
    TokenExpiry int // minutes
}

func Load() (*Config, error) {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }
    db := os.Getenv("DATABASE_URL")
    if db == "" {
        return nil, errors.New("DATABASE_URL required")
    }
    jwt := os.Getenv("JWT_SECRET")
    if jwt == "" {
        return nil, errors.New("JWT_SECRET required")
    }
    return &Config{
        Port:        port,
        DBUrl:       db,
        JwtSecret:   jwt,
        TokenExpiry: 60,
    }, nil
}
