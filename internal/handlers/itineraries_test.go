package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"ibuddy/internal/auth"
	"ibuddy/internal/itineraries"
	"ibuddy/internal/middleware"
)

func TestCreateItinerary_Success(t *testing.T) {
	svc := new(mockItineraryService)
	svc.On("Create", mock.Anything, mock.Anything).
		Return(&itineraries.Itinerary{ID: 1, LocalID: 7, Title: "Trip", City: "Austin"}, nil)

	body := `{"title":"Trip","city":"Austin"}`
	req := httptest.NewRequest(http.MethodPost, "/itineraries", strings.NewReader(body))
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "local"}))
	rec := httptest.NewRecorder()

	CreateItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
}

func TestCreateItinerary_ForbiddenForTraveler(t *testing.T) {
	svc := new(mockItineraryService)

	body := `{"title":"Trip","city":"Austin"}`
	req := httptest.NewRequest(http.MethodPost, "/itineraries", strings.NewReader(body))
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 8, Role: "traveler"}))
	rec := httptest.NewRecorder()

	CreateItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	svc.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestCreateItinerary_NoClaims(t *testing.T) {
	svc := new(mockItineraryService)

	req := httptest.NewRequest(http.MethodPost, "/itineraries", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	CreateItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestCreateItinerary_InvalidInput(t *testing.T) {
	svc := new(mockItineraryService)
	svc.On("Create", mock.Anything, mock.Anything).Return(nil, itineraries.ErrInvalidInput)

	body := `{"title":"","city":""}`
	req := httptest.NewRequest(http.MethodPost, "/itineraries", strings.NewReader(body))
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "local"}))
	rec := httptest.NewRecorder()

	CreateItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGetItinerary_Success(t *testing.T) {
	svc := new(mockItineraryService)
	svc.On("Get", mock.Anything, int64(5)).Return(&itineraries.Itinerary{ID: 5, Title: "Trip"}, nil)

	req := httptest.NewRequest(http.MethodGet, "/itineraries/5", nil)
	req.SetPathValue("id", "5")
	rec := httptest.NewRecorder()

	GetItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetItinerary_NotFound(t *testing.T) {
	svc := new(mockItineraryService)
	svc.On("Get", mock.Anything, int64(999)).Return(nil, itineraries.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/itineraries/999", nil)
	req.SetPathValue("id", "999")
	rec := httptest.NewRecorder()

	GetItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGetItinerary_InvalidID(t *testing.T) {
	svc := new(mockItineraryService)

	req := httptest.NewRequest(http.MethodGet, "/itineraries/abc", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()

	GetItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestGetItinerary_ServiceError(t *testing.T) {
	svc := new(mockItineraryService)
	svc.On("Get", mock.Anything, int64(5)).Return(nil, errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/itineraries/5", nil)
	req.SetPathValue("id", "5")
	rec := httptest.NewRecorder()

	GetItinerary(svc)(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestListItineraries_Success(t *testing.T) {
	svc := new(mockItineraryService)
	svc.On("ListByCity", mock.Anything, "Austin").Return([]itineraries.Itinerary{{ID: 1, City: "Austin"}}, nil)

	req := httptest.NewRequest(http.MethodGet, "/itineraries?city=Austin", nil)
	rec := httptest.NewRecorder()

	ListItineraries(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestListItineraries_MissingCity(t *testing.T) {
	svc := new(mockItineraryService)

	req := httptest.NewRequest(http.MethodGet, "/itineraries", nil)
	rec := httptest.NewRecorder()

	ListItineraries(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
