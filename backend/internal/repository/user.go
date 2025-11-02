package repository

import (
	"context"

	"github.com/flohansen/cdc-example/backend/internal/domain"
)

type UserRepoInMem struct {
	usersByID map[int]domain.User
}

func NewUserRepoInMem() *UserRepoInMem {
	return &UserRepoInMem{
		usersByID: make(map[int]domain.User),
	}
}

func (r *UserRepoInMem) GetAll(ctx context.Context) ([]domain.User, error) {
	var users []domain.User
	for _, user := range r.usersByID {
		users = append(users, user)
	}

	return users, nil
}

func (r *UserRepoInMem) Upsert(ctx context.Context, user domain.User) error {
	r.usersByID[user.ID] = user
	return nil
}
