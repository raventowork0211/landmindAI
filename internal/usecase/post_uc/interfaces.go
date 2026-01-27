package postuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type PostUsecase interface {
	CreatePost(ctx context.Context, input *model.PostOutput) (*model.PostOutput, error)
	GetPost(ctx context.Context, id string) (*model.PostOutput, error)
	ListPosts(ctx context.Context) ([]*model.PostOutput, error)
	UpdatePost(ctx context.Context, input *model.PostOutput) (*model.PostOutput, error)
	DeletePost(ctx context.Context, id string) error
}
