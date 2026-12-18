// Package moderation talks to moderation-service, following
// services/moderation-service/docs/openapi.yaml.
package moderation

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"emra_pro/services/post-service/internal/posts"
)

type Client struct {
	baseURL     string
	callbackURL string
	http        *http.Client
}

// NewClient returns a client that asks for results to be sent to callbackURL.
func NewClient(baseURL, callbackURL string) *Client {
	return &Client{
		baseURL:     strings.TrimRight(baseURL, "/"),
		callbackURL: callbackURL,
		http:        &http.Client{Timeout: 2 * time.Second},
	}
}

func (c *Client) RequestCheck(ctx context.Context, reportID, text string) error {
	body, err := json.Marshal(map[string]string{
		"reportId": reportID, "text": text, "callbackUrl": c.callbackURL,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/checks", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", posts.ErrModerationUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("%w: status %d", posts.ErrModerationUnavailable, resp.StatusCode)
	}
	return nil
}

// ValidSignature reports whether header is the signature of body, PST-R18.
func ValidSignature(secret string, body []byte, header string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(header))
}
