// Liking and unliking posts.
package api_test

import (
	"net/http"
	"testing"
)

func TestLikes(t *testing.T) {
	t.Run("TC-PST-027 likePost of an unknown post returns 404", func(t *testing.T) {
		likePost(t, alice, unusedID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-028 unlikePost of an unknown post returns 404", func(t *testing.T) {
		unlikePost(t, alice, unusedID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-033 liking a post adds one like", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, alice, p.ID).want(t, http.StatusNoContent)
		wantLikeCount(t, p.ID, 1)
	})

	t.Run("TC-PST-034 liking the same post again succeeds and changes nothing", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, alice, p.ID).want(t, http.StatusNoContent)
		likePost(t, alice, p.ID).want(t, http.StatusNoContent)
		wantLikeCount(t, p.ID, 1)
	})

	t.Run("TC-PST-035 likes from two users count separately", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, alice, p.ID).want(t, http.StatusNoContent)
		likePost(t, tina, p.ID).want(t, http.StatusNoContent)
		wantLikeCount(t, p.ID, 2)
	})

	t.Run("TC-PST-036 removing a like takes it away", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, alice, p.ID).want(t, http.StatusNoContent)
		unlikePost(t, alice, p.ID).want(t, http.StatusNoContent)
		wantLikeCount(t, p.ID, 0)
	})

	t.Run("TC-PST-037 removing a like that is not there succeeds and changes nothing", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, tina, p.ID).want(t, http.StatusNoContent)
		unlikePost(t, alice, p.ID).want(t, http.StatusNoContent)
		wantLikeCount(t, p.ID, 1)
	})
}
