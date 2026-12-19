package category

import (
	"context"
	"jomnay-api/pkg/responses"
	"jomnay-api/pkg/share"

	"github.com/jmoiron/sqlx"
)

type CategoryService interface {
	List(ctx context.Context, uCtx *share.UserContext) ([]Category, *responses.ErrorResponse)
	Create(ctx context.Context, uCtx *share.UserContext, req *CategoryRequest) (*Category, *responses.ErrorResponse)
	Update(ctx context.Context, uCtx *share.UserContext, id int64, req *CategoryRequest) (*Category, *responses.ErrorResponse)
	Delete(ctx context.Context, uCtx *share.UserContext, id int64) *responses.ErrorResponse
}

type CategoryServiceImpl struct {
	Repo CategoryRepo
}

func NewCategoryServiceImpl(db *sqlx.DB) *CategoryServiceImpl {
	return &CategoryServiceImpl{
		Repo: NewCategoryRepoImpl(db),
	}
}

func (s *CategoryServiceImpl) List(ctx context.Context, uCtx *share.UserContext) ([]Category, *responses.ErrorResponse) {
	return s.Repo.List(ctx, uCtx.UserID)
}

func (s *CategoryServiceImpl) Create(ctx context.Context, uCtx *share.UserContext, req *CategoryRequest) (*Category, *responses.ErrorResponse) {
	cat := &Category{
		UserID: uCtx.UserID, // the owner always comes from the token, never from the request
		Name:   req.Name,
		Icon:   req.Icon,
		Color:  req.Color,
	}
	if errRes := s.Repo.Create(ctx, cat); errRes != nil {
		return nil, errRes
	}

	return cat, nil
}

func (s *CategoryServiceImpl) Update(ctx context.Context, uCtx *share.UserContext, id int64, req *CategoryRequest) (*Category, *responses.ErrorResponse) {
	cat := &Category{
		ID:     id,
		UserID: uCtx.UserID,
		Name:   req.Name,
		Icon:   req.Icon,
		Color:  req.Color,
	}

	if errRes := s.Repo.Update(ctx, cat); errRes != nil {
		return nil, errRes
	}
	return cat, nil
}

func (s *CategoryServiceImpl) Delete(ctx context.Context, uCtx *share.UserContext, id int64) *responses.ErrorResponse {
	return s.Repo.Delete(ctx, id, uCtx.UserID)
}
