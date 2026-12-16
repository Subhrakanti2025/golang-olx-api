package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	Env            string
	DatabaseUrl    string
	SecretKey      string
	AccessKey      string
	AccessSecretId string
	AccountId      string
	BucketName     string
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

	accessKey := os.Getenv("ACCESS_KEY_ID")

	if accessKey == "" {
		panic("AccessKey key not found")
	}

	accessSecretId := os.Getenv("ACCESS_KEY_SECRET")

	if accessSecretId == "" {
		panic("Access Secret Id key not found")
	}

	accountId := os.Getenv("ACCOUNT_ID")

	if accountId == "" {
		panic("Account Id key not found")
	}

	bucketName := os.Getenv("BUCKET_NAME")

	if bucketName == "" {
		panic("Bucket Name key not found")
	}

	cfg := Config{
		Port:           port,
		Env:            env,
		DatabaseUrl:    dbUrl,
		SecretKey:      secretKey,
		AccessKey:      accessKey,
		AccessSecretId: accessSecretId,
		AccountId:      accountId,
		BucketName:     bucketName,
	}
	return &cfg
}
