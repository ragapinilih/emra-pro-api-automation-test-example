package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestCreatePost(t *testing.T) {
	t.Run("TC-PST-001 accepts 1 character and returns the post", func(t *testing.T) {
		got := createPost(t, alice, "a")
		if got.ID == "" || got.CreatedAt == "" {
			t.Errorf("id and createdAt must be set: %+v", got)
		}
		if got.AuthorID != alice || got.Text != "a" || got.LikeCount != 0 {
			t.Errorf("got %+v, want authorId %q, text %q, likeCount 0", got, alice, "a")
		}
	})

	t.Run("TC-PST-002 accepts 280 characters", func(t *testing.T) {
		text := strings.Repeat("a", 280)
		if got := createPost(t, alice, text); got.Text != text {
			t.Errorf("text = %q, want it unchanged", got.Text)
		}
	})

	t.Run("TC-PST-003 refuses 281 characters", func(t *testing.T) {
		refuseCreate(t, alice, body{"text": strings.Repeat("a", 281)}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-004 counts an emoji as one character", func(t *testing.T) {
		text := strings.Repeat("😀", 280)
		if got := createPost(t, alice, text); got.Text != text {
			t.Errorf("text = %q, want it unchanged", got.Text)
		}
	})

	t.Run("TC-PST-005 removes surrounding whitespace before counting", func(t *testing.T) {
		text := strings.Repeat("a", 280)
		if got := createPost(t, alice, "  "+text+"  "); got.Text != text {
			t.Errorf("text = %q, want it without the spaces", got.Text)
		}
	})

	t.Run("TC-PST-006 refuses the NUL character", func(t *testing.T) {
		refuseCreate(t, alice, body{"text": "a\x00b"}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-007 refuses an empty text", func(t *testing.T) {
		refuseCreate(t, alice, body{"text": ""}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-008 refuses only whitespace", func(t *testing.T) {
		refuseCreate(t, alice, body{"text": " \t\n"}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-009 refuses a suspended user", func(t *testing.T) {
		refuseCreate(t, suspended, body{"text": "Hello"}, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("TC-PST-010 refuses an unknown user", func(t *testing.T) {
		refuseCreate(t, missing, body{"text": "Hello"}, http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-011 returns 503 when user-service fails", func(t *testing.T) {
		refuseCreate(t, broken, body{"text": "Hello"}, http.StatusServiceUnavailable, "USER_SERVICE_UNAVAILABLE")
	})

	t.Run("TC-PST-012 refuses a request without a user", func(t *testing.T) {
		refuseCreate(t, noUser, body{"text": "Hello"}, http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-013 refuses a body without text", func(t *testing.T) {
		refuseCreate(t, alice, body{}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-014 refuses an unknown field", func(t *testing.T) {
		refuseCreate(t, alice, body{"text": "Hello", "likeCount": 100}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-015 refuses a text that is a number", func(t *testing.T) {
		refuseCreate(t, alice, body{"text": 123}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-056 refuses invalid text before a suspended user", func(t *testing.T) {
		refuseCreate(t, suspended, body{"text": ""}, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-057 refuses invalid text before an unknown user", func(t *testing.T) {
		refuseCreate(t, missing, body{"text": ""}, http.StatusBadRequest, "INVALID_REQUEST")
	})
}

func TestGetPost(t *testing.T) {
	t.Run("TC-PST-016 returns an existing post to another user", func(t *testing.T) {
		created := createPost(t, bob, "Hello from Bob")
		if got := getPost(t, created.ID); got != created { // read as alice
			t.Errorf("got %+v, want %+v", got, created)
		}
	})

	t.Run("TC-PST-017 returns 404 for an unknown post", func(t *testing.T) {
		refused(t, http.MethodGet, "/posts/"+unknownPostID, alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-018 refuses a request without a user", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		refused(t, http.MethodGet, "/posts/"+p.ID, noUser, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-045 lets an unknown user read a post", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		var got post
		call(t, http.MethodGet, "/posts/"+p.ID, missing, nil, http.StatusOK, &got)
		if got.ID != p.ID {
			t.Errorf("id = %q, want %q", got.ID, p.ID)
		}
	})

	t.Run("TC-PST-047 returns 404 for a malformed ID", func(t *testing.T) {
		refused(t, http.MethodGet, "/posts/"+malformedPostID, alice, nil, http.StatusNotFound, "NOT_FOUND")
	})
}

func TestDeletePost(t *testing.T) {
	t.Run("TC-PST-019 lets the author delete their post", func(t *testing.T) {
		p := createPost(t, alice, "Delete me")
		call(t, http.MethodDelete, "/posts/"+p.ID, alice, nil, http.StatusNoContent, nil)
		refused(t, http.MethodGet, "/posts/"+p.ID, alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-020 refuses to delete another user's post", func(t *testing.T) {
		p := createPost(t, bob, "Bob's post")
		refused(t, http.MethodDelete, "/posts/"+p.ID, alice, nil, http.StatusForbidden, "FORBIDDEN")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-021 returns 404 when the post was already deleted", func(t *testing.T) {
		p := createPost(t, alice, "Delete me twice")
		call(t, http.MethodDelete, "/posts/"+p.ID, alice, nil, http.StatusNoContent, nil)
		refused(t, http.MethodDelete, "/posts/"+p.ID, alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-022 refuses a request without a user", func(t *testing.T) {
		p := createPost(t, alice, "Keep me")
		refused(t, http.MethodDelete, "/posts/"+p.ID, noUser, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
		getPost(t, p.ID)
	})

	t.Run("TC-PST-048 returns 404 for a malformed ID", func(t *testing.T) {
		refused(t, http.MethodDelete, "/posts/"+malformedPostID, alice, nil, http.StatusNotFound, "NOT_FOUND")
	})
}

func refuseCreate(t *testing.T, user string, request body, wantStatus int, wantCode string) {
	t.Helper()
	refused(t, http.MethodPost, "/posts", user, request, wantStatus, wantCode)
}
