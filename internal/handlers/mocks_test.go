package handlers

import (
	"context"

	"github.com/stretchr/testify/mock"

	"ibuddy/internal/auth"
	"ibuddy/internal/itineraries"
	"ibuddy/internal/matches"
	"ibuddy/internal/profiles"
	"ibuddy/internal/users"
)

// Mocks for the narrow interfaces each handler depends on, so tests never
// need a real database or Redis connection.

type mockAuthService struct{ mock.Mock }

func (m *mockAuthService) Signup(ctx context.Context, in auth.SignupInput) (*auth.Result, error) {
	args := m.Called(ctx, in)
	res, _ := args.Get(0).(*auth.Result)
	return res, args.Error(1)
}

func (m *mockAuthService) Login(ctx context.Context, email, password string) (*auth.Result, error) {
	args := m.Called(ctx, email, password)
	res, _ := args.Get(0).(*auth.Result)
	return res, args.Error(1)
}

type mockUserGetter struct{ mock.Mock }

func (m *mockUserGetter) GetByID(ctx context.Context, id int64) (*users.User, error) {
	args := m.Called(ctx, id)
	u, _ := args.Get(0).(*users.User)
	return u, args.Error(1)
}

type mockProfileUpdater struct{ mock.Mock }

func (m *mockProfileUpdater) UpdateMyProfile(ctx context.Context, in profiles.UpdateInput) (*profiles.Profile, error) {
	args := m.Called(ctx, in)
	p, _ := args.Get(0).(*profiles.Profile)
	return p, args.Error(1)
}

type mockItineraryService struct{ mock.Mock }

func (m *mockItineraryService) Create(ctx context.Context, in itineraries.CreateItineraryInput) (*itineraries.Itinerary, error) {
	args := m.Called(ctx, in)
	it, _ := args.Get(0).(*itineraries.Itinerary)
	return it, args.Error(1)
}

func (m *mockItineraryService) Get(ctx context.Context, id int64) (*itineraries.Itinerary, error) {
	args := m.Called(ctx, id)
	it, _ := args.Get(0).(*itineraries.Itinerary)
	return it, args.Error(1)
}

func (m *mockItineraryService) ListByCity(ctx context.Context, city string) ([]itineraries.Itinerary, error) {
	args := m.Called(ctx, city)
	list, _ := args.Get(0).([]itineraries.Itinerary)
	return list, args.Error(1)
}

type mockSuggestionService struct{ mock.Mock }

func (m *mockSuggestionService) Suggestions(ctx context.Context, requesterID int64, topN int) ([]matches.Suggestion, error) {
	args := m.Called(ctx, requesterID, topN)
	list, _ := args.Get(0).([]matches.Suggestion)
	return list, args.Error(1)
}

type mockPinger struct{ mock.Mock }

func (m *mockPinger) PingContext(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}
