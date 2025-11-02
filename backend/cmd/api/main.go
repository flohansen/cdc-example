package main

import (
	"log"
	"net/http"

	"github.com/flohansen/cdc-example/backend/internal/controller"
	"github.com/flohansen/cdc-example/backend/internal/repository"
)

func main() {
	userRepo := repository.NewUserRepoInMem()
	userController := controller.NewUserController(userRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", userController.GetUsers)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
