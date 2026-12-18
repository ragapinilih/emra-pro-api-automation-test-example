// Requests without X-User-Id (PST-R09).
package api_test

import (
	"net/http"
	"testing"
)

func TestMissingUser(t *testing.T) {
	t.Run("TC-PST-017 createPost without X-User-Id is refused", func(t *testing.T) {
		createPost(t, noUser, body{"text": "Hello"}).want(t, http.StatusUnauthorized).wantErrorBody(t)
	})

	t.Run("TC-PST-018 getPost without X-User-Id is refused", func(t *testing.T) {
		p := newPost(t, bob)
		getPost(t, noUser, p.ID).want(t, http.StatusUnauthorized)
	})

	t.Run("TC-PST-019 deletePost without X-User-Id is refused and the post remains", func(t *testing.T) {
		p := newPost(t, bob)
		deletePost(t, noUser, p.ID).want(t, http.StatusUnauthorized)
		getPost(t, bob, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-020 likePost without X-User-Id is refused", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, noUser, p.ID).want(t, http.StatusUnauthorized)
		got := getPost(t, bob, p.ID).want(t, http.StatusOK).post(t)
		if got.LikeCount != 0 {
			t.Errorf("likeCount = %d, want 0", got.LikeCount)
		}
	})

	t.Run("TC-PST-021 unlikePost without X-User-Id is refused", func(t *testing.T) {
		p := newPost(t, bob)
		unlikePost(t, noUser, p.ID).want(t, http.StatusUnauthorized)
	})

	t.Run("TC-PST-022 reportPost without X-User-Id is refused", func(t *testing.T) {
		p := newPost(t, bob)
		reportPost(t, noUser, p.ID).want(t, http.StatusUnauthorized)
	})

	t.Run("TC-PST-023 getTimeline without X-User-Id is refused", func(t *testing.T) {
		getTimeline(t, noUser, nil).want(t, http.StatusUnauthorized)
	})
}
