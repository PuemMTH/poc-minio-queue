package config

import (
	"os"
	"strconv"
)

type Config struct {
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioUseSSL    bool

	RabbitMQURL string

	SourceBucket  string
	ThumbBucket   string
	PDFBucket     string
	NotifyURL     string
	ResultPrefix  string
	ThumbnailSize int
}

func Load() *Config {
	thumbSize := 200
	if v := os.Getenv("THUMBNAIL_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			thumbSize = n
		}
	}
	useSSL := false
	if os.Getenv("MINIO_USE_SSL") == "true" {
		useSSL = true
	}
	return &Config{
		MinioEndpoint:  getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey: getEnv("MINIO_ROOT_USER", "minioadmin"),
		MinioSecretKey: getEnv("MINIO_ROOT_PASSWORD", "minioadmin"),
		MinioUseSSL:    useSSL,
		RabbitMQURL:    getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672"),
		SourceBucket:   getEnv("SOURCE_BUCKET", "uploads"),
		ThumbBucket:    getEnv("THUMB_BUCKET", "thumbs"),
		PDFBucket:      getEnv("PDF_BUCKET", "pdf-pages"),
		NotifyURL:      getEnv("NOTIFY_URL", "http://localhost:8080/notify"),
		ResultPrefix:   getEnv("RESULT_PREFIX", "result-"),
		ThumbnailSize:  thumbSize,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
