package user

import (
	"context"
	"splitbek/ent"
	"splitbek/ent/user"
)

type Repository interface {
	Create(ctx context.Context, user *ent.User) (*ent.User, error)
	GetAll(ctx context.Context) ([]*ent.User, error)
	GetByUsername(ctx context.Context, username string) (*ent.User, error)
	Update(ctx context.Context, user *ent.User) (*ent.User, error)
}

type entUserRepo struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) Repository {
	return &entUserRepo{client: client}
}

func (r *entUserRepo) GetAll(ctx context.Context) ([]*ent.User, error) {
	return r.client.User.Query().All(ctx)
}

func (r *entUserRepo) GetByUsername(ctx context.Context, username string) (*ent.User, error) {
	return r.client.User.Query().Where(user.UsernameEQ(username)).Only(ctx)
}

func (r *entUserRepo) Create(ctx context.Context, user *ent.User) (*ent.User, error) {
	return r.client.User.Create().SetUsername(user.Username).SetPassword(user.Password).Save(ctx)
}

func (r *entUserRepo) Update(ctx context.Context, user *ent.User) (*ent.User, error) {
	return r.client.User.UpdateOneID(user.ID).SetUsername(user.Username).SetPassword(user.Password).Save(ctx)
}
