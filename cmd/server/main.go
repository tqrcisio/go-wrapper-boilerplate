package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/tqrcisio/go-wrapper-boilerplate/internal/config"
	"github.com/tqrcisio/go-wrapper-boilerplate/internal/server"
)

var version = "dev"

func main() {
	_ = godotenv.Load()
	srv := server.New(config.Load(), version)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Start() }()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	case sig := <-stop:
		log.Printf("received %s, shutting down", sig)
		srv.Stop()
	}
}
