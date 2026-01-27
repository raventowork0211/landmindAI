package postsrepository

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type PostRepo interface {
	CreatePost(ctx context.Context, post *model.PostOutput) (*model.PostOutput, error)
	GetPost(ctx context.Context, id string) (*model.PostOutput, error)
	ListPosts(ctx context.Context) ([]*model.PostOutput, error)
	UpdatePost(ctx context.Context, post *model.PostOutput) (*model.PostOutput, error)
	DeletePost(ctx context.Context, id string) error
}
