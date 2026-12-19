package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"
)

// Users that the mocked user-service knows. See fixtures in test-basis.yaml.
const (
	alice     = "usr-alice"
	bob       = "usr-bob"
	tina      = "usr-tina" // follows theo
	theo      = "usr-theo"
	suspended = "usr-suspended"
	missing   = "usr-missing"
	broken    = "usr-broken"
	noUser    = "" // sends no X-User-Id header
)

const (
	unknownPostID   = "00000000-0000-0000-0000-000000000000"
	malformedPostID = "not-a-uuid"
)

var client = &http.Client{Timeout: 10 * time.Second}

type body map[string]any

type post struct {
	ID        string `json:"id"`
	AuthorID  string `json:"authorId"`
	Text      string `json:"text"`
	LikeCount int    `json:"likeCount"`
	CreatedAt string `json:"createdAt"`
}

type timeline struct {
	Items      []post `json:"items"`
	NextCursor string `json:"nextCursor"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func baseURL() string {
	if address := os.Getenv("API_BASE_URL"); address != "" {
		return address
	}
	return "http://localhost:8081"
}

// call sends one JSON request as user, checks the status, and decodes the
// response into out. With out nil, the response must have no body.
func call(t *testing.T, method, path, user string, request any, wantStatus int, out any) {
	t.Helper()
	headers := map[string]string{}
	if user != noUser {
		headers["X-User-Id"] = user
	}
	var payload []byte
	if request != nil {
		payload = encode(t, request)
	}
	send(t, method, path, headers, payload, wantStatus, out)
}

// send is call for a raw payload and any headers.
func send(t *testing.T, method, path string, headers map[string]string, payload []byte, wantStatus int, out any) {
	t.Helper()
	req, err := http.NewRequest(method, baseURL()+path, bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("is the environment running? %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: status = %d, want %d; body: %s", method, path, resp.StatusCode, wantStatus, raw)
	}
	if out == nil {
		if len(raw) != 0 {
			t.Fatalf("%s %s: want no body, got: %s", method, path, raw)
		}
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		t.Fatalf("%s %s: response does not match the contract: %v; body: %s", method, path, err, raw)
	}
}

func encode(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// refused sends one request and checks the status and the error code.
func refused(t *testing.T, method, path, user string, request any, wantStatus int, wantCode string) {
	t.Helper()
	var got apiError
	call(t, method, path, user, request, wantStatus, &got)
	if got.Code != wantCode {
		t.Errorf("%s %s: code = %q, want %q", method, path, got.Code, wantCode)
	}
}

func createPost(t *testing.T, user, text string) post {
	t.Helper()
	var created post
	call(t, http.MethodPost, "/posts", user, body{"text": text}, http.StatusCreated, &created)
	return created
}

func getPost(t *testing.T, id string) post {
	t.Helper()
	var found post
	call(t, http.MethodGet, "/posts/"+id, alice, nil, http.StatusOK, &found)
	return found
}

func like(t *testing.T, user, id string) {
	t.Helper()
	call(t, http.MethodPut, "/posts/"+id+"/like", user, nil, http.StatusNoContent, nil)
}

func wantLikes(t *testing.T, id string, want int) {
	t.Helper()
	if got := getPost(t, id).LikeCount; got != want {
		t.Errorf("likeCount = %d, want %d", got, want)
	}
}

// readTimeline reads one page. An empty limit or cursor is not sent.
func readTimeline(t *testing.T, user, limit, cursor string) timeline {
	t.Helper()
	query := url.Values{}
	if limit != "" {
		query.Set("limit", limit)
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	path := "/timeline"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	var page timeline
	call(t, http.MethodGet, path, user, nil, http.StatusOK, &page)
	return page
}

// wantItems checks that the page shows exactly these posts, in this order.
func wantItems(t *testing.T, page timeline, want ...post) {
	t.Helper()
	if len(page.Items) != len(want) {
		t.Fatalf("got %d items, want %d: %+v", len(page.Items), len(want), page.Items)
	}
	for i := range want {
		if page.Items[i].ID != want[i].ID {
			t.Errorf("item %d is %+v, want %+v", i, page.Items[i], want[i])
		}
	}
}
