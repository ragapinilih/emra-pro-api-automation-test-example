// getTimeline.
package api_test

import (
	"net/http"
	"slices"
	"testing"
)

func TestTimeline(t *testing.T) {
	t.Run("TC-PST-020 holds own and followed posts, not others", func(t *testing.T) {
		a := createPost(t, alice, "alice post")
		b := createPost(t, bob, "bob post")
		other := createPost(t, tina, "tina post")
		tl := readTimeline(t, alice, limit(50))
		checkContains(t, tl, a.ID)
		checkContains(t, tl, b.ID)
		checkNotContains(t, tl, other.ID)
		for _, p := range tl.Items {
			if p.AuthorID != alice && p.AuthorID != bob {
				t.Errorf("post %s has authorId %q, want %q or %q", p.ID, p.AuthorID, alice, bob)
			}
		}
	})

	t.Run("TC-PST-021 lists posts newest first", func(t *testing.T) {
		a1 := createPost(t, alice, "first")
		b1 := createPost(t, bob, "second")
		a2 := createPost(t, alice, "third")
		tl := readTimeline(t, alice, limit(50))
		got := ids(tl.Items)
		i2, ib, i1 := slices.Index(got, a2.ID), slices.Index(got, b1.ID), slices.Index(got, a1.ID)
		if i2 < 0 || ib < 0 || i1 < 0 || !(i2 < ib && ib < i1) {
			t.Errorf("want %s, %s, %s in that order; got ids %v", a2.ID, b1.ID, a1.ID, got)
		}
		for i := 1; i < len(tl.Items); i++ {
			prev, cur := parseTime(t, tl.Items[i-1].CreatedAt), parseTime(t, tl.Items[i].CreatedAt)
			if cur.After(prev) {
				t.Errorf("item %d createdAt %s is later than item %d createdAt %s", i, tl.Items[i].CreatedAt, i-1, tl.Items[i-1].CreatedAt)
			}
		}
	})

	t.Run("TC-PST-022 following is one way", func(t *testing.T) {
		a := createPost(t, alice, "bob should not see this")
		tl := readTimeline(t, bob, limit(50))
		checkNotContains(t, tl, a.ID)
		for _, p := range tl.Items {
			if p.AuthorID != bob {
				t.Errorf("post %s has authorId %q, want %q", p.ID, p.AuthorID, bob)
			}
		}
	})

	t.Run("TC-PST-023 refuses limit 0", func(t *testing.T) {
		r := timelineCall(t, alice, limit(0)).want(t, http.StatusBadRequest, "limit 0")
		checkError(t, r)
	})

	t.Run("TC-PST-024 accepts limit 1", func(t *testing.T) {
		createPost(t, alice, "limit one A")
		createPost(t, alice, "limit one B")
		tl := readTimeline(t, alice, limit(1))
		if len(tl.Items) != 1 {
			t.Errorf("items has %d posts, want exactly 1", len(tl.Items))
		}
		if tl.NextCursor == nil {
			t.Errorf("nextCursor is absent, want it present")
		}
	})

	t.Run("TC-PST-025 accepts limit 50", func(t *testing.T) {
		ensureTimelineHas(t, alice, 51)
		tl := readTimeline(t, alice, limit(50))
		if len(tl.Items) != 50 {
			t.Errorf("items has %d posts, want exactly 50", len(tl.Items))
		}
	})

	t.Run("TC-PST-026 refuses limit 51", func(t *testing.T) {
		timelineCall(t, alice, limit(51)).want(t, http.StatusBadRequest, "limit 51")
	})

	t.Run("TC-PST-027 returns 20 posts when no limit is given", func(t *testing.T) {
		ensureTimelineHas(t, alice, 21)
		tl := readTimeline(t, alice, nil)
		if len(tl.Items) != 20 {
			t.Errorf("items has %d posts, want exactly 20", len(tl.Items))
		}
		if tl.NextCursor == nil {
			t.Errorf("nextCursor is absent, want it present")
		}
	})

	t.Run("TC-PST-028 the next page continues where the first ended", func(t *testing.T) {
		ensureTimelineHas(t, alice, 4)
		first := readTimeline(t, alice, limit(2))
		if first.NextCursor == nil {
			t.Fatalf("given: page 1 has no nextCursor; got ids %v", ids(first.Items))
		}
		second := readTimeline(t, alice, page(2, *first.NextCursor))
		if len(second.Items) != 2 {
			t.Errorf("items has %d posts, want exactly 2", len(second.Items))
		}
		checkNoOverlap(t, first, second)
		if len(first.Items) > 0 {
			last := parseTime(t, first.Items[len(first.Items)-1].CreatedAt)
			for _, p := range second.Items {
				if parseTime(t, p.CreatedAt).After(last) {
					t.Errorf("post %s (createdAt %s) is newer than the last post of page 1 (%s)", p.ID, p.CreatedAt, last.Format("2006-01-02T15:04:05.999999999Z07:00"))
				}
			}
		}
	})

	t.Run("TC-PST-029 pages do not overlap when a new post arrives", func(t *testing.T) {
		ensureTimelineHas(t, alice, 4)
		first := readTimeline(t, alice, limit(2))
		if first.NextCursor == nil {
			t.Fatalf("given: page 1 has no nextCursor; got ids %v", ids(first.Items))
		}
		n := createPost(t, alice, "arrives between pages")
		second := readTimeline(t, alice, page(2, *first.NextCursor))
		checkNoOverlap(t, first, second)
		checkNotContains(t, second, n.ID)
	})

	t.Run("TC-PST-031 returns 503 when user-service fails", func(t *testing.T) {
		timelineCall(t, broken, nil).want(t, http.StatusServiceUnavailable, "user-service fails")
	})

	t.Run("TC-PST-072 the last page has no nextCursor", func(t *testing.T) {
		// Given: theo has at least 1 post, whatever is already there.
		createPost(t, theo, "theo's post")

		// Given: walk theo's timeline with limit 50 until a page has no
		// nextCursor. C is the cursor that led to that final page.
		// maxPages only stops a cursor that never ends.
		const maxPages = 10000
		var cursor *string
		earlier := map[string]bool{}
		query := limit(50)
		for pages := 1; ; pages++ {
			tl := readTimeline(t, theo, query)
			if tl.NextCursor == nil {
				break
			}
			if pages == maxPages {
				t.Fatalf("given: theo's timeline still has a nextCursor after %d pages", maxPages)
			}
			for _, p := range tl.Items {
				earlier[p.ID] = true
			}
			cursor = tl.NextCursor
			query = page(50, *cursor)
		}

		// Request: the final page again, with C (or no cursor if there is no C).
		request := limit(50)
		if cursor != nil {
			request = page(50, *cursor)
		}
		tl := readTimeline(t, theo, request)
		if tl.NextCursor != nil {
			t.Errorf("nextCursor = %q, want it absent on the final page", *tl.NextCursor)
		}
		for _, p := range tl.Items {
			if earlier[p.ID] {
				t.Errorf("post %s on the final page already appeared on an earlier page", p.ID)
			}
		}
	})
}
