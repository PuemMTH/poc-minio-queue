package handlers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"poc-minio-queue/worker/storage"
)

func PDFConvert(ctx context.Context, bucket, key string, store *storage.Client, pdfBucket string) error {
	log.Printf("[pdf] processing %s/%s", bucket, key)

	rc, err := store.GetObject(ctx, bucket, key)
	if err != nil {
		return fmt.Errorf("get object: %w", err)
	}
	defer rc.Close()

	tmp, err := os.CreateTemp("", "pdf-*.pdf")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	if _, err := io.Copy(tmp, rc); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	tmp.Close()

	outDir, err := os.MkdirTemp("", "pdf-pages-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(outDir)

	outPrefix := filepath.Join(outDir, "page")
	cmd := exec.CommandContext(ctx, "pdftoppm", "-png", "-r", "150", tmp.Name(), outPrefix)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pdftoppm: %w — %s", err, out)
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		return fmt.Errorf("read output dir: %w", err)
	}

	baseName := strings.TrimSuffix(key, filepath.Ext(key))

	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".png") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(outDir, entry.Name()))
		if err != nil {
			return fmt.Errorf("read page %s: %w", entry.Name(), err)
		}
		destKey := baseName + "/" + entry.Name()
		if err := store.PutObject(ctx, pdfBucket, destKey, bytes.NewReader(data), int64(len(data)), "image/png"); err != nil {
			return fmt.Errorf("upload page %s: %w", entry.Name(), err)
		}
		log.Printf("[pdf] uploaded %s/%s", pdfBucket, destKey)
	}

	log.Printf("[pdf] done %s", key)
	return nil
}
