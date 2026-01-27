package postsrepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/raventowork0211/landmindAI/db/house_db"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type postRepo struct {
	houseStore *house_db.Queries
}

func NewPostRepo(houseStore *house_db.Queries) PostRepo {
	return &postRepo{
		houseStore: houseStore,
	}
}

func (r *postRepo) CreatePost(ctx context.Context, post *model.PostOutput) (*model.PostOutput, error) {
	pid, err := uuid.Parse(post.PropertyId)
	if err != nil {
		return nil, err
	}
	sid, err := uuid.Parse(post.SocialAccountId)
	if err != nil {
		return nil, err
	}

	params := house_db.CreatePostsParams{
		PropertyID:      pid,
		SocialAccountID: sid,
		ContentText:     pgtype.Text{String: post.ContentText, Valid: true},
		Status:          post.Status,
		PlatformPostID:  post.PlatformPostId,
		ScheduledAt:     pgtype.Date{Time: post.ScheduledAt, Valid: !post.ScheduledAt.IsZero()},
	}

	created, err := r.houseStore.CreatePosts(ctx, params)
	if err != nil {
		return nil, err
	}

	return mapDBToModel(created), nil
}

func (r *postRepo) GetPost(ctx context.Context, id string) (*model.PostOutput, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	p, err := r.houseStore.GetPost(ctx, uid)
	if err != nil {
		return nil, err
	}

	return mapDBToModel(p), nil
}

func (r *postRepo) ListPosts(ctx context.Context) ([]*model.PostOutput, error) {
	posts, err := r.houseStore.ListPosts(ctx)
	if err != nil {
		return nil, err
	}

	var result []*model.PostOutput
	for _, p := range posts {
		result = append(result, mapDBToModel(p))
	}
	return result, nil
}

func (r *postRepo) UpdatePost(ctx context.Context, post *model.PostOutput) (*model.PostOutput, error) {
	uid, err := uuid.Parse(post.Id)
	if err != nil {
		return nil, err
	}

	params := house_db.UpdatePostParams{
		ID:             uid,
		ContentText:    pgtype.Text{String: post.ContentText, Valid: true},
		Status:         post.Status,
		PlatformPostID: post.PlatformPostId,
		ScheduledAt:    pgtype.Date{Time: post.ScheduledAt, Valid: !post.ScheduledAt.IsZero()},
	}

	err = r.houseStore.UpdatePost(ctx, params)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (r *postRepo) DeletePost(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	return r.houseStore.DeletePost(ctx, uid)
}

func mapDBToModel(p house_db.Post) *model.PostOutput {
	return &model.PostOutput{
		Id:              p.ID.String(),
		PropertyId:      p.PropertyID.String(),
		SocialAccountId: p.SocialAccountID.String(),
		ContentText:     p.ContentText.String,
		Status:          p.Status,
		PlatformPostId:  p.PlatformPostID,
		ScheduledAt:     p.ScheduledAt.Time,
	}
}
