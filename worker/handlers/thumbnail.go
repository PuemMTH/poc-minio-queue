package handlers

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
	"poc-minio-queue/worker/storage"
)

func Thumbnail(ctx context.Context, bucket, key string, size int, store *storage.Client, thumbBucket string) error {
	log.Printf("[thumbnail] processing %s/%s", bucket, key)

	rc, err := store.GetObject(ctx, bucket, key)
	if err != nil {
		return fmt.Errorf("get object: %w", err)
	}
	defer rc.Close()

	img, _, err := image.Decode(rc)
	if err != nil {
		return fmt.Errorf("decode image: %w", err)
	}

	thumb := imaging.Fit(img, size, size, imaging.Lanczos)

	var buf bytes.Buffer
	if err := imaging.Encode(&buf, thumb, imaging.PNG); err != nil {
		return fmt.Errorf("encode thumbnail: %w", err)
	}

	ext := filepath.Ext(key)
	destKey := strings.TrimSuffix(key, ext) + "_thumb.png"

	if err := store.PutObject(ctx, thumbBucket, destKey, &buf, int64(buf.Len()), "image/png"); err != nil {
		return fmt.Errorf("put thumbnail: %w", err)
	}

	log.Printf("[thumbnail] saved %s/%s", thumbBucket, destKey)
	return nil
}
