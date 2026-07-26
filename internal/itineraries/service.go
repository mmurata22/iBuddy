package itineraries

import (
	"context"
	"errors"
	"strings"
)

var ErrInvalidInput = errors.New("title and city are required")

// Service holds itinerary business logic separate from the HTTP layer, so
// it can be called directly in tests without going through a server.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

type StopInput struct {
	Name        string
	Description string
}

type CreateItineraryInput struct {
	LocalID     int64
	Title       string
	Description string
	City        string
	IsPublished bool
	Stops       []StopInput
}

func (s *Service) Create(ctx context.Context, in CreateItineraryInput) (*Itinerary, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.City) == "" {
		return nil, ErrInvalidInput
	}

	stops := make([]Stop, 0, len(in.Stops))
	for _, st := range in.Stops {
		if strings.TrimSpace(st.Name) == "" {
			continue
		}
		stops = append(stops, Stop{Name: st.Name, Description: st.Description})
	}

	return s.repo.Create(ctx, CreateInput{
		LocalID:     in.LocalID,
		Title:       in.Title,
		Description: in.Description,
		City:        in.City,
		IsPublished: in.IsPublished,
		Stops:       stops,
	})
}

func (s *Service) Get(ctx context.Context, id int64) (*Itinerary, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) ListByCity(ctx context.Context, city string) ([]Itinerary, error) {
	if strings.TrimSpace(city) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ListByCity(ctx, city)
}
