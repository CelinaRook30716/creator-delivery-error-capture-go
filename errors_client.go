package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

const infraiBaseURL = "https://api.infrai.cc"

type ErrorsClient struct {
	HTTPClient *http.Client
	APIKey     string
	BaseURL    string
	Sleep      func(time.Duration)
}

type captureRequest struct {
	Exception map[string]string `json:"exception"`
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

func NewErrorsClient() (*ErrorsClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &ErrorsClient{
		HTTPClient: http.DefaultClient,
		APIKey:     key,
		BaseURL:    infraiBaseURL,
		Sleep:      time.Sleep,
	}, nil
}

// infrai.errors.capture is the one API call this example needs.
func (c *ErrorsClient) Capture(req captureRequest, requestID string) (json.RawMessage, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	delay := 250 * time.Millisecond
	for attempt := 0; attempt < 4; attempt++ {
		httpReq, err := http.NewRequest(http.MethodPost, c.BaseURL+"/v1/errors/capture", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Idempotency-Key", requestID)
		resp, err := c.HTTPClient.Do(httpReq)
		if err != nil {
			return nil, err
		}
		responseBody, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		var result envelope
		if err := json.Unmarshal(responseBody, &result); err != nil {
			return nil, fmt.Errorf("decode response: %w", err)
		}
		if resp.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			wait := delay
			if value := resp.Header.Get("Retry-After"); value != "" {
				if seconds, parseErr := strconv.Atoi(value); parseErr == nil {
					wait = time.Duration(seconds) * time.Second
				}
			}
			c.Sleep(wait)
			delay *= 2
			continue
		}
		if !result.OK {
			return nil, fmt.Errorf("infrai error: %s", string(result.Error))
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("unexpected HTTP status: %s", resp.Status)
		}
		return result.Data, nil
	}
	return nil, fmt.Errorf("capture retry budget exhausted")
}
