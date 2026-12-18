// Shared HTTP code for the post-service API tests. The tests call the service
// only over HTTP, at API_BASE_URL (default http://localhost:8081).
package api_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// Fixture users from the user-service mock (see test-basis.yaml).
const (
	alice     = "usr-alice" // active, follows usr-bob
	bob       = "usr-bob"   // active, follows nobody
	tina      = "usr-tina"  // active, follows usr-theo
	theo      = "usr-theo"  // active, follows nobody
	suspended = "usr-suspended"
	missing   = "usr-missing" // unknown to user-service
	broken    = "usr-broken"  // user-service answers 500

	// noUser sends no X-User-Id header.
	noUser = ""

	// unusedID is a well-formed UUID that names nothing.
	unusedID = "00000000-0000-0000-0000-000000000000"

	// secret signs moderation callbacks in the test environment.
	secret = "demo-secret"
)

var errorCodes = []string{
	"INVALID_REQUEST", "UNAUTHENTICATED", "FORBIDDEN", "NOT_FOUND", "CONFLICT",
	"USER_SERVICE_UNAVAILABLE", "MODERATION_SERVICE_UNAVAILABLE", "INTERNAL",
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type body map[string]any

// post is the Post schema.
type post struct {
	ID        string `json:"id"`
	AuthorID  string `json:"authorId"`
	Text      string `json:"text"`
	LikeCount int    `json:"likeCount"`
	CreatedAt string `json:"createdAt"`
}

// timeline is the Timeline schema.
type timeline struct {
	Items      []post  `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

// report is the Report schema.
type report struct {
	ReportID string `json:"reportId"`
}

// apiError is the Error schema.
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// response is what a call returned.
type response struct {
	method, path string
	status       int
	raw          []byte
}

func baseURL() string {
	if u := os.Getenv("API_BASE_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "http://localhost:8081"
}

// send makes one request. payload is nil (no body), []byte (sent as is) or a
// value that is encoded as JSON. user "" sends no X-User-Id.
func send(t *testing.T, method, path, user string, headers map[string]string, payload any) response {
	t.Helper()
	var reader io.Reader
	switch p := payload.(type) {
	case nil:
	case []byte:
		reader = bytes.NewReader(p)
	default:
		encoded, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, baseURL()+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if reader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if user != noUser {
		req.Header.Set("X-User-Id", user)
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: is the environment running? %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{method: method, path: path, status: resp.StatusCode, raw: raw}
}

// want stops the test unless the response has the expected status.
func (r response) want(t *testing.T, status int) response {
	t.Helper()
	if r.status != status {
		t.Fatalf("%s %s: status = %d, want %d; body: %s", r.method, r.path, r.status, status, r.raw)
	}
	return r
}

// decode decodes the body strictly into v: a field the contract does not
// define fails the test.
func (r response) decode(t *testing.T, v any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(r.raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("%s %s: response does not match the contract: %v; body: %s", r.method, r.path, err, r.raw)
	}
}

// wantFields checks that the body is a JSON object with exactly these keys.
func (r response) wantFields(t *testing.T, keys ...string) {
	t.Helper()
	var object map[string]json.RawMessage
	if err := json.Unmarshal(r.raw, &object); err != nil {
		t.Fatalf("%s %s: body is not a JSON object: %v; body: %s", r.method, r.path, err, r.raw)
	}
	got := make([]string, 0, len(object))
	for k := range object {
		got = append(got, k)
	}
	sort.Strings(got)
	want := slices.Clone(keys)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Errorf("%s %s: fields = %v, want exactly %v; body: %s", r.method, r.path, got, want, r.raw)
	}
}

func (r response) post(t *testing.T) post {
	t.Helper()
	var p post
	r.decode(t, &p)
	return p
}

func (r response) timeline(t *testing.T) timeline {
	t.Helper()
	var tl timeline
	r.decode(t, &tl)
	return tl
}

// wantErrorBody checks PST-C12: exactly code and message, with a documented code.
func (r response) wantErrorBody(t *testing.T) {
	t.Helper()
	r.wantFields(t, "code", "message")
	var e apiError
	r.decode(t, &e)
	if !slices.Contains(errorCodes, e.Code) {
		t.Errorf("%s %s: error code = %q, want one of %v; body: %s", r.method, r.path, e.Code, errorCodes, r.raw)
	}
}

// --- Operations ---

func createPost(t *testing.T, user string, payload any) response {
	t.Helper()
	return send(t, http.MethodPost, "/posts", user, nil, payload)
}

func getPost(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodGet, "/posts/"+url.PathEscape(id), user, nil, nil)
}

func deletePost(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodDelete, "/posts/"+url.PathEscape(id), user, nil, nil)
}

func likePost(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodPut, "/posts/"+url.PathEscape(id)+"/like", user, nil, nil)
}

func unlikePost(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodDelete, "/posts/"+url.PathEscape(id)+"/like", user, nil, nil)
}

func reportPost(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodPost, "/posts/"+url.PathEscape(id)+"/report", user, nil, nil)
}

// getTimeline sends the query values given; an empty value is left out.
func getTimeline(t *testing.T, user string, query map[string]string) response {
	t.Helper()
	values := url.Values{}
	for k, v := range query {
		if v != "" {
			values.Set(k, v)
		}
	}
	path := "/timeline"
	if len(values) > 0 {
		path += "?" + values.Encode()
	}
	return send(t, http.MethodGet, path, user, nil, nil)
}

// callback posts raw to the moderation callback with the given X-Signature;
// signature "" sends no header.
func callback(t *testing.T, raw []byte, signature string) response {
	t.Helper()
	var headers map[string]string
	if signature != "" {
		headers = map[string]string{"X-Signature": signature}
	}
	return send(t, http.MethodPost, "/callbacks/moderation", noUser, headers, raw)
}

// --- Setup helpers ---

// unique gives text that differs on every call, so reruns do not collide.
func unique(prefix string) string {
	return fmt.Sprintf("%s %d", prefix, time.Now().UnixNano())
}

// newPost creates a post with unique text and returns it.
func newPost(t *testing.T, user string) post {
	t.Helper()
	return newPostWithText(t, user, unique("post by "+user))
}

func newPostWithText(t *testing.T, user, text string) post {
	t.Helper()
	return createPost(t, user, body{"text": text}).want(t, http.StatusCreated).post(t)
}

// newReport reports the post and returns the report ID.
func newReport(t *testing.T, user, postID string) string {
	t.Helper()
	var r report
	reportPost(t, user, postID).want(t, http.StatusAccepted).decode(t, &r)
	return r.ReportID
}

// jsonBytes encodes v as the exact raw body that will be signed and sent.
func jsonBytes(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// hmacHex is the hex HMAC-SHA256 of raw with key.
func hmacHex(key string, raw []byte) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write(raw)
	return hex.EncodeToString(mac.Sum(nil))
}

// sign is the X-Signature for raw with the shared secret.
func sign(raw []byte) string { return "sha256=" + hmacHex(secret, raw) }

// sendResult sends a correctly signed callback and returns the response.
func sendResult(t *testing.T, reportID, result string) response {
	t.Helper()
	raw := jsonBytes(t, body{"reportId": reportID, "result": result})
	return callback(t, raw, sign(raw))
}

// setResult sends a correctly signed callback that must be accepted.
func setResult(t *testing.T, reportID, result string) {
	t.Helper()
	sendResult(t, reportID, result).want(t, http.StatusNoContent)
}

// wantLikeCount reads the post and checks its like count.
func wantLikeCount(t *testing.T, id string, want int) {
	t.Helper()
	p := getPost(t, alice, id).want(t, http.StatusOK).post(t)
	if p.LikeCount != want {
		t.Errorf("likeCount = %d, want %d", p.LikeCount, want)
	}
}

func ids(items []post) []string {
	out := make([]string, len(items))
	for i, p := range items {
		out[i] = p.ID
	}
	return out
}

func indexOf(items []post, id string) int {
	return slices.Index(ids(items), id)
}

func parseTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("createdAt %q is not a date-time: %v", value, err)
	}
	return parsed
}
