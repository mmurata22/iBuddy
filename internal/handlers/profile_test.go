package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"ibuddy/internal/auth"
	"ibuddy/internal/middleware"
	"ibuddy/internal/profiles"
)

func TestUpdateMyProfile_Success(t *testing.T) {
	svc := new(mockProfileUpdater)
	svc.On("UpdateMyProfile", mock.Anything, mock.MatchedBy(func(in profiles.UpdateInput) bool {
		return in.UserID == 7 && in.DisplayName == "Alex"
	})).Return(&profiles.Profile{UserID: 7, DisplayName: "Alex", City: "Austin"}, nil)

	body := `{"display_name":"Alex","city":"Austin"}`
	req := httptest.NewRequest(http.MethodPut, "/me/profile", strings.NewReader(body))
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "traveler"}))
	rec := httptest.NewRecorder()

	UpdateMyProfile(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}

func TestUpdateMyProfile_NoClaims(t *testing.T) {
	svc := new(mockProfileUpdater)

	body := `{"display_name":"Alex"}`
	req := httptest.NewRequest(http.MethodPut, "/me/profile", strings.NewReader(body))
	rec := httptest.NewRecorder()

	UpdateMyProfile(svc)(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestUpdateMyProfile_MalformedJSON(t *testing.T) {
	svc := new(mockProfileUpdater)

	req := httptest.NewRequest(http.MethodPut, "/me/profile", strings.NewReader("nope"))
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "traveler"}))
	rec := httptest.NewRecorder()

	UpdateMyProfile(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestUpdateMyProfile_EmptyDisplayName(t *testing.T) {
	svc := new(mockProfileUpdater)
	svc.On("UpdateMyProfile", mock.Anything, mock.Anything).Return(nil, profiles.ErrInvalidDisplayName)

	body := `{"display_name":""}`
	req := httptest.NewRequest(http.MethodPut, "/me/profile", strings.NewReader(body))
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "traveler"}))
	rec := httptest.NewRecorder()

	UpdateMyProfile(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
