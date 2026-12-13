// Package users calls user-service, following services/user-service/docs/openapi.yaml.
package users

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"emra_pro/services/post-service/internal/posts"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 2 * time.Second},
	}
}

func (c *Client) IsActive(ctx context.Context, userID string) (bool, error) {
	var user struct {
		Status string `json:"status"`
	}
	err := c.get(ctx, "/users/"+url.PathEscape(userID), &user)
	return user.Status == "active", err
}

func (c *Client) Following(ctx context.Context, userID string) ([]string, error) {
	var body struct {
		UserIDs []string `json:"userIds"`
	}
	err := c.get(ctx, "/users/"+url.PathEscape(userID)+"/following", &body)
	return body.UserIDs, err
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", posts.ErrUsersUnavailable, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("%w: invalid response: %v", posts.ErrUsersUnavailable, err)
		}
		return nil
	case http.StatusNotFound:
		return posts.ErrUnknownUser
	default:
		return fmt.Errorf("%w: status %d", posts.ErrUsersUnavailable, resp.StatusCode)
	}
}
