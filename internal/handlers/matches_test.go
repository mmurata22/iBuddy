package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"ibuddy/internal/auth"
	"ibuddy/internal/matches"
	"ibuddy/internal/middleware"
)

func TestMatchSuggestions_Success(t *testing.T) {
	svc := new(mockSuggestionService)
	svc.On("Suggestions", mock.Anything, int64(8), defaultSuggestionLimit).
		Return([]matches.Suggestion{{UserID: 1, DisplayName: "Alex", City: "Austin", Score: 10}}, nil)

	req := httptest.NewRequest(http.MethodGet, "/matches/suggestions", nil)
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 8, Role: "traveler"}))
	rec := httptest.NewRecorder()

	MatchSuggestions(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Alex")
}

func TestMatchSuggestions_CustomLimit(t *testing.T) {
	svc := new(mockSuggestionService)
	svc.On("Suggestions", mock.Anything, int64(8), 3).Return([]matches.Suggestion{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/matches/suggestions?limit=3", nil)
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 8, Role: "traveler"}))
	rec := httptest.NewRecorder()

	MatchSuggestions(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}

func TestMatchSuggestions_InvalidLimitFallsBackToDefault(t *testing.T) {
	svc := new(mockSuggestionService)
	svc.On("Suggestions", mock.Anything, int64(8), defaultSuggestionLimit).Return([]matches.Suggestion{}, nil)

	req := httptest.NewRequest(http.MethodGet, "/matches/suggestions?limit=not-a-number", nil)
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 8, Role: "traveler"}))
	rec := httptest.NewRecorder()

	MatchSuggestions(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}

func TestMatchSuggestions_NoClaims(t *testing.T) {
	svc := new(mockSuggestionService)

	req := httptest.NewRequest(http.MethodGet, "/matches/suggestions", nil)
	rec := httptest.NewRecorder()

	MatchSuggestions(svc)(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestMatchSuggestions_ServiceError(t *testing.T) {
	svc := new(mockSuggestionService)
	svc.On("Suggestions", mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/matches/suggestions", nil)
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 8, Role: "traveler"}))
	rec := httptest.NewRecorder()

	MatchSuggestions(svc)(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
