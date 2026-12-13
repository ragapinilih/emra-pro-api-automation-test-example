// Worked example: ../../api-test-design/example/test-cases.yaml as Go tests.
package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type bookmark struct {
	ID    string `json:"id"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

func TestSaveBookmark(t *testing.T) {
	t.Run("TC-BMK-001 accepts a title of 50 characters", func(t *testing.T) {
		save(t, body{"url": uniqueURL(), "title": strings.Repeat("a", 50)}, http.StatusCreated)
	})

	t.Run("TC-BMK-002 refuses a title of 51 characters", func(t *testing.T) {
		save(t, body{"url": uniqueURL(), "title": strings.Repeat("a", 51)}, http.StatusBadRequest)
	})

	t.Run("TC-BMK-003 returns the existing bookmark", func(t *testing.T) {
		url := uniqueURL()
		first := save(t, body{"url": url}, http.StatusCreated)
		second := save(t, body{"url": url}, http.StatusOK)
		if second.ID != first.ID {
			t.Errorf("id = %q, want the first bookmark's id %q", second.ID, first.ID)
		}
	})

	t.Run("TC-BMK-004 refuses a request without url", func(t *testing.T) {
		save(t, body{"title": "No address"}, http.StatusBadRequest)
	})
}

// The rest belongs in helpers_test.go.

type body map[string]any

func baseURL() string {
	if url := os.Getenv("API_BASE_URL"); url != "" {
		return url
	}
	return "http://localhost:8081"
}

// uniqueURL keeps tests independent of data from earlier runs.
func uniqueURL() string { return fmt.Sprintf("https://example.com/%d", time.Now().UnixNano()) }

// save calls POST /bookmarks, checks the status, and decodes a successful response.
func save(t *testing.T, request body, wantStatus int) bookmark {
	t.Helper()
	payload, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(baseURL()+"/bookmarks", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("is the environment running? %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", resp.StatusCode, wantStatus, raw)
	}
	var result bookmark
	if resp.StatusCode < 300 {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&result); err != nil {
			t.Fatalf("response does not match the contract: %v; body: %s", err, raw)
		}
	}
	return result
}
