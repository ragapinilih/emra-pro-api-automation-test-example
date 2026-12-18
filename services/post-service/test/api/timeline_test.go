// The timeline: content, order and pagination.
package api_test

import (
	"net/http"
	"strconv"
	"testing"
)

func TestTimeline(t *testing.T) {
	t.Run("TC-PST-038 timeline shows own and followed users' posts only, newest first", func(t *testing.T) {
		a1 := newPost(t, alice)
		b1 := newPost(t, bob)
		t1 := newPost(t, tina)
		a2 := newPost(t, alice)

		r := getTimeline(t, alice, map[string]string{"limit": "50"}).want(t, http.StatusOK)
		var object map[string]any
		r.decode(t, &object)
		for key := range object {
			if key != "items" && key != "nextCursor" {
				t.Errorf("timeline has field %q, want only items and nextCursor; body: %s", key, r.raw)
			}
		}
		if _, ok := object["items"]; !ok {
			t.Errorf("timeline has no items; body: %s", r.raw)
		}
		tl := r.timeline(t)
		wantPostFields(t, r)

		ia2, ib1, ia1 := indexOf(tl.Items, a2.ID), indexOf(tl.Items, b1.ID), indexOf(tl.Items, a1.ID)
		if ia2 < 0 || ib1 < 0 || ia1 < 0 {
			t.Fatalf("timeline is missing posts: A2 at %d, B1 at %d, A1 at %d (-1 = missing); ids: %v", ia2, ib1, ia1, ids(tl.Items))
		}
		if !(ia2 < ib1 && ib1 < ia1) {
			t.Errorf("order: A2 at %d, B1 at %d, A1 at %d, want A2 before B1 before A1", ia2, ib1, ia1)
		}
		if indexOf(tl.Items, t1.ID) >= 0 {
			t.Errorf("timeline contains T1 (%s), a post by usr-tina whom usr-alice does not follow", t1.ID)
		}
		for _, p := range tl.Items {
			if p.AuthorID != alice && p.AuthorID != bob {
				t.Errorf("item %s has authorId %q, want usr-alice or usr-bob", p.ID, p.AuthorID)
			}
		}
		wantNewestFirst(t, tl.Items)
	})

	t.Run("TC-PST-039 timeline of a user who follows nobody shows only their own posts", func(t *testing.T) {
		a1 := newPost(t, alice)
		b1 := newPost(t, bob)
		tl := getTimeline(t, bob, map[string]string{"limit": "50"}).want(t, http.StatusOK).timeline(t)
		if indexOf(tl.Items, b1.ID) < 0 {
			t.Errorf("timeline does not contain B1 (%s); ids: %v", b1.ID, ids(tl.Items))
		}
		if indexOf(tl.Items, a1.ID) >= 0 {
			t.Errorf("timeline contains A1 (%s), a post by usr-alice whom usr-bob does not follow", a1.ID)
		}
		for _, p := range tl.Items {
			if p.AuthorID != bob {
				t.Errorf("item %s has authorId %q, want usr-bob", p.ID, p.AuthorID)
			}
		}
	})

	t.Run("TC-PST-040 without limit a page holds 20 posts", func(t *testing.T) {
		addPosts(t, tina, 21)
		tl := getTimeline(t, tina, nil).want(t, http.StatusOK).timeline(t)
		if len(tl.Items) != 20 {
			t.Errorf("items has %d entries, want 20", len(tl.Items))
		}
		if tl.NextCursor == nil {
			t.Error("nextCursor is absent, want present")
		}
	})

	t.Run("TC-PST-041 accepts limit 1", func(t *testing.T) {
		addPosts(t, tina, 2)
		tl := getTimeline(t, tina, map[string]string{"limit": "1"}).want(t, http.StatusOK).timeline(t)
		if len(tl.Items) != 1 {
			t.Errorf("items has %d entries, want 1", len(tl.Items))
		}
		if tl.NextCursor == nil {
			t.Error("nextCursor is absent, want present")
		}
	})

	t.Run("TC-PST-042 accepts limit 50", func(t *testing.T) {
		addPosts(t, tina, 51)
		tl := getTimeline(t, tina, map[string]string{"limit": "50"}).want(t, http.StatusOK).timeline(t)
		if len(tl.Items) != 50 {
			t.Errorf("items has %d entries, want 50", len(tl.Items))
		}
		if tl.NextCursor == nil {
			t.Error("nextCursor is absent, want present")
		}
	})

	t.Run("TC-PST-043 refuses limit 0", func(t *testing.T) {
		getTimeline(t, tina, map[string]string{"limit": "0"}).want(t, http.StatusBadRequest).wantErrorBody(t)
	})

	t.Run("TC-PST-044 refuses limit 51", func(t *testing.T) {
		getTimeline(t, tina, map[string]string{"limit": "51"}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-045 refuses a limit that is not an integer", func(t *testing.T) {
		getTimeline(t, tina, map[string]string{"limit": "abc"}).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-046 pages do not overlap when a new post arrives between requests", func(t *testing.T) {
		addPosts(t, tina, 5)
		first := getTimeline(t, tina, map[string]string{"limit": "2"}).want(t, http.StatusOK).timeline(t)
		if first.NextCursor == nil || len(first.Items) == 0 {
			t.Fatalf("first page has %d items and nextCursor %v, want items and a cursor", len(first.Items), first.NextCursor)
		}
		n := newPost(t, theo)

		second := getTimeline(t, tina, map[string]string{"limit": "2", "cursor": *first.NextCursor}).want(t, http.StatusOK).timeline(t)
		for _, p := range second.Items {
			if indexOf(first.Items, p.ID) >= 0 {
				t.Errorf("post %s is on both pages; first: %v, second: %v", p.ID, ids(first.Items), ids(second.Items))
			}
		}
		if indexOf(second.Items, n.ID) >= 0 {
			t.Errorf("second page contains the new post N (%s); second: %v", n.ID, ids(second.Items))
		}
		if len(second.Items) > 0 {
			lastOfFirst := parseTime(t, first.Items[len(first.Items)-1].CreatedAt)
			firstOfSecond := parseTime(t, second.Items[0].CreatedAt)
			if firstOfSecond.After(lastOfFirst) {
				t.Errorf("second page starts at %s, later than the end of the first page %s", firstOfSecond, lastOfFirst)
			}
		}
	})

	t.Run("TC-PST-047 following nextCursor to the end visits every post once and the last page has no cursor", func(t *testing.T) {
		addPosts(t, tina, 5)
		// K: the number of posts on usr-tina's timeline now, counted with the largest pages.
		k := 0
		cursor := ""
		for {
			page := getTimeline(t, tina, map[string]string{"limit": "50", "cursor": cursor}).want(t, http.StatusOK).timeline(t)
			k += len(page.Items)
			if page.NextCursor == nil {
				break
			}
			cursor = *page.NextCursor
		}

		seen := map[string]bool{}
		total := 0
		cursor = ""
		for {
			page := getTimeline(t, tina, map[string]string{"limit": "2", "cursor": cursor}).want(t, http.StatusOK).timeline(t)
			for _, p := range page.Items {
				if seen[p.ID] {
					t.Errorf("post %s was returned twice", p.ID)
				}
				seen[p.ID] = true
			}
			total += len(page.Items)
			if page.NextCursor == nil {
				break
			}
			if total > k {
				t.Fatalf("returned %d posts so far and nextCursor is still present, want %d posts in all", total, k)
			}
			cursor = *page.NextCursor
		}
		if total != k {
			t.Errorf("over all pages %d posts were returned, want K = %d", total, k)
		}
	})

	t.Run("TC-PST-048 returns 503 when user-service fails while reading the timeline", func(t *testing.T) {
		getTimeline(t, broken, nil).want(t, http.StatusServiceUnavailable).wantErrorBody(t)
	})
}

// addPosts creates n posts by user, so the timeline has at least n posts.
func addPosts(t *testing.T, user string, n int) {
	t.Helper()
	for i := range n {
		newPostWithText(t, user, unique("timeline post "+strconv.Itoa(i)))
	}
}

// wantPostFields checks that every timeline item has exactly the Post fields.
func wantPostFields(t *testing.T, r response) {
	t.Helper()
	var raw struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	r.decode(t, &raw)
	want := map[string]bool{"id": true, "authorId": true, "text": true, "likeCount": true, "createdAt": true}
	for i, item := range raw.Items {
		if len(item) != len(want) {
			t.Errorf("item %d has fields %v, want exactly id, authorId, text, likeCount and createdAt", i, item)
			continue
		}
		for key := range item {
			if !want[key] {
				t.Errorf("item %d has field %q, want exactly id, authorId, text, likeCount and createdAt", i, key)
			}
		}
	}
}

// wantNewestFirst checks that createdAt never increases down the list.
func wantNewestFirst(t *testing.T, items []post) {
	t.Helper()
	for i := 1; i < len(items); i++ {
		prev, cur := parseTime(t, items[i-1].CreatedAt), parseTime(t, items[i].CreatedAt)
		if cur.After(prev) {
			t.Errorf("item %d (%s) is newer than item %d (%s)", i, cur, i-1, prev)
		}
	}
}
