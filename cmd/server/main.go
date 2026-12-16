package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "stub")
	})

	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "stub")
	})

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
	}

	quit := make(chan os.Signal, 1)
	serverErr := make(chan error, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)

	go func() {
		log.Printf("Server listening on %s", server.Addr)
		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {

	case sig := <-quit:
		log.Printf("Shutdown signal received: %v", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		signal.Stop(quit)
		shutdownErr := server.Shutdown(ctx)

		if shutdownErr == nil {
			log.Println("Server has been closed")
		} else {
			log.Printf("Server has been closed, ShutdownError: %v", shutdownErr)
		}

	case err := <-serverErr:
		log.Fatalf("Server error: %v", err)
	}
}
