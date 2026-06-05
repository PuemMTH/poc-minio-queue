package main

import (
	"log"

	"poc-minio-queue/worker/config"
	"poc-minio-queue/worker/queue"
	"poc-minio-queue/worker/router"
	"poc-minio-queue/worker/storage"
)

func main() {
	cfg := config.Load()

	store, err := storage.New(cfg.MinioEndpoint, cfg.MinioAccessKey, cfg.MinioSecretKey, cfg.MinioUseSSL)
	if err != nil {
		log.Fatalf("MinIO client: %v", err)
	}

	r := router.New(cfg, store)

	log.Printf("Connecting to RabbitMQ: %s", cfg.RabbitMQURL)
	queue.Consume(cfg.RabbitMQURL, r.Handle)
}
