// Reporting posts and the signed moderation callback.
package api_test

import (
	"net/http"
	"reflect"
	"testing"
)

func TestReportPost(t *testing.T) {
	t.Run("TC-PST-029 reportPost of an unknown post returns 404", func(t *testing.T) {
		reportPost(t, alice, unusedID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-049 reporting a post returns a report ID", func(t *testing.T) {
		p := newPost(t, bob)
		r := reportPost(t, alice, p.ID).want(t, http.StatusAccepted)
		r.wantFields(t, "reportId")
		var rep report
		r.decode(t, &rep)
		if !uuidPattern.MatchString(rep.ReportID) {
			t.Errorf("reportId = %q, want a UUID", rep.ReportID)
		}
	})

	t.Run("TC-PST-050 a reported post stays readable until the result arrives", func(t *testing.T) {
		p := newPost(t, bob)
		newReport(t, alice, p.ID)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-051 a reported post stays on the timeline until the result arrives", func(t *testing.T) {
		p := newPost(t, bob)
		newReport(t, alice, p.ID)
		tl := getTimeline(t, alice, map[string]string{"limit": "50"}).want(t, http.StatusOK).timeline(t)
		if indexOf(tl.Items, p.ID) < 0 {
			t.Errorf("timeline does not contain the reported post %s; ids: %v", p.ID, ids(tl.Items))
		}
	})

	t.Run("TC-PST-052 returns 503 when moderation-service fails", func(t *testing.T) {
		p := newPostWithText(t, bob, "BREAK_MODERATION")
		reportPost(t, alice, p.ID).want(t, http.StatusServiceUnavailable).wantErrorBody(t)
	})
}

func TestModerationCallbackSignature(t *testing.T) {
	t.Run("TC-PST-053 accepts a correctly signed callback", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID, "result": "approved"})
		callback(t, raw, sign(raw)).want(t, http.StatusNoContent)
	})

	t.Run("TC-PST-054 refuses a callback without a signature", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID, "result": "rejected"})
		callback(t, raw, "").want(t, http.StatusUnauthorized).wantErrorBody(t)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-055 refuses a callback signed with the wrong secret", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID, "result": "rejected"})
		callback(t, raw, "sha256="+hmacHex("wrong-secret", raw)).want(t, http.StatusUnauthorized)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-056 refuses a callback whose body was changed after signing", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		signed := jsonBytes(t, body{"reportId": reportID, "result": "approved"})
		sent := jsonBytes(t, body{"reportId": reportID, "result": "rejected"})
		callback(t, sent, sign(signed)).want(t, http.StatusUnauthorized)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-057 refuses a correct HMAC sent without the sha256= prefix", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID, "result": "rejected"})
		callback(t, raw, hmacHex(secret, raw)).want(t, http.StatusUnauthorized)
	})

	t.Run("TC-PST-058 checks the signature before the body", func(t *testing.T) {
		raw := jsonBytes(t, body{"reportId": unusedID, "result": "maybe"})
		callback(t, raw, "").want(t, http.StatusUnauthorized)
	})

	t.Run("TC-PST-059 checks the signature before looking up the report", func(t *testing.T) {
		raw := jsonBytes(t, body{"reportId": unusedID, "result": "approved"})
		callback(t, raw, "sha256="+hmacHex("wrong-secret", raw)).want(t, http.StatusUnauthorized)
	})
}

func TestModerationCallbackBody(t *testing.T) {
	t.Run("TC-PST-060 refuses a signed callback without result", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID})
		callback(t, raw, sign(raw)).want(t, http.StatusBadRequest).wantErrorBody(t)
	})

	t.Run("TC-PST-061 refuses a signed callback without reportId", func(t *testing.T) {
		raw := jsonBytes(t, body{"result": "rejected"})
		callback(t, raw, sign(raw)).want(t, http.StatusBadRequest)
	})

	t.Run("TC-PST-062 refuses a signed callback with an unknown result value", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID, "result": "maybe"})
		callback(t, raw, sign(raw)).want(t, http.StatusBadRequest)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-063 refuses a signed callback with an extra field", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		raw := jsonBytes(t, body{"reportId": reportID, "result": "rejected", "reason": "spam"})
		callback(t, raw, sign(raw)).want(t, http.StatusBadRequest)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})
}

