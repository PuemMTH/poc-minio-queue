package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type NotifyPayload struct {
	Bucket string `json:"bucket"`
	Key    string `json:"key"`
	Event  string `json:"event"`
}

func Notify(ctx context.Context, bucket, key, event, notifyURL string) error {
	log.Printf("[notify] sending result event for %s/%s", bucket, key)

	payload := NotifyPayload{Bucket: bucket, Key: key, Event: event}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, notifyURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("http post: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("backend returned %d", resp.StatusCode)
	}

	log.Printf("[notify] backend responded %d", resp.StatusCode)
	return nil
}
