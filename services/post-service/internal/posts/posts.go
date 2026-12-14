// Package posts holds the business rules of post-service.
// Rule IDs (PST-Rxx) refer to docs/requirements.md.
package posts

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxTextLength = 280
	DefaultLimit  = 20
	MaxLimit      = 50
)

var (
	ErrInvalidText      = errors.New("text must have 1 to 280 characters")
	ErrInvalidLimit     = errors.New("limit must be from 1 to 50")
	ErrUnknownUser      = errors.New("unknown user")
	ErrSuspended        = errors.New("suspended users cannot post")
	ErrNotAuthor        = errors.New("only the author can delete a post")
	ErrNotFound         = errors.New("post not found")
	ErrUsersUnavailable = errors.New("user-service is unavailable")

	ErrModerationUnavailable = errors.New("moderation-service is unavailable")
	ErrReportNotFound        = errors.New("report not found")
	ErrInvalidResult         = errors.New("result must be approved or rejected")
	ErrResultIsFinal         = errors.New("the report already has a different result")
)

type Post struct {
	Seq       int64     `json:"-"`
	ID        string    `json:"id"`
	AuthorID  string    `json:"authorId"`
	Text      string    `json:"text"`
	LikeCount int       `json:"likeCount"`
	CreatedAt time.Time `json:"createdAt"`
}

type Store interface {
	Create(ctx context.Context, authorID, text string) (Post, error)
	Get(ctx context.Context, id string) (Post, error)
	Delete(ctx context.Context, id string) error
	Like(ctx context.Context, postID, userID string) error
	Unlike(ctx context.Context, postID, userID string) error
	CreateReport(ctx context.Context, postID string) (reportID string, err error)
	DeleteReport(ctx context.Context, reportID string) error
	// SetResult saves the first result of a report, and hides the post if it
	// is Rejected. It returns the saved result, which may be an earlier one.
	SetResult(ctx context.Context, reportID string, result Result) (Result, error)
	// Timeline returns posts with Seq below before, newest first.
	Timeline(ctx context.Context, authorIDs []string, before int64, limit int) ([]Post, error)
}

// Users is the part of user-service this service depends on.
type Users interface {
	IsActive(ctx context.Context, userID string) (bool, error)
	Following(ctx context.Context, userID string) ([]string, error)
}

// Moderation asks moderation-service to check a post. The result comes later,
// through HandleResult.
type Moderation interface {
	RequestCheck(ctx context.Context, reportID, text string) error
}

type Result string

const (
	Approved Result = "approved"
	Rejected Result = "rejected"
)

type Service struct {
	store      Store
	users      Users
	moderation Moderation
}

func NewService(store Store, users Users, moderation Moderation) *Service {
	return &Service{store: store, users: users, moderation: moderation}
}

func (s *Service) Create(ctx context.Context, userID, text string) (Post, error) {
	text, err := cleanText(text)
	if err != nil {
		return Post{}, err
	}
	// PST-R03, PST-R08: check the author before storing anything.
	active, err := s.users.IsActive(ctx, userID)
	if err != nil {
		return Post{}, err
	}
	if !active {
		return Post{}, ErrSuspended
	}
	return s.store.Create(ctx, userID, text)
}

func (s *Service) Get(ctx context.Context, id string) (Post, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	post, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if post.AuthorID != userID { // PST-R04
		return ErrNotAuthor
	}
	return s.store.Delete(ctx, id)
}

func (s *Service) Like(ctx context.Context, userID, postID string) error {
	return s.store.Like(ctx, postID, userID)
}

func (s *Service) Unlike(ctx context.Context, userID, postID string) error {
	return s.store.Unlike(ctx, postID, userID)
}

// Report asks for a post to be checked and returns the report ID.
func (s *Service) Report(ctx context.Context, postID string) (string, error) {
	post, err := s.store.Get(ctx, postID)
	if err != nil {
		return "", err
	}
	// Save the report first: the callback can arrive before RequestCheck returns.
	reportID, err := s.store.CreateReport(ctx, postID)
	if err != nil {
		return "", err
	}
	if err := s.moderation.RequestCheck(ctx, reportID, post.Text); err != nil { // PST-R17
		return "", errors.Join(err, s.store.DeleteReport(context.WithoutCancel(ctx), reportID))
	}
	return reportID, nil
}

// HandleResult processes the callback from moderation-service.
func (s *Service) HandleResult(ctx context.Context, reportID string, result Result) error {
	if result != Approved && result != Rejected {
		return ErrInvalidResult
	}
	saved, err := s.store.SetResult(ctx, reportID, result)
	if err != nil {
		return err
	}
	if saved != result { // PST-R21. An equal result is a repeat, PST-R20.
		return ErrResultIsFinal
	}
	return nil
}

// Timeline returns one page and whether more posts follow it.
func (s *Service) Timeline(ctx context.Context, userID string, before int64, limit int) ([]Post, bool, error) {
	if limit < 1 || limit > MaxLimit { // PST-R07
		return nil, false, ErrInvalidLimit
	}
	following, err := s.users.Following(ctx, userID)
	if err != nil {
		return nil, false, err
	}
	// PST-R06: own posts plus followed users. Fetch one extra to detect a next page.
	page, err := s.store.Timeline(ctx, append(following, userID), before, limit+1)
	if err != nil {
		return nil, false, err
	}
	if len(page) > limit {
		return page[:limit], true, nil
	}
	return page, false, nil
}

// cleanText applies PST-R01 and PST-R02.
func cleanText(text string) (string, error) {
	text = strings.TrimSpace(text)
	n := utf8.RuneCountInString(text)
	// Postgres cannot store the NUL character.
	if n < 1 || n > MaxTextLength || strings.ContainsRune(text, 0) {
		return "", ErrInvalidText
	}
	return text, nil
}
