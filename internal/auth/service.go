package auth

import (
	"context"
	"errors"

	"ibuddy/internal/users"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

// Service orchestrates signup/login: hashing, persistence, and token
// issuance. It depends on abstractions (a users.Repository, a TokenIssuer)
// passed in at construction, not globals.
type Service struct {
	users  *users.Repository
	tokens *TokenIssuer
}

func NewService(usersRepo *users.Repository, tokens *TokenIssuer) *Service {
	return &Service{users: usersRepo, tokens: tokens}
}

type SignupInput struct {
	Email    string
	Password string
	Role     users.Role
}

type Result struct {
	User        *users.User
	AccessToken string
}

func (s *Service) Signup(ctx context.Context, in SignupInput) (*Result, error) {
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}

	u, err := s.users.Create(ctx, in.Email, hash, in.Role)
	if err != nil {
		return nil, err
	}

	return s.issueResult(u)
}

func (s *Service) Login(ctx context.Context, email, password string) (*Result, error) {
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, users.ErrNotFound) {
			// Same error as a bad password - don't let callers probe which emails exist.
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := VerifyPassword(u.PasswordHash, password); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.issueResult(u)
}

func (s *Service) issueResult(u *users.User) (*Result, error) {
	token, err := s.tokens.IssueAccessToken(u.ID, string(u.Role))
	if err != nil {
		return nil, err
	}
	return &Result{User: u, AccessToken: token}, nil
}
