package auth

import (
	"context"
	"jomnay-api/pkg/responses"
	"net/http"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*User, *responses.ErrorResponse) 
}

type AuthServiceImpl struct {
	Repo AuthRepo
}

func NewAuthServiceImpl(db *sqlx.DB) *AuthServiceImpl {
	return &AuthServiceImpl{
		Repo: NewAuthRepoImpl(db),
	}
} 

// Register hashes the password and saves the new user
func (s *AuthServiceImpl) Register(ctx context.Context, req *RegisterRequest) (*User, *responses.ErrorResponse) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, responses.NewErrorResponse("register_failed", err).WithStatus(http.StatusInternalServerError)
	}

	user := &User {
		Name: req.Name,
		Email:  req.Email,
		PasswordHash: string(hash),
		DefaultCurrency: req.DefaultCurrency,
	}

	if errRes := s.Repo.Create(ctx, user); errRes != nil {
		return nil, errRes
	}

	return user, nil
}