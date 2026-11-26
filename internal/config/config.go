package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Env         string
	DatabaseUrl string
	SecretKey   string
}

func MustLoad() *Config {
	godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		panic("Port is not configured")
	}
	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is not configured")
	}

	dbUrl := os.Getenv("DATABASE_URL")

	if dbUrl == "" {
		panic("DATABASE URL not configured")
	}

	secretKey := os.Getenv("SECRET_KEY")

	if secretKey == "" {
		panic("Secret key not found")
	}

	cfg := Config{
		Port:        port,
		Env:         env,
		DatabaseUrl: dbUrl,
		SecretKey:   secretKey,
	}
	return &cfg
}
