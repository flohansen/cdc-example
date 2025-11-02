package controller

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	v1 "github.com/flohansen/cdc-example/backend/api/v1"
	"github.com/flohansen/cdc-example/backend/internal/domain"
)

type UserRepo interface {
	GetAll(ctx context.Context) ([]domain.User, error)
}

type UserController struct {
	repo UserRepo
}

func NewUserController(repo UserRepo) *UserController {
	return &UserController{
		repo: repo,
	}
}

func (c *UserController) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := c.repo.GetAll(r.Context())
	if err != nil {
		slog.Error("repository get all", "error", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	response := make([]v1.User, 0)
	for _, user := range users {
		response = append(response, v1.User{
			ID:   user.ID,
			Name: user.Name,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
