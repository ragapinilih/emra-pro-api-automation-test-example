package api_test

import (
	"net/http"
	"testing"
)

// These tests share the timelines of tina and theo, so they must not run in parallel.
func TestTimeline(t *testing.T) {
	t.Run("TC-PST-032 shows own and followed posts, newest first", func(t *testing.T) {
		p1 := createPost(t, theo, "P1")
		p2 := createPost(t, tina, "P2")
		p3 := createPost(t, theo, "P3")
		wantItems(t, readTimeline(t, tina, "3", ""), p3, p2, p1)
	})

	t.Run("TC-PST-033 leaves out users who are not followed", func(t *testing.T) {
		p1 := createPost(t, tina, "P1")
		p2 := createPost(t, bob, "P2")
		page := readTimeline(t, tina, "50", "")
		if len(page.Items) == 0 || page.Items[0].ID != p1.ID {
			t.Errorf("the first item must be %+v, got %+v", p1, page.Items)
		}
		for _, item := range page.Items {
			if item.ID == p2.ID {
				t.Errorf("the timeline shows a post by %s, who is not followed", bob)
			}
		}
	})

	t.Run("TC-PST-034 accepts limit 1", func(t *testing.T) {
		createPost(t, tina, "older")
		newer := createPost(t, tina, "newer")
		page := readTimeline(t, tina, "1", "")
		wantItems(t, page, newer)
		wantNextCursor(t, page)
	})

	t.Run("TC-PST-035 accepts limit 50", func(t *testing.T) {
		createPosts(t, tina, 51)
		page := readTimeline(t, tina, "50", "")
		wantCount(t, page, 50)
		wantNextCursor(t, page)
	})

	t.Run("TC-PST-036 refuses limit 0", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline?limit=0", tina, nil, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-037 refuses limit 51", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline?limit=51", tina, nil, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-038 refuses a limit that is not a number", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline?limit=abc", tina, nil, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-039 returns 20 posts without a limit", func(t *testing.T) {
		createPosts(t, tina, 21)
		page := readTimeline(t, tina, "", "")
		wantCount(t, page, 20)
		wantNextCursor(t, page)
	})

	t.Run("TC-PST-040 keeps pages from overlapping when a post arrives", func(t *testing.T) {
		p1 := createPost(t, tina, "P1")
		p2 := createPost(t, tina, "P2")
		p3 := createPost(t, tina, "P3")
		p4 := createPost(t, tina, "P4")
		first := readTimeline(t, tina, "2", "")
		wantItems(t, first, p4, p3)
		wantNextCursor(t, first)
		createPost(t, theo, "P5")
		wantItems(t, readTimeline(t, tina, "2", first.NextCursor), p2, p1)
	})

	t.Run("TC-PST-041 leaves out nextCursor on the last page", func(t *testing.T) {
		createPost(t, theo, "At least one post")
		seen := map[string]bool{}
		cursor := ""
		for range 1000 { // stops a service that never ends its timeline
			page := readTimeline(t, theo, "50", cursor)
			for _, item := range page.Items {
				if seen[item.ID] {
					t.Fatalf("post %s appears twice", item.ID)
				}
				seen[item.ID] = true
			}
			if page.NextCursor == "" {
				return
			}
			wantCount(t, page, 50)
			cursor = page.NextCursor
		}
		t.Fatal("no last page after 1000 pages")
	})

	t.Run("TC-PST-042 refuses an unknown user", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline", missing, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-043 returns 503 when user-service fails", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline", broken, nil, http.StatusServiceUnavailable, "USER_SERVICE_UNAVAILABLE")
	})

	t.Run("TC-PST-044 refuses a request without a user", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline", noUser, nil, http.StatusUnauthorized, "UNAUTHENTICATED")
	})

	t.Run("TC-PST-051 refuses a malformed cursor", func(t *testing.T) {
		refused(t, http.MethodGet, "/timeline?cursor=not-a-cursor", tina, nil, http.StatusBadRequest, "INVALID_REQUEST")
	})

	t.Run("TC-PST-052 lets a suspended user read the timeline", func(t *testing.T) {
		page := readTimeline(t, suspended, "", "")
		if page.Items == nil {
			t.Error("items is missing or null, want an empty list")
		}
		wantItems(t, page)
	})
}

func createPosts(t *testing.T, user string, count int) {
	t.Helper()
	for range count {
		createPost(t, user, "One of many")
	}
}

func wantCount(t *testing.T, page timeline, want int) {
	t.Helper()
	if len(page.Items) != want {
		t.Errorf("got %d items, want %d", len(page.Items), want)
	}
}

func wantNextCursor(t *testing.T, page timeline) {
	t.Helper()
	if page.NextCursor == "" {
		t.Error("nextCursor is missing, want it set")
	}
}
