// Creating, reading and deleting posts.
package api_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestCreatePost(t *testing.T) {
	t.Run("TC-PST-001 creates a post with valid text and returns the full Post", func(t *testing.T) {
		r := createPost(t, alice, body{"text": "Hello world"}).want(t, http.StatusCreated)
		r.wantFields(t, "id", "authorId", "text", "likeCount", "createdAt")
		p := r.post(t)
		if !uuidPattern.MatchString(p.ID) {
			t.Errorf("id = %q, want a UUID", p.ID)
		}
		if p.AuthorID != alice {
			t.Errorf("authorId = %q, want %q", p.AuthorID, alice)
		}
		if p.Text != "Hello world" {
			t.Errorf("text = %q, want %q", p.Text, "Hello world")
		}
		if p.LikeCount != 0 {
			t.Errorf("likeCount = %d, want 0", p.LikeCount)
		}
		parseTime(t, p.CreatedAt)
	})

	t.Run("TC-PST-002 accepts text of 1 character", func(t *testing.T) {
		p := createPost(t, alice, body{"text": "a"}).want(t, http.StatusCreated).post(t)
		if p.Text != "a" {
			t.Errorf("text = %q, want %q", p.Text, "a")
		}
	})

	t.Run("TC-PST-003 accepts text of exactly 280 characters", func(t *testing.T) {
		text := strings.Repeat("a", 280)
		p := createPost(t, alice, body{"text": text}).want(t, http.StatusCreated).post(t)
		if p.Text != text {
			t.Errorf("text = %q, want \"a\" repeated 280 times", p.Text)
		}
	})

	t.Run("TC-PST-004 refuses text of 281 characters", func(t *testing.T) {
		createPost(t, alice, body{"text": strings.Repeat("a", 281)}).want(t, http.StatusBadRequest).wantErrorBody(t)
	})

	t.Run("TC-PST-005 refuses empty text", func(t *testing.T) {
		createPost(t, alice, body{"text": ""}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-006 counts length after trimming and returns the trimmed text", func(t *testing.T) {
		text := strings.Repeat("a", 280)
		p := createPost(t, alice, body{"text": "   " + text + "   "}).want(t, http.StatusCreated).post(t)
		if p.Text != text {
			t.Errorf("text = %q, want \"a\" repeated 280 times with no surrounding spaces", p.Text)
		}
	})

	t.Run("TC-PST-007 trims whitespace around short text in the stored post", func(t *testing.T) {
		p := createPost(t, alice, body{"text": "  hi \n"}).want(t, http.StatusCreated).post(t)
		if p.Text != "hi" {
			t.Errorf("text = %q, want %q", p.Text, "hi")
		}
		stored := getPost(t, alice, p.ID).want(t, http.StatusOK).post(t)
		if stored.Text != "hi" {
			t.Errorf("getPost text = %q, want %q", stored.Text, "hi")
		}
	})

	t.Run("TC-PST-008 counts an emoji as one character", func(t *testing.T) {
		text := strings.Repeat("\U0001F600", 280)
		p := createPost(t, alice, body{"text": text}).want(t, http.StatusCreated).post(t)
		if p.Text != text {
			t.Errorf("text = %q, want U+1F600 repeated 280 times", p.Text)
		}
	})

	t.Run("TC-PST-009 refuses 281 emoji", func(t *testing.T) {
		createPost(t, alice, body{"text": strings.Repeat("\U0001F600", 281)}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-010 refuses text containing the NUL character", func(t *testing.T) {
		createPost(t, alice, body{"text": "a\u0000b"}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-011 refuses text that is only whitespace", func(t *testing.T) {
		createPost(t, alice, body{"text": "   \t\n"}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-012 refuses a body without text", func(t *testing.T) {
		createPost(t, alice, body{}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-013 refuses a body with an extra field", func(t *testing.T) {
		createPost(t, alice, body{"text": "Hello", "authorId": bob}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-014 refuses a post from a suspended user", func(t *testing.T) {
		createPost(t, suspended, body{"text": "Hello"}).want(t, http.StatusForbidden).wantErrorBody(t)
	})

	t.Run("TC-PST-015 refuses a post from a user unknown to user-service", func(t *testing.T) {
		createPost(t, missing, body{"text": "Hello"}).want(t, http.StatusUnauthorized).wantErrorBody(t)
	})

	t.Run("TC-PST-016 returns 503 when user-service fails while creating a post", func(t *testing.T) {
		createPost(t, broken, body{"text": "Hello"}).want(t, http.StatusServiceUnavailable).wantErrorBody(t)
	})
}

func TestGetPost(t *testing.T) {
	t.Run("TC-PST-024 returns an existing post to another user", func(t *testing.T) {
		created := newPostWithText(t, bob, "From bob")
		r := getPost(t, alice, created.ID).want(t, http.StatusOK)
		r.wantFields(t, "id", "authorId", "text", "likeCount", "createdAt")
		p := r.post(t)
		if p.ID != created.ID {
			t.Errorf("id = %q, want %q", p.ID, created.ID)
		}
		if p.AuthorID != bob {
			t.Errorf("authorId = %q, want %q", p.AuthorID, bob)
		}
		if p.Text != "From bob" {
			t.Errorf("text = %q, want %q", p.Text, "From bob")
		}
	})

	t.Run("TC-PST-025 getPost of an unknown post returns 404", func(t *testing.T) {
		getPost(t, alice, unusedID).want(t, http.StatusNotFound).wantErrorBody(t)
	})
}

func TestDeletePost(t *testing.T) {
	t.Run("TC-PST-026 deletePost of an unknown post returns 404", func(t *testing.T) {
		deletePost(t, alice, unusedID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-030 the author deletes their post, which is then gone", func(t *testing.T) {
		p := newPost(t, bob)
		deletePost(t, bob, p.ID).want(t, http.StatusNoContent)
		getPost(t, bob, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-031 another user cannot delete the post", func(t *testing.T) {
		p := newPost(t, bob)
		deletePost(t, alice, p.ID).want(t, http.StatusForbidden).wantErrorBody(t)
		getPost(t, bob, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-032 deleting an already deleted post returns 404", func(t *testing.T) {
		p := newPost(t, bob)
		deletePost(t, bob, p.ID).want(t, http.StatusNoContent)
		deletePost(t, bob, p.ID).want(t, http.StatusNotFound)
	})
}
