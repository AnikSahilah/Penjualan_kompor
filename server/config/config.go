package config

import "os"

type Config struct {
	DBDSN     string
	JWTSecret string
	Port      string
}

func Load() *Config {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/penjualan_kompor?charset=utf8mb4&parseTime=true&multiStatements=true"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "penjualan-kompor-secret-key-2024"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	return &Config{
		DBDSN:     dsn,
		JWTSecret: secret,
		Port:      port,
	}
}