func TestModerationResultEffects(t *testing.T) {
	// rejectedPost creates a post by usr-bob, has usr-alice report it, and
	// rejects it. before runs after the post is created and before the report.
	rejectedPost := func(t *testing.T, before func(p post)) (post, string) {
		t.Helper()
		p := newPost(t, bob)
		if before != nil {
			before(p)
		}
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "rejected")
		return p, reportID
	}

	t.Run("TC-PST-064 a rejected post cannot be read", func(t *testing.T) {
		p, _ := rejectedPost(t, nil)
		getPost(t, alice, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-065 a rejected post leaves the timeline", func(t *testing.T) {
		p, _ := rejectedPost(t, nil)
		tl := getTimeline(t, alice, map[string]string{"limit": "50"}).want(t, http.StatusOK).timeline(t)
		if indexOf(tl.Items, p.ID) >= 0 {
			t.Errorf("timeline still contains the rejected post %s", p.ID)
		}
	})

	t.Run("TC-PST-066 a rejected post cannot be liked", func(t *testing.T) {
		p, _ := rejectedPost(t, nil)
		likePost(t, tina, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-067 a rejected post cannot have a like removed", func(t *testing.T) {
		p, _ := rejectedPost(t, func(p post) {
			likePost(t, tina, p.ID).want(t, http.StatusNoContent)
		})
		unlikePost(t, tina, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-068 a rejected post cannot be reported again", func(t *testing.T) {
		p, _ := rejectedPost(t, nil)
		reportPost(t, tina, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-069 a rejected post cannot be deleted by another user", func(t *testing.T) {
		p, _ := rejectedPost(t, nil)
		deletePost(t, alice, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-070 an approved post reads exactly as before", func(t *testing.T) {
		p := newPost(t, bob)
		likePost(t, tina, p.ID).want(t, http.StatusNoContent)
		before := getPost(t, alice, p.ID).want(t, http.StatusOK).post(t)
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "approved")
		after := getPost(t, alice, p.ID).want(t, http.StatusOK).post(t)
		if !reflect.DeepEqual(after, before) {
			t.Errorf("post after approval = %+v, want it unchanged: %+v", after, before)
		}
	})

	t.Run("TC-PST-071 an approved post stays on the timeline", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "approved")
		tl := getTimeline(t, alice, map[string]string{"limit": "50"}).want(t, http.StatusOK).timeline(t)
		if indexOf(tl.Items, p.ID) < 0 {
			t.Errorf("timeline does not contain the approved post %s; ids: %v", p.ID, ids(tl.Items))
		}
	})
}

func TestModerationResultRepeats(t *testing.T) {
	t.Run("TC-PST-072 repeating a rejected callback succeeds and changes nothing", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "rejected")
		sendResult(t, reportID, "rejected").want(t, http.StatusNoContent)
		getPost(t, alice, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-073 repeating an approved callback succeeds and changes nothing", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "approved")
		sendResult(t, reportID, "approved").want(t, http.StatusNoContent)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-074 a different result after approved is refused and the post stays visible", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "approved")
		sendResult(t, reportID, "rejected").want(t, http.StatusConflict).wantErrorBody(t)
		getPost(t, alice, p.ID).want(t, http.StatusOK)
	})

	t.Run("TC-PST-075 a different result after rejected is refused and the post stays hidden", func(t *testing.T) {
		p := newPost(t, bob)
		reportID := newReport(t, alice, p.ID)
		setResult(t, reportID, "rejected")
		sendResult(t, reportID, "approved").want(t, http.StatusConflict)
		getPost(t, alice, p.ID).want(t, http.StatusNotFound)
	})

	t.Run("TC-PST-076 a signed callback for an unknown report is refused", func(t *testing.T) {
		sendResult(t, unusedID, "approved").want(t, http.StatusNotFound).wantErrorBody(t)
	})
}
