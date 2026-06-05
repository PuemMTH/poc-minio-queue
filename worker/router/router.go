package router

import (
	"context"
	"log"
	"net/url"
	"path/filepath"
	"strings"

	"poc-minio-queue/worker/config"
	"poc-minio-queue/worker/handlers"
	"poc-minio-queue/worker/queue"
	"poc-minio-queue/worker/storage"
)

var imageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true,
}

type Router struct {
	cfg   *config.Config
	store *storage.Client
}

func New(cfg *config.Config, store *storage.Client) *Router {
	return &Router{cfg: cfg, store: store}
}

func (r *Router) Handle(event queue.S3Event) error {
	for _, rec := range event.Records {
		key, _ := url.QueryUnescape(rec.S3.Object.Key)
		if key == "" {
			key = rec.S3.Object.Key
		}
		bucket := rec.S3.Bucket.Name
		eventName := rec.EventName

		// skip output prefixes to prevent feedback loops
		if strings.HasPrefix(key, "thumbs/") || strings.HasPrefix(key, "pdf-pages/") {
			continue
		}

		ctx := context.Background()

		switch {
		case strings.HasPrefix(eventName, "s3:ObjectRemoved:"):
			if err := handlers.Cleanup(ctx, bucket, key); err != nil {
				return err
			}

		case strings.HasPrefix(key, r.cfg.ResultPrefix):
			if err := handlers.Notify(ctx, bucket, key, eventName, r.cfg.NotifyURL); err != nil {
				return err
			}

		case strings.ToLower(filepath.Ext(key)) == ".pdf":
			if err := handlers.PDFConvert(ctx, bucket, key, r.store, r.cfg.PDFBucket); err != nil {
				return err
			}

		case imageExts[strings.ToLower(filepath.Ext(key))]:
			if err := handlers.Thumbnail(ctx, bucket, key, r.cfg.ThumbnailSize, r.store, r.cfg.ThumbBucket); err != nil {
				return err
			}

		default:
			log.Printf("[router] no handler for %s/%s (event: %s)", bucket, key, eventName)
		}
	}
	return nil
}
