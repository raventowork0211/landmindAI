package postuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
	postsrepository "github.com/raventowork0211/landmindAI/internal/repository/posts_repository"
)

type postUsecase struct {
	repo postsrepository.PostRepo
}

func NewPostUsecase(repo postsrepository.PostRepo) PostUsecase {
	return &postUsecase{
		repo: repo,
	}
}

func (u *postUsecase) CreatePost(ctx context.Context, input *model.PostOutput) (*model.PostOutput, error) {
	return u.repo.CreatePost(ctx, input)
}

func (u *postUsecase) GetPost(ctx context.Context, id string) (*model.PostOutput, error) {
	return u.repo.GetPost(ctx, id)
}

func (u *postUsecase) ListPosts(ctx context.Context) ([]*model.PostOutput, error) {
	return u.repo.ListPosts(ctx)
}

func (u *postUsecase) UpdatePost(ctx context.Context, input *model.PostOutput) (*model.PostOutput, error) {
	return u.repo.UpdatePost(ctx, input)
}

func (u *postUsecase) DeletePost(ctx context.Context, id string) error {
	return u.repo.DeletePost(ctx, id)
}
