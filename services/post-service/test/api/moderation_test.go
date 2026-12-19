package api_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"
)

const (
	callbackPath    = "/callbacks/moderation"
	callbackSecret  = "demo-secret" // see fixtures in test-basis.yaml
	wrongSecret     = "wrong-secret"
	breakModeration = "BREAK_MODERATION" // the mocked moderation-service fails for this text
)

func TestReportPost(t *testing.T) {
	t.Run("TC-PST-058 accepts a report and keeps the post visible", func(t *testing.T) {
		p := createPost(t, theo, "Report me")
		reportPost(t, alice, p.ID)
		getPost(t, p.ID)
	})

	t.Run("TC-PST-059 returns 404 for an unknown post", func(t *testing.T) {
		refused(t, http.MethodPost, "/posts/"+unknownPostID+"/report", alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-060 returns 404 for a malformed ID", func(t *testing.T) {
		refused(t, http.MethodPost, "/posts/"+malformedPostID+"/report", alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-061 refuses a request without a user", func(t *testing.T) {
		p := createPost(t, theo, "Hello")
		refused(t, http.MethodPost, "/posts/"+p.ID+"/report", noUser, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-062 lets an unknown user report a post", func(t *testing.T) {
		p := createPost(t, theo, "Hello")
		reportPost(t, missing, p.ID)
	})

	t.Run("TC-PST-063 returns 503 when moderation-service fails", func(t *testing.T) {
		p := createPost(t, theo, breakModeration)
		refused(t, http.MethodPost, "/posts/"+p.ID+"/report", alice, nil,
			http.StatusServiceUnavailable, "MODERATION_SERVICE_UNAVAILABLE")
	})
}

// In these tests, the test plays the part of moderation-service and sends the callback.
func TestModerationCallback(t *testing.T) {
	t.Run("TC-PST-064 hides the post when rejected", func(t *testing.T) {
		p, reportID := reportedPost(t)
		acceptCallback(t, body{"reportId": reportID, "result": "rejected"})
		wantHidden(t, p.ID)
		if inTimeline(t, theo, p.ID) {
			t.Error("the rejected post is still in the timeline")
		}
	})

	t.Run("TC-PST-065 keeps the post when approved", func(t *testing.T) {
		p, reportID := reportedPost(t)
		acceptCallback(t, body{"reportId": reportID, "result": "approved"})
		getPost(t, p.ID)
		if !inTimeline(t, theo, p.ID) {
			t.Error("the approved post is not in the timeline")
		}
	})

	t.Run("TC-PST-066 refuses a missing signature", func(t *testing.T) {
		p, reportID := reportedPost(t)
		payload := encode(t, body{"reportId": reportID, "result": "rejected"})
		refuseCallback(t, payload, "", http.StatusUnauthorized, "UNAUTHENTICATED")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-067 refuses a signature with another secret", func(t *testing.T) {
		p, reportID := reportedPost(t)
		payload := encode(t, body{"reportId": reportID, "result": "rejected"})
		refuseCallback(t, payload, sign(wrongSecret, payload), http.StatusUnauthorized, "UNAUTHENTICATED")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-068 refuses a body changed after signing", func(t *testing.T) {
		p, reportID := reportedPost(t)
		signed := encode(t, body{"reportId": reportID, "result": "approved"})
		changed := encode(t, body{"reportId": reportID, "result": "rejected"})
		refuseCallback(t, changed, sign(callbackSecret, signed), http.StatusUnauthorized, "UNAUTHENTICATED")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-069 checks the signature before the body", func(t *testing.T) {
		payload := []byte("not-json")
		refuseCallback(t, payload, sign(wrongSecret, payload), http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-070 accepts the same callback twice", func(t *testing.T) {
		p, reportID := reportedPost(t)
		acceptCallback(t, body{"reportId": reportID, "result": "rejected"})
		acceptCallback(t, body{"reportId": reportID, "result": "rejected"})
		wantHidden(t, p.ID)
	})

	t.Run("TC-PST-071 refuses approved after rejected", func(t *testing.T) {
		p, reportID := reportedPost(t)
		acceptCallback(t, body{"reportId": reportID, "result": "rejected"})
		refuseSigned(t, body{"reportId": reportID, "result": "approved"}, http.StatusConflict, "CONFLICT")
		wantHidden(t, p.ID)
	})

	t.Run("TC-PST-072 refuses rejected after approved", func(t *testing.T) {
		p, reportID := reportedPost(t)
		acceptCallback(t, body{"reportId": reportID, "result": "approved"})
		refuseSigned(t, body{"reportId": reportID, "result": "rejected"}, http.StatusConflict, "CONFLICT")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-073 returns 404 for an unknown report", func(t *testing.T) {
		refuseSigned(t, body{"reportId": "00000000-0000-0000-0000-000000000000", "result": "approved"},
			http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-074 refuses a callback without a result", func(t *testing.T) {
		_, reportID := reportedPost(t)
		refuseSigned(t, body{"reportId": reportID}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-075 refuses an unknown field", func(t *testing.T) {
		p, reportID := reportedPost(t)
		refuseSigned(t, body{"reportId": reportID, "result": "rejected", "reason": "spam"},
			http.StatusBadRequest, "INVALID_REQUEST")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-076 refuses an unknown result", func(t *testing.T) {
		p, reportID := reportedPost(t)
		refuseSigned(t, body{"reportId": reportID, "result": "maybe"}, http.StatusBadRequest, "INVALID_REQUEST")
		getPost(t, p.ID)
	})
}

// reportPost reports a post and returns the report ID.
func reportPost(t *testing.T, user, postID string) string {
	t.Helper()
	var report struct {
		ReportID string `json:"reportId"`
	}
	call(t, http.MethodPost, "/posts/"+postID+"/report", user, nil, http.StatusAccepted, &report)
	if report.ReportID == "" {
		t.Fatal("reportId is missing")
	}
	return report.ReportID
}

// reportedPost creates a post by theo that alice has reported.
func reportedPost(t *testing.T) (post, string) {
	t.Helper()
	p := createPost(t, theo, "Reported")
	return p, reportPost(t, alice, p.ID)
}

// sign returns the X-Signature header for a payload.
func sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func acceptCallback(t *testing.T, request body) {
	t.Helper()
	payload := encode(t, request)
	headers := map[string]string{"X-Signature": sign(callbackSecret, payload)}
	send(t, http.MethodPost, callbackPath, headers, payload, http.StatusNoContent, nil)
}

// refuseSigned sends a callback with a valid signature that must be refused.
func refuseSigned(t *testing.T, request body, wantStatus int, wantCode string) {
	t.Helper()
	payload := encode(t, request)
	refuseCallback(t, payload, sign(callbackSecret, payload), wantStatus, wantCode)
}

// refuseCallback sends a raw callback. An empty signature is not sent.
func refuseCallback(t *testing.T, payload []byte, signature string, wantStatus int, wantCode string) {
	t.Helper()
	headers := map[string]string{}
	if signature != "" {
		headers["X-Signature"] = signature
	}
	var got apiError
	send(t, http.MethodPost, callbackPath, headers, payload, wantStatus, &got)
	if got.Code != wantCode {
		t.Errorf("code = %q, want %q", got.Code, wantCode)
	}
}

func wantHidden(t *testing.T, postID string) {
	t.Helper()
	refused(t, http.MethodGet, "/posts/"+postID, alice, nil, http.StatusNotFound, "NOT_FOUND")
}

func inTimeline(t *testing.T, user, postID string) bool {
	t.Helper()
	for _, item := range readTimeline(t, user, "50", "").Items {
		if item.ID == postID {
			return true
		}
	}
	return false
}
