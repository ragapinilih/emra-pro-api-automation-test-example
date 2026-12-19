// Shared HTTP code for the post-service API tests. The tests talk to the
// service over HTTP only. Cases are in ../test-cases.yaml.
package api_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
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
	alice     = "usr-alice"
	bob       = "usr-bob"
	tina      = "usr-tina"
	theo      = "usr-theo"
	suspended = "usr-suspended"
	missing   = "usr-missing"
	broken    = "usr-broken"

	// noUser sends the request without an X-User-Id header.
	noUser = ""
)

var errorCodes = []string{
	"INVALID_REQUEST", "UNAUTHENTICATED", "FORBIDDEN", "NOT_FOUND", "CONFLICT",
	"USER_SERVICE_UNAVAILABLE", "MODERATION_SERVICE_UNAVAILABLE", "INTERNAL",
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type body map[string]any

type post struct {
	ID        string `json:"id"`
	AuthorID  string `json:"authorId"`
	Text      string `json:"text"`
	LikeCount int    `json:"likeCount"`
	CreatedAt string `json:"createdAt"`
}

type timeline struct {
	Items      []post  `json:"items"`
	NextCursor *string `json:"nextCursor"`
}

type report struct {
	ReportID string `json:"reportId"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type response struct {
	status int
	body   []byte
}

func baseURL() string {
	if u := os.Getenv("API_BASE_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "http://localhost:8081"
}

// secret is the key moderation-service and post-service share.
func secret() string {
	if s := os.Getenv("MODERATION_SECRET"); s != "" {
		return s
	}
	return "demo-secret"
}

// newUUID returns a random UUID that no post or report has.
func newUUID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// encode turns a request body into the exact bytes that are sent.
func encode(t *testing.T, payload any) []byte {
	t.Helper()
	if payload == nil {
		return nil
	}
	if raw, ok := payload.([]byte); ok {
		return raw
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// sign returns the X-Signature value for raw, keyed with key.
func sign(raw []byte, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write(raw)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// send makes one call. user == noUser leaves out X-User-Id; payload is nil,
// raw bytes, or a value to encode as JSON.
func send(t *testing.T, method, path, user string, headers map[string]string, payload any) response {
	t.Helper()
	raw := encode(t, payload)
	var reader io.Reader
	if raw != nil {
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, baseURL()+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if raw != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if user != noUser {
		req.Header.Set("X-User-Id", user)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: is the environment running? %v", method, path, err)
	}
	defer resp.Body.Close()
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: resp.StatusCode, body: got}
}

// want stops the test unless the status is the expected one.
func (r response) want(t *testing.T, status int, what string) response {
	t.Helper()
	if r.status != status {
		t.Fatalf("%s: status = %d, want %d; body: %s", what, r.status, status, r.body)
	}
	return r
}

// decodeStrict decodes the body and fails on any field not in the contract.
func decodeStrict[T any](t *testing.T, r response) T {
	t.Helper()
	var v T
	dec := json.NewDecoder(bytes.NewReader(r.body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("response does not match the contract: %v; status %d; body: %s", err, r.status, r.body)
	}
	return v
}

// exactFields checks that a JSON object body has exactly these fields.
func exactFields(t *testing.T, r response, want ...string) {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &m); err != nil {
		t.Fatalf("body is not a JSON object: %v; status %d; body: %s", err, r.status, r.body)
	}
	got := make([]string, 0, len(m))
	for k := range m {
		got = append(got, k)
	}
	sort.Strings(got)
	want = slices.Clone(want)
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Errorf("fields = %v, want exactly %v; status %d; body: %s", got, want, r.status, r.body)
	}
}

// checkError checks the documented error body: exactly code and message,
// with a documented code.
func checkError(t *testing.T, r response) {
	t.Helper()
	exactFields(t, r, "code", "message")
	e := decodeStrict[errorBody](t, r)
	if !slices.Contains(errorCodes, e.Code) {
		t.Errorf("code = %q, want one of %v; body: %s", e.Code, errorCodes, r.body)
	}
}

func checkUUID(t *testing.T, name, value string) {
	t.Helper()
	if !uuidPattern.MatchString(value) {
		t.Errorf("%s = %q, want a UUID", name, value)
	}
}

func checkDateTime(t *testing.T, name, value string) {
	t.Helper()
	if _, err := time.Parse(time.RFC3339Nano, value); err != nil {
		t.Errorf("%s = %q, want an RFC 3339 date-time: %v", name, value, err)
	}
}

func parseTime(t *testing.T, value string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		t.Fatalf("createdAt %q is not an RFC 3339 date-time: %v", value, err)
	}
	return ts
}

// --- Operations ---

func postPath(id string) string { return "/posts/" + url.PathEscape(id) }

func createPostCall(t *testing.T, user string, payload any) response {
	t.Helper()
	return send(t, http.MethodPost, "/posts", user, nil, payload)
}

// createPost is a `given` step: it creates a post and returns it.
func createPost(t *testing.T, user, text string) post {
	t.Helper()
	r := createPostCall(t, user, body{"text": text}).want(t, http.StatusCreated, "given: "+user+" creates a post")
	return decodeStrict[post](t, r)
}

func getPostCall(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodGet, postPath(id), user, nil, nil)
}

// readPost is a `given` or follow-up step that expects the post to exist.
func readPost(t *testing.T, user, id string) post {
	t.Helper()
	r := getPostCall(t, user, id).want(t, http.StatusOK, "GET /posts/"+id)
	return decodeStrict[post](t, r)
}

func deletePostCall(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodDelete, postPath(id), user, nil, nil)
}

func likeCall(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodPut, postPath(id)+"/like", user, nil, nil)
}

func unlikeCall(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodDelete, postPath(id)+"/like", user, nil, nil)
}

func reportCall(t *testing.T, user, id string) response {
	t.Helper()
	return send(t, http.MethodPost, postPath(id)+"/report", user, nil, nil)
}

// reportPost is a `given` step: it reports a post and returns the report ID.
func reportPost(t *testing.T, user, id string) string {
	t.Helper()
	r := reportCall(t, user, id).want(t, http.StatusAccepted, "given: "+user+" reports post "+id)
	return decodeStrict[report](t, r).ReportID
}

// callbackCall sends the moderation callback. signature is the X-Signature
// value, or "" to send none.
func callbackCall(t *testing.T, raw []byte, signature string) response {
	t.Helper()
	headers := map[string]string{}
	if signature != "" {
		headers["X-Signature"] = signature
	}
	return send(t, http.MethodPost, "/callbacks/moderation", noUser, headers, raw)
}

// signedCallback sends a correctly signed callback.
func signedCallback(t *testing.T, payload any) response {
	t.Helper()
	raw := encode(t, payload)
	return callbackCall(t, raw, sign(raw, secret()))
}

// moderate is a `given` step: a signed callback that must return 204.
func moderate(t *testing.T, reportID, result string) {
	t.Helper()
	signedCallback(t, body{"reportId": reportID, "result": result}).
		want(t, http.StatusNoContent, "given: signed callback "+result+" for report "+reportID)
}

func timelineCall(t *testing.T, user string, query url.Values) response {
	t.Helper()
	path := "/timeline"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	return send(t, http.MethodGet, path, user, nil, nil)
}

// readTimeline expects 200 and decodes the page.
func readTimeline(t *testing.T, user string, query url.Values) timeline {
	t.Helper()
	r := timelineCall(t, user, query).want(t, http.StatusOK, "GET /timeline as "+user)
	return decodeStrict[timeline](t, r)
}

func limit(n int) url.Values { return url.Values{"limit": {fmt.Sprint(n)}} }

func page(n int, cursor string) url.Values {
	return url.Values{"limit": {fmt.Sprint(n)}, "cursor": {cursor}}
}

// ensureTimelineHas is a `given` step: it makes sure the user's timeline
// holds at least n posts, creating the user's own posts only if needed.
func ensureTimelineHas(t *testing.T, user string, n int) {
	t.Helper()
	count := 0
	query := limit(50)
	for count < n {
		tl := readTimeline(t, user, query)
		count += len(tl.Items)
		if tl.NextCursor == nil {
			break
		}
		query = page(50, *tl.NextCursor)
	}
	for ; count < n; count++ {
		createPost(t, user, fmt.Sprintf("filler post %d", count))
	}
}

func ids(posts []post) []string {
	out := make([]string, len(posts))
	for i, p := range posts {
		out[i] = p.ID
	}
	return out
}

func checkContains(t *testing.T, tl timeline, id string) {
	t.Helper()
	if !slices.Contains(ids(tl.Items), id) {
		t.Errorf("items do not contain post %s; got ids %v", id, ids(tl.Items))
	}
}

func checkNotContains(t *testing.T, tl timeline, id string) {
	t.Helper()
	if slices.Contains(ids(tl.Items), id) {
		t.Errorf("items contain post %s, want it absent; got ids %v", id, ids(tl.Items))
	}
}

func checkNoOverlap(t *testing.T, first, second timeline) {
	t.Helper()
	for _, id := range ids(second.Items) {
		if slices.Contains(ids(first.Items), id) {
			t.Errorf("post %s is on both pages; page 1 %v, page 2 %v", id, ids(first.Items), ids(second.Items))
		}
	}
}

// checkStatusLater is a follow-up GET that checks whether a post can be read.
func checkStatusLater(t *testing.T, user, id string, status int) {
	t.Helper()
	r := getPostCall(t, user, id)
	if r.status != status {
		t.Errorf("later GET /posts/%s as %s: status = %d, want %d; body: %s", id, user, r.status, status, r.body)
	}
}
