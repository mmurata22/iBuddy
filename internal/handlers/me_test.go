package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"ibuddy/internal/auth"
	"ibuddy/internal/middleware"
	"ibuddy/internal/users"
)

func TestMe_Success(t *testing.T) {
	repo := new(mockUserGetter)
	repo.On("GetByID", mock.Anything, int64(7)).
		Return(&users.User{ID: 7, Email: "a@example.com", Role: users.RoleLocal, VerificationStatus: users.VerificationVerified}, nil)

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "local"}))
	rec := httptest.NewRecorder()

	Me(repo)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "a@example.com")
}

func TestMe_NoClaims(t *testing.T) {
	repo := new(mockUserGetter)

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	rec := httptest.NewRecorder()

	Me(repo)(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	repo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
}

func TestMe_UserNotFound(t *testing.T) {
	repo := new(mockUserGetter)
	repo.On("GetByID", mock.Anything, int64(7)).Return(nil, errors.New("not found"))

	req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req = req.WithContext(middleware.WithClaims(req.Context(), &auth.Claims{UserID: 7, Role: "local"}))
	rec := httptest.NewRecorder()

	Me(repo)(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
