package profiles

import (
	"context"
	"errors"
	"log"
	"strings"

	"ibuddy/internal/users"
)

var ErrInvalidDisplayName = errors.New("display_name is required")

// SuggestionsCache is the slice of matches.Service that profile updates
// need, so this package can invalidate cached match suggestions without
// importing the matches package directly. matches.Service satisfies this
// interface structurally.
type SuggestionsCache interface {
	InvalidateForUser(ctx context.Context, userID int64) error
	InvalidateLocalCandidates(ctx context.Context) error
}

// Service holds profile business logic separate from the HTTP layer, so it
// can be called directly in tests without going through a server.
type Service struct {
	repo             *Repository
	suggestionsCache SuggestionsCache
}

func NewService(repo *Repository, suggestionsCache SuggestionsCache) *Service {
	return &Service{repo: repo, suggestionsCache: suggestionsCache}
}

type UpdateInput struct {
	UserID      int64
	Role        users.Role
	DisplayName string
	Bio         string
	City        string
	Languages   []string
	Interests   []string
}

func (s *Service) UpdateMyProfile(ctx context.Context, in UpdateInput) (*Profile, error) {
	if strings.TrimSpace(in.DisplayName) == "" {
		return nil, ErrInvalidDisplayName
	}

	err := s.repo.Upsert(ctx, Profile{
		UserID:      in.UserID,
		DisplayName: in.DisplayName,
		Bio:         in.Bio,
		City:        in.City,
		Languages:   in.Languages,
		Interests:   in.Interests,
	})
	if err != nil {
		return nil, err
	}

	s.invalidateSuggestionsCache(ctx, in)

	return s.repo.GetByUserID(ctx, in.UserID)
}

// invalidateSuggestionsCache never fails the request: the profile update
// itself already succeeded, and a stale cache is bounded by its own TTL, so
// a cache-invalidation error here is worth logging, not failing on.
func (s *Service) invalidateSuggestionsCache(ctx context.Context, in UpdateInput) {
	if s.suggestionsCache == nil {
		return
	}

	var err error
	if in.Role == users.RoleLocal {
		// Locals are candidates in the matching algorithm - a change to one
		// could affect any traveler's cached scores, not just this user's own.
		err = s.suggestionsCache.InvalidateLocalCandidates(ctx)
	} else {
		err = s.suggestionsCache.InvalidateForUser(ctx, in.UserID)
	}

	if err != nil {
		log.Printf("profiles: cache invalidation failed: %v", err)
	}
}
