package auth

import (
	"context"
	"jomnay-api/internal/category"
	"jomnay-api/pkg/responses"
	"jomnay-api/pkg/share"
	"jomnay-api/pkg/token"
	"net/http"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*User, *responses.ErrorResponse)
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, *responses.ErrorResponse)
	Me(ctx context.Context, uCtx *share.UserContext) (*User, *responses.ErrorResponse)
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

	user := &User{
		Name:            req.Name,
		Email:           req.Email,
		PasswordHash:    string(hash),
		DefaultCurrency: req.DefaultCurrency,
	}

	if errRes := s.Repo.CreateWithCategories(ctx, user, category.Defaults(req.Lang)); errRes != nil {
		return nil, errRes
	}

	return user, nil
}

func (s *AuthServiceImpl) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, *responses.ErrorResponse) {
	user, errRes := s.Repo.FindByEmail(ctx, req.Email)
	if errRes != nil {
		if errRes.Status == http.StatusNotFound {
			//same messasge as a wrong password
			return nil, responses.NewErrorResponse("login_failed", errRes.Err).WithStatus(http.StatusUnauthorized)
		}
		return nil, errRes
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, responses.NewErrorResponse("login_failed", err).WithStatus(http.StatusUnauthorized)
	}

	accessToken, expiresAt, err := token.Generate(user.ID, user.Email)
	if err != nil {
		return nil, responses.NewErrorResponse("internal_error", err).WithStatus(http.StatusInternalServerError)
	}

	return &LoginResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		User:        user,
	}, nil
}

func (s *AuthServiceImpl) Me(ctx context.Context, uCtx *share.UserContext) (*User, *responses.ErrorResponse) {
	return s.Repo.FindByID(ctx, uCtx.UserID)
}
