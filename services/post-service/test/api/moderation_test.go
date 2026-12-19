// reportPost and receiveModerationResult.
package api_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"
)

func TestReportPost(t *testing.T) {
	t.Run("TC-PST-040 any user reports another user's post", func(t *testing.T) {
		p := createPost(t, alice, "Please check this")
		r := reportCall(t, bob, p.ID).want(t, http.StatusAccepted, "report")
		exactFields(t, r, "reportId")
		checkUUID(t, "reportId", decodeStrict[report](t, r).ReportID)
	})

	t.Run("TC-PST-041 a reported post can still be read", func(t *testing.T) {
		p := createPost(t, alice, "reported, pending")
		reportPost(t, bob, p.ID)
		r := getPostCall(t, tina, p.ID).want(t, http.StatusOK, "get a reported post")
		if got := decodeStrict[post](t, r); got.ID != p.ID {
			t.Errorf("id = %q, want %q", got.ID, p.ID)
		}
	})

	t.Run("TC-PST-042 a reported post stays on the timeline", func(t *testing.T) {
		p := createPost(t, bob, "reported, pending")
		reportPost(t, tina, p.ID)
		checkContains(t, readTimeline(t, alice, limit(50)), p.ID)
	})

	t.Run("TC-PST-043 returns 503 when moderation-service fails", func(t *testing.T) {
		p := createPost(t, alice, "BREAK_MODERATION")
		r := reportCall(t, bob, p.ID).want(t, http.StatusServiceUnavailable, "moderation-service fails")
		checkError(t, r)
	})

	t.Run("TC-PST-067 reporting a post that does not exist returns 404", func(t *testing.T) {
		reportCall(t, alice, newUUID(t)).want(t, http.StatusNotFound, "report an unknown post")
	})
}

