package worker

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

func callHTTP(ctx context.Context, url, method string, headers map[string]string, timeoutSeconds int) error {
	if url == "" {
		return fmt.Errorf("handler url is empty")
	}
	timeout := time.Duration(timeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("handler returned status %d", resp.StatusCode)
	}
	return nil
}
