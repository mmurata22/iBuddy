package profiles

import (
	"context"
	"errors"
	"strings"
)

var ErrInvalidDisplayName = errors.New("display_name is required")

// Service holds profile business logic separate from the HTTP layer, so it
// can be called directly in tests without going through a server.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

type UpdateInput struct {
	UserID      int64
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

	return s.repo.GetByUserID(ctx, in.UserID)
}
