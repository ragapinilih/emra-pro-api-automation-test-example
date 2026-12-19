// createPost, getPost and deletePost.
package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestCreatePost(t *testing.T) {
	t.Run("TC-PST-001 refuses empty text", func(t *testing.T) {
		r := createPostCall(t, alice, body{"text": ""}).want(t, http.StatusBadRequest, "empty text")
		checkError(t, r)
	})

	t.Run("TC-PST-002 accepts text of exactly 1 character", func(t *testing.T) {
		createPostCall(t, alice, body{"text": "a"}).want(t, http.StatusCreated, "1 character")
	})

	t.Run("TC-PST-003 accepts text of exactly 280 characters", func(t *testing.T) {
		createPostCall(t, alice, body{"text": strings.Repeat("a", 280)}).want(t, http.StatusCreated, "280 characters")
	})

	t.Run("TC-PST-004 refuses text of 281 characters", func(t *testing.T) {
		createPostCall(t, alice, body{"text": strings.Repeat("a", 281)}).want(t, http.StatusBadRequest, "281 characters")
	})

	t.Run("TC-PST-005 accepts 280 characters surrounded by spaces", func(t *testing.T) {
		text := "   " + strings.Repeat("a", 280) + "   "
		createPostCall(t, alice, body{"text": text}).want(t, http.StatusCreated, "280 characters plus surrounding spaces")
	})

	t.Run("TC-PST-006 accepts 280 emoji", func(t *testing.T) {
		createPostCall(t, alice, body{"text": strings.Repeat("😀", 280)}).want(t, http.StatusCreated, "280 emoji")
	})

	t.Run("TC-PST-007 refuses 281 emoji", func(t *testing.T) {
		createPostCall(t, alice, body{"text": strings.Repeat("😀", 281)}).want(t, http.StatusBadRequest, "281 emoji")
	})

	t.Run("TC-PST-008 refuses text containing the NUL character", func(t *testing.T) {
		createPostCall(t, alice, body{"text": "Hello\x00world"}).want(t, http.StatusBadRequest, "text with NUL")
	})

	t.Run("TC-PST-009 refuses text made only of spaces", func(t *testing.T) {
		createPostCall(t, alice, body{"text": "     "}).want(t, http.StatusBadRequest, "only spaces")
	})

	t.Run("TC-PST-010 refuses text made only of tabs and newlines", func(t *testing.T) {
		createPostCall(t, alice, body{"text": "\t\n\t\n"}).want(t, http.StatusBadRequest, "only tabs and newlines")
	})

	t.Run("TC-PST-011 an active user creates a post", func(t *testing.T) {
		r := createPostCall(t, alice, body{"text": "Hello from alice"}).want(t, http.StatusCreated, "active user")
		exactFields(t, r, "id", "authorId", "text", "likeCount", "createdAt")
		p := decodeStrict[post](t, r)
		checkUUID(t, "id", p.ID)
		if p.AuthorID != alice {
			t.Errorf("authorId = %q, want %q; body: %s", p.AuthorID, alice, r.body)
		}
		if p.Text != "Hello from alice" {
			t.Errorf("text = %q, want %q; body: %s", p.Text, "Hello from alice", r.body)
		}
		if p.LikeCount < 0 {
			t.Errorf("likeCount = %d, want at least 0", p.LikeCount)
		}
		checkDateTime(t, "createdAt", p.CreatedAt)
	})

	t.Run("TC-PST-012 refuses a post from a suspended user", func(t *testing.T) {
		r := createPostCall(t, suspended, body{"text": "Hello"}).want(t, http.StatusForbidden, "suspended user")
		checkError(t, r)
	})

	t.Run("TC-PST-013 refuses a post from an unknown user", func(t *testing.T) {
		createPostCall(t, missing, body{"text": "Hello"}).want(t, http.StatusUnauthorized, "unknown user")
	})

	t.Run("TC-PST-030 returns 503 when user-service fails", func(t *testing.T) {
		r := createPostCall(t, broken, body{"text": "Hello"}).want(t, http.StatusServiceUnavailable, "user-service fails")
		checkError(t, r)
	})

	t.Run("TC-PST-060 refuses a post without the text field", func(t *testing.T) {
		createPostCall(t, alice, body{}).want(t, http.StatusBadRequest, "no text field")
	})

	t.Run("TC-PST-061 refuses a post with an extra field", func(t *testing.T) {
		createPostCall(t, alice, body{"text": "Hello", "authorId": bob}).want(t, http.StatusBadRequest, "extra field")
	})
}

func TestGetPost(t *testing.T) {
	t.Run("TC-PST-062 gets a post in the documented shape", func(t *testing.T) {
		p := createPost(t, alice, "Shape check")
		r := getPostCall(t, bob, p.ID).want(t, http.StatusOK, "get the post")
		exactFields(t, r, "id", "authorId", "text", "likeCount", "createdAt")
		got := decodeStrict[post](t, r)
		if got.ID != p.ID || got.AuthorID != alice || got.Text != "Shape check" {
			t.Errorf("got id %q, authorId %q, text %q; want %q, %q, %q", got.ID, got.AuthorID, got.Text, p.ID, alice, "Shape check")
		}
		if got.LikeCount < 0 {
			t.Errorf("likeCount = %d, want at least 0", got.LikeCount)
		}
		checkDateTime(t, "createdAt", got.CreatedAt)
	})

	t.Run("TC-PST-063 getting a post that does not exist returns 404", func(t *testing.T) {
		r := getPostCall(t, alice, newUUID(t)).want(t, http.StatusNotFound, "unknown post")
		checkError(t, r)
	})
}

func TestDeletePost(t *testing.T) {
	t.Run("TC-PST-014 the author deletes their own post", func(t *testing.T) {
		p := createPost(t, alice, "To be deleted")
		deletePostCall(t, alice, p.ID).want(t, http.StatusNoContent, "author deletes")
	})

	t.Run("TC-PST-015 refuses to delete another user's post", func(t *testing.T) {
		p := createPost(t, alice, "Not yours")
		r := deletePostCall(t, bob, p.ID).want(t, http.StatusForbidden, "other user deletes")
		checkError(t, r)
		checkStatusLater(t, alice, p.ID, http.StatusOK)
	})

	t.Run("TC-PST-064 deleting a post that does not exist returns 404", func(t *testing.T) {
		r := deletePostCall(t, alice, newUUID(t)).want(t, http.StatusNotFound, "unknown post")
		checkError(t, r)
	})
}
