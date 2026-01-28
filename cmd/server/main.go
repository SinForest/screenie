package main

import (
	"errors"
	"log"
	"net/http"

	"example.com/todo/screenie/internal/helpers"
	"example.com/todo/screenie/internal/server"
)

func main() {
	srv := server.New(helpers.SocketPath("screenie"))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed unexpected: %v", err)
	}
}
