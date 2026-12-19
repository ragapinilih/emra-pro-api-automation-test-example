package api_test

import (
	"net/http"
	"testing"
)

func TestLikePost(t *testing.T) {
	t.Run("TC-PST-023 adds a like", func(t *testing.T) {
		p := createPost(t, bob, "Like me")
		like(t, alice, p.ID)
		wantLikes(t, p.ID, 1)
	})

	t.Run("TC-PST-024 counts a repeated like once", func(t *testing.T) {
		p := createPost(t, bob, "Like me twice")
		like(t, alice, p.ID)
		like(t, alice, p.ID)
		wantLikes(t, p.ID, 1)
	})

	t.Run("TC-PST-025 counts likes by different users separately", func(t *testing.T) {
		p := createPost(t, bob, "Popular")
		like(t, alice, p.ID)
		like(t, tina, p.ID)
		wantLikes(t, p.ID, 2)
	})

	t.Run("TC-PST-026 returns 404 for an unknown post", func(t *testing.T) {
		refused(t, http.MethodPut, "/posts/"+unknownPostID+"/like", alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-027 refuses a request without a user", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		refused(t, http.MethodPut, "/posts/"+p.ID+"/like", noUser, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
		wantLikes(t, p.ID, 0)
	})

	t.Run("TC-PST-046 lets an unknown user like a post", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		like(t, missing, p.ID)
		wantLikes(t, p.ID, 1)
	})

	t.Run("TC-PST-049 returns 404 for a malformed ID", func(t *testing.T) {
		refused(t, http.MethodPut, "/posts/"+malformedPostID+"/like", alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-053 lets a suspended user like a post", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		like(t, suspended, p.ID)
		wantLikes(t, p.ID, 1)
	})

	t.Run("TC-PST-055 lets users like their own post", func(t *testing.T) {
		p := createPost(t, bob, "I like this")
		like(t, bob, p.ID)
		wantLikes(t, p.ID, 1)
	})
}

func TestUnlikePost(t *testing.T) {
	t.Run("TC-PST-028 removes the user's like", func(t *testing.T) {
		p := createPost(t, bob, "Like and unlike")
		like(t, alice, p.ID)
		call(t, http.MethodDelete, "/posts/"+p.ID+"/like", alice, nil, http.StatusNoContent, nil)
		wantLikes(t, p.ID, 0)
	})

	t.Run("TC-PST-029 changes nothing when there is no like", func(t *testing.T) {
		p := createPost(t, bob, "Liked by Tina only")
		like(t, tina, p.ID)
		call(t, http.MethodDelete, "/posts/"+p.ID+"/like", alice, nil, http.StatusNoContent, nil)
		wantLikes(t, p.ID, 1)
	})

	t.Run("TC-PST-030 returns 404 for an unknown post", func(t *testing.T) {
		refused(t, http.MethodDelete, "/posts/"+unknownPostID+"/like", alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-031 refuses a request without a user", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		like(t, alice, p.ID)
		refused(t, http.MethodDelete, "/posts/"+p.ID+"/like", noUser, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
		wantLikes(t, p.ID, 1)
	})

	t.Run("TC-PST-050 returns 404 for a malformed ID", func(t *testing.T) {
		refused(t, http.MethodDelete, "/posts/"+malformedPostID+"/like", alice, nil, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("TC-PST-054 lets a suspended user remove their like", func(t *testing.T) {
		p := createPost(t, bob, "Hello")
		like(t, suspended, p.ID)
		call(t, http.MethodDelete, "/posts/"+p.ID+"/like", suspended, nil, http.StatusNoContent, nil)
		wantLikes(t, p.ID, 0)
	})
}
