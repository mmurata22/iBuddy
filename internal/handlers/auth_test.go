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
	"ibuddy/internal/users"
)

func TestSignup_Success(t *testing.T) {
	svc := new(mockAuthService)
	result := &auth.Result{
		AccessToken: "token123",
		User:        &users.User{ID: 1, Email: "a@example.com", Role: users.RoleTraveler, VerificationStatus: users.VerificationUnverified},
	}
	svc.On("Signup", mock.Anything, auth.SignupInput{Email: "a@example.com", Password: "correcthorse", Role: users.RoleTraveler}).
		Return(result, nil)

	body := `{"email":"a@example.com","password":"correcthorse","role":"traveler"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Contains(t, rec.Body.String(), "token123")
	svc.AssertExpectations(t)
}

func TestSignup_InvalidEmail(t *testing.T) {
	svc := new(mockAuthService)

	body := `{"email":"not-an-email","password":"correcthorse","role":"traveler"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	svc.AssertNotCalled(t, "Signup", mock.Anything, mock.Anything)
}

func TestSignup_PasswordTooShort(t *testing.T) {
	svc := new(mockAuthService)

	body := `{"email":"a@example.com","password":"short","role":"traveler"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSignup_InvalidRole(t *testing.T) {
	svc := new(mockAuthService)

	body := `{"email":"a@example.com","password":"correcthorse","role":"admin"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSignup_MalformedJSON(t *testing.T) {
	svc := new(mockAuthService)

	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader("{not json"))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSignup_EmailAlreadyTaken(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Signup", mock.Anything, mock.Anything).Return(nil, users.ErrEmailTaken)

	body := `{"email":"a@example.com","password":"correcthorse","role":"traveler"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusConflict, rec.Code)
}

func TestSignup_UnexpectedServiceError(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Signup", mock.Anything, mock.Anything).Return(nil, errors.New("db exploded"))

	body := `{"email":"a@example.com","password":"correcthorse","role":"traveler"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Signup(svc)(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestLogin_Success(t *testing.T) {
	svc := new(mockAuthService)
	result := &auth.Result{AccessToken: "tok", User: &users.User{ID: 1, Email: "a@example.com", Role: users.RoleTraveler}}
	svc.On("Login", mock.Anything, "a@example.com", "correcthorse").Return(result, nil)

	body := `{"email":"a@example.com","password":"correcthorse"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Login(svc)(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Login", mock.Anything, mock.Anything, mock.Anything).Return(nil, auth.ErrInvalidCredentials)

	body := `{"email":"a@example.com","password":"wrong"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(body))
	rec := httptest.NewRecorder()

	Login(svc)(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestLogin_MalformedJSON(t *testing.T) {
	svc := new(mockAuthService)

	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader("nope"))
	rec := httptest.NewRecorder()

	Login(svc)(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
