package cdc_test

import (
	"context"
	"net"
	"net/http"
	"testing"

	"github.com/flohansen/cdc-example/backend/internal/controller"
	"github.com/flohansen/cdc-example/backend/internal/domain"
	"github.com/flohansen/cdc-example/backend/internal/repository"
	"github.com/pact-foundation/pact-go/v2/models"
	"github.com/pact-foundation/pact-go/v2/provider"
	"github.com/stretchr/testify/assert"
)

func TestAPIProvider(t *testing.T) {
	s := startServer(t)

	verifier := provider.NewVerifier()
	err := verifier.VerifyProvider(t, provider.VerifyRequest{
		ProviderBaseURL: s.URL,
		PactDirs:        []string{"../../../pacts"},
		Provider:        "UserService",
		StateHandlers: models.StateHandlers{
			"A list of users": func(setup bool, state models.ProviderState) (models.ProviderStateResponse, error) {
				if setup {
					s.Repo.Upsert(context.Background(), domain.User{
						ID:   0,
						Name: "Test User",
					})
				}

				return models.ProviderStateResponse{}, nil
			},
		},
	})

	assert.NoError(t, err)
}

type server struct {
	URL  string
	Repo *repository.UserRepoInMem
}

func startServer(t *testing.T) *server {
	userRepo := repository.NewUserRepoInMem()
	userController := controller.NewUserController(userRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", userController.GetUsers)

	lis, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}

	srv := &http.Server{
		Handler: mux,
	}

	go func() {
		srv.Serve(lis)
	}()
	t.Cleanup(func() {
		srv.Close()
	})

	return &server{
		URL:  "http://" + lis.Addr().String(),
		Repo: userRepo,
	}
}
