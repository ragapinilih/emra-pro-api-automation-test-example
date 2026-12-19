// likePost and unlikePost.
package api_test

import (
	"net/http"
	"testing"
)

func TestLikes(t *testing.T) {
	t.Run("TC-PST-016 likes a post", func(t *testing.T) {
		p := createPost(t, alice, "Like me")
		likeCall(t, bob, p.ID).want(t, http.StatusNoContent, "like")
	})

	t.Run("TC-PST-017 liking an already liked post changes nothing", func(t *testing.T) {
		p := createPost(t, alice, "Like me twice")
		likeCall(t, bob, p.ID).want(t, http.StatusNoContent, "given: first like")
		before := readPost(t, bob, p.ID).LikeCount
		likeCall(t, bob, p.ID).want(t, http.StatusNoContent, "second like")
		if after := readPost(t, bob, p.ID).LikeCount; after != before {
			t.Errorf("likeCount after the second like = %d, want %d (unchanged)", after, before)
		}
	})

	t.Run("TC-PST-018 removes a like", func(t *testing.T) {
		p := createPost(t, alice, "Unlike me")
		likeCall(t, bob, p.ID).want(t, http.StatusNoContent, "given: like")
		unlikeCall(t, bob, p.ID).want(t, http.StatusNoContent, "unlike")
	})

	t.Run("TC-PST-019 removing a like that is not there changes nothing", func(t *testing.T) {
		p := createPost(t, alice, "Never liked")
		before := readPost(t, bob, p.ID).LikeCount
		unlikeCall(t, bob, p.ID).want(t, http.StatusNoContent, "unlike without a like")
		if after := readPost(t, bob, p.ID).LikeCount; after != before {
			t.Errorf("likeCount after unliking = %d, want %d (unchanged)", after, before)
		}
	})

	t.Run("TC-PST-065 liking a post that does not exist returns 404", func(t *testing.T) {
		likeCall(t, alice, newUUID(t)).want(t, http.StatusNotFound, "like an unknown post")
	})

	t.Run("TC-PST-066 removing a like from a post that does not exist returns 404", func(t *testing.T) {
		unlikeCall(t, alice, newUUID(t)).want(t, http.StatusNotFound, "unlike an unknown post")
	})
}
