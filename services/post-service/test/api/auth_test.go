// PST-R09: every operation needs X-User-Id, except the signed callback.
package api_test

import (
	"net/http"
	"testing"
)

func TestUserHeader(t *testing.T) {
	t.Run("TC-PST-032 createPost without X-User-Id returns 401", func(t *testing.T) {
		createPostCall(t, noUser, body{"text": "Hello"}).want(t, http.StatusUnauthorized, "no X-User-Id")
	})

	t.Run("TC-PST-033 getPost without X-User-Id returns 401", func(t *testing.T) {
		p := createPost(t, alice, "header check")
		r := getPostCall(t, noUser, p.ID).want(t, http.StatusUnauthorized, "no X-User-Id")
		checkError(t, r)
	})

	t.Run("TC-PST-034 deletePost without X-User-Id returns 401", func(t *testing.T) {
		p := createPost(t, alice, "header check")
		deletePostCall(t, noUser, p.ID).want(t, http.StatusUnauthorized, "no X-User-Id")
		checkStatusLater(t, alice, p.ID, http.StatusOK)
	})

	t.Run("TC-PST-035 likePost without X-User-Id returns 401", func(t *testing.T) {
		p := createPost(t, alice, "header check")
		r := likeCall(t, noUser, p.ID).want(t, http.StatusUnauthorized, "no X-User-Id")
		checkError(t, r)
	})

	t.Run("TC-PST-036 unlikePost without X-User-Id returns 401", func(t *testing.T) {
		p := createPost(t, alice, "header check")
		r := unlikeCall(t, noUser, p.ID).want(t, http.StatusUnauthorized, "no X-User-Id")
		checkError(t, r)
	})

	t.Run("TC-PST-037 reportPost without X-User-Id returns 401", func(t *testing.T) {
		p := createPost(t, alice, "header check")
		r := reportCall(t, noUser, p.ID).want(t, http.StatusUnauthorized, "no X-User-Id")
		checkError(t, r)
	})

	t.Run("TC-PST-038 getTimeline without X-User-Id returns 401", func(t *testing.T) {
		timelineCall(t, noUser, nil).want(t, http.StatusUnauthorized, "no X-User-Id")
	})

	t.Run("TC-PST-039 the signed callback needs no X-User-Id", func(t *testing.T) {
		p := createPost(t, alice, "header check")
		reportID := reportPost(t, bob, p.ID)
		signedCallback(t, body{"reportId": reportID, "result": "approved"}).
			want(t, http.StatusNoContent, "signed callback without X-User-Id")
	})
}
