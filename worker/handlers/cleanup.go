package handlers

import (
	"context"
	"log"
)

func Cleanup(_ context.Context, bucket, key string) error {
	log.Printf("[cleanup] object deleted: %s/%s — metadata cleanup would run here", bucket, key)
	return nil
}
