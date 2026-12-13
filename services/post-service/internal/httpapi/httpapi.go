// Package httpapi exposes post-service over HTTP, as described in docs/openapi.yaml.
package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"emra_pro/services/post-service/internal/posts"
)

const maxBodyBytes = 64 << 10

var (
	errNoUser = errors.New("the X-User-Id header is required")
	errBody   = errors.New(`body must be a JSON object with only a "text" string`)
	errCursor = errors.New("invalid cursor")
)

type api struct{ service *posts.Service }

// New returns the HTTP handler. /healthz is for the platform and needs no user.
func New(service *posts.Service) http.Handler {
	a := &api{service: service}

	routes := http.NewServeMux()
	routes.HandleFunc("POST /posts", a.createPost)
	routes.HandleFunc("GET /posts/{id}", a.getPost)
	routes.HandleFunc("DELETE /posts/{id}", a.deletePost)
	routes.HandleFunc("PUT /posts/{id}/like", a.likePost)
	routes.HandleFunc("DELETE /posts/{id}/like", a.unlikePost)
	routes.HandleFunc("GET /timeline", a.timeline)

	root := http.NewServeMux()
	root.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	root.Handle("/", requireUser(routes))
	return root
}

func requireUser(next http.Handler) http.Handler { // PST-R09
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userID(r) == "" {
			writeError(w, r, errNoUser)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func userID(r *http.Request) string { return r.Header.Get("X-User-Id") }

func (a *api) createPost(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text *string `json:"text"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || body.Text == nil || dec.Decode(new(any)) != io.EOF {
		writeError(w, r, errBody)
		return
	}
	post, err := a.service.Create(r.Context(), userID(r), *body.Text)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, post)
}

func (a *api) getPost(w http.ResponseWriter, r *http.Request) {
	post, err := a.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, post)
}

func (a *api) deletePost(w http.ResponseWriter, r *http.Request) {
	noContent(w, r, a.service.Delete(r.Context(), userID(r), r.PathValue("id")))
}

func (a *api) likePost(w http.ResponseWriter, r *http.Request) {
	noContent(w, r, a.service.Like(r.Context(), userID(r), r.PathValue("id")))
}

func (a *api) unlikePost(w http.ResponseWriter, r *http.Request) {
	noContent(w, r, a.service.Unlike(r.Context(), userID(r), r.PathValue("id")))
}

func (a *api) timeline(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit, before := posts.DefaultLimit, int64(math.MaxInt64)
	if query.Has("limit") {
		n, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			writeError(w, r, posts.ErrInvalidLimit)
			return
		}
		limit = n
	}
	if query.Has("cursor") {
		n, err := decodeCursor(query.Get("cursor"))
		if err != nil {
			writeError(w, r, errCursor)
			return
		}
		before = n
	}

	items, more, err := a.service.Timeline(r.Context(), userID(r), before, limit)
	if err != nil {
		writeError(w, r, err)
		return
	}
	page := struct {
		Items      []posts.Post `json:"items"`
		NextCursor string       `json:"nextCursor,omitempty"`
	}{Items: items}
	if more {
		page.NextCursor = encodeCursor(items[len(items)-1].Seq)
	}
	writeJSON(w, http.StatusOK, page)
}

func encodeCursor(seq int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(seq, 10)))
}

func decodeCursor(cursor string) (int64, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(string(raw), 10, 64)
}

func noContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL", "internal error"
	is := func(targets ...error) bool {
		for _, target := range targets {
			if errors.Is(err, target) {
				message = target.Error()
				return true
			}
		}
		return false
	}
	switch {
	case is(errBody, errCursor, posts.ErrInvalidText, posts.ErrInvalidLimit):
		status, code = http.StatusBadRequest, "INVALID_REQUEST"
	case is(errNoUser, posts.ErrUnknownUser):
		status, code = http.StatusUnauthorized, "UNAUTHENTICATED"
	case is(posts.ErrSuspended, posts.ErrNotAuthor):
		status, code = http.StatusForbidden, "FORBIDDEN"
	case is(posts.ErrNotFound):
		status, code = http.StatusNotFound, "NOT_FOUND"
	case is(posts.ErrUsersUnavailable):
		status, code = http.StatusServiceUnavailable, "USER_SERVICE_UNAVAILABLE"
	}
	if status >= 500 {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	}
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}