func TestModerationCallback(t *testing.T) {
	// pending creates a post by alice that bob reports, and returns both IDs.
	pending := func(t *testing.T) (postID, reportID string) {
		t.Helper()
		p := createPost(t, alice, "awaiting moderation")
		return p.ID, reportPost(t, bob, p.ID)
	}

	t.Run("TC-PST-044 refuses a callback without X-Signature", func(t *testing.T) {
		postID, reportID := pending(t)
		raw := encode(t, body{"reportId": reportID, "result": "rejected"})
		r := callbackCall(t, raw, "").want(t, http.StatusUnauthorized, "no signature")
		checkError(t, r)
		checkStatusLater(t, tina, postID, http.StatusOK)
	})

	t.Run("TC-PST-045 refuses a callback signed with the wrong secret", func(t *testing.T) {
		postID, reportID := pending(t)
		raw := encode(t, body{"reportId": reportID, "result": "rejected"})
		callbackCall(t, raw, sign(raw, "wrong-secret")).want(t, http.StatusUnauthorized, "wrong secret")
		checkStatusLater(t, tina, postID, http.StatusOK)
	})

	t.Run("TC-PST-046 refuses a signature that belongs to a different body", func(t *testing.T) {
		postID, reportID := pending(t)
		signed := encode(t, body{"reportId": reportID, "result": "approved"})
		sent := encode(t, body{"reportId": reportID, "result": "rejected"})
		callbackCall(t, sent, sign(signed, secret())).want(t, http.StatusUnauthorized, "signature of another body")
		checkStatusLater(t, tina, postID, http.StatusOK)
	})

	t.Run("TC-PST-047 refuses a signature without the sha256= prefix", func(t *testing.T) {
		_, reportID := pending(t)
		raw := encode(t, body{"reportId": reportID, "result": "rejected"})
		mac := hmac.New(sha256.New, []byte(secret()))
		mac.Write(raw)
		callbackCall(t, raw, hex.EncodeToString(mac.Sum(nil))).want(t, http.StatusUnauthorized, "no sha256= prefix")
	})

	t.Run("TC-PST-048 an unsigned malformed callback gets 401, not 400", func(t *testing.T) {
		raw := encode(t, body{"reportId": "x", "result": "maybe", "extra": true})
		callbackCall(t, raw, "").want(t, http.StatusUnauthorized, "unsigned malformed callback")
	})

	t.Run("TC-PST-049 an unsigned callback for an unknown report gets 401, not 404", func(t *testing.T) {
		raw := encode(t, body{"reportId": newUUID(t), "result": "approved"})
		callbackCall(t, raw, "").want(t, http.StatusUnauthorized, "unsigned callback, unknown report")
	})

	t.Run("TC-PST-050 accepts a rejected result for a pending report", func(t *testing.T) {
		_, reportID := pending(t)
		signedCallback(t, body{"reportId": reportID, "result": "rejected"}).want(t, http.StatusNoContent, "rejected result")
	})

	t.Run("TC-PST-051 a rejected post reads as not found", func(t *testing.T) {
		postID, reportID := pending(t)
		moderate(t, reportID, "rejected")
		getPostCall(t, tina, postID).want(t, http.StatusNotFound, "get a rejected post")
	})

	t.Run("TC-PST-052 a rejected post leaves the timeline", func(t *testing.T) {
		p := createPost(t, bob, "will be rejected")
		reportID := reportPost(t, tina, p.ID)
		moderate(t, reportID, "rejected")
		checkNotContains(t, readTimeline(t, alice, limit(50)), p.ID)
	})

	t.Run("TC-PST-053 an approved post can still be read, unchanged", func(t *testing.T) {
		created := createPost(t, alice, "will be approved")
		reportID := reportPost(t, bob, created.ID)
		moderate(t, reportID, "approved")
		r := getPostCall(t, tina, created.ID).want(t, http.StatusOK, "get an approved post")
		got := decodeStrict[post](t, r)
		if got.ID != created.ID || got.AuthorID != created.AuthorID || got.Text != created.Text || got.CreatedAt != created.CreatedAt {
			t.Errorf("post = %+v, want id, authorId, text and createdAt of %+v", got, created)
		}
	})

	t.Run("TC-PST-054 an approved post stays on the timeline", func(t *testing.T) {
		p := createPost(t, bob, "will be approved")
		reportID := reportPost(t, tina, p.ID)
		moderate(t, reportID, "approved")
		checkContains(t, readTimeline(t, alice, limit(50)), p.ID)
	})

	t.Run("TC-PST-055 a repeated rejected callback changes nothing", func(t *testing.T) {
		postID, reportID := pending(t)
		moderate(t, reportID, "rejected")
		signedCallback(t, body{"reportId": reportID, "result": "rejected"}).want(t, http.StatusNoContent, "repeated rejected")
		checkStatusLater(t, tina, postID, http.StatusNotFound)
	})

	t.Run("TC-PST-056 a repeated approved callback changes nothing", func(t *testing.T) {
		postID, reportID := pending(t)
		moderate(t, reportID, "approved")
		signedCallback(t, body{"reportId": reportID, "result": "approved"}).want(t, http.StatusNoContent, "repeated approved")
		checkStatusLater(t, tina, postID, http.StatusOK)
	})

	t.Run("TC-PST-057 refuses rejected after approved", func(t *testing.T) {
		postID, reportID := pending(t)
		moderate(t, reportID, "approved")
		r := signedCallback(t, body{"reportId": reportID, "result": "rejected"}).want(t, http.StatusConflict, "rejected after approved")
		checkError(t, r)
		checkStatusLater(t, tina, postID, http.StatusOK)
	})

	t.Run("TC-PST-058 refuses approved after rejected", func(t *testing.T) {
		postID, reportID := pending(t)
		moderate(t, reportID, "rejected")
		signedCallback(t, body{"reportId": reportID, "result": "approved"}).want(t, http.StatusConflict, "approved after rejected")
		checkStatusLater(t, tina, postID, http.StatusNotFound)
	})

	t.Run("TC-PST-059 refuses a signed callback for an unknown report", func(t *testing.T) {
		signedCallback(t, body{"reportId": newUUID(t), "result": "approved"}).want(t, http.StatusNotFound, "unknown report")
	})

	t.Run("TC-PST-068 refuses a signed callback without reportId", func(t *testing.T) {
		r := signedCallback(t, body{"result": "approved"}).want(t, http.StatusBadRequest, "no reportId")
		checkError(t, r)
	})

	t.Run("TC-PST-069 refuses a signed callback without result", func(t *testing.T) {
		_, reportID := pending(t)
		signedCallback(t, body{"reportId": reportID}).want(t, http.StatusBadRequest, "no result")
	})

	t.Run("TC-PST-070 refuses a signed callback with an unknown result value", func(t *testing.T) {
		postID, reportID := pending(t)
		signedCallback(t, body{"reportId": reportID, "result": "pending"}).want(t, http.StatusBadRequest, "result pending")
		checkStatusLater(t, tina, postID, http.StatusOK)
	})

	t.Run("TC-PST-071 refuses a signed callback with an extra field", func(t *testing.T) {
		postID, reportID := pending(t)
		signedCallback(t, body{"reportId": reportID, "result": "rejected", "reason": "spam"}).want(t, http.StatusBadRequest, "extra field")
		checkStatusLater(t, tina, postID, http.StatusOK)
	})
}
