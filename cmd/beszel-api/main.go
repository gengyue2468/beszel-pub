package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gengyue2468/beszel-pub/internal/api"
	"github.com/gengyue2468/beszel-pub/internal/beszel"
)

func main() {
	envFile := flag.String("env", ".env", "path to optional .env file")
	listen := flag.String("listen", "", "listen address (default BESZEL_API_LISTEN or 127.0.0.1:9110)")
	flag.Parse()

	if *envFile != "" {
		if err := loadDotEnv(*envFile); err != nil {
			log.Printf("warning: failed to load %s: %v", *envFile, err)
		}
	}

	addr := *listen
	if addr == "" {
		addr = os.Getenv("BESZEL_API_LISTEN")
	}
	if addr == "" {
		addr = "127.0.0.1:9110"
	}

	client := beszel.NewClient(beszel.Config{
		BaseURL:  os.Getenv("BESZEL_BASE_URL"),
		Email:    os.Getenv("BESZEL_EMAIL"),
		Password: os.Getenv("BESZEL_PASSWORD"),
	})
	defer client.Close()

	eventInterval, err := beszel.ParseEventInterval(os.Getenv("BESZEL_EVENT_INTERVAL"))
	if err != nil {
		log.Fatalf("invalid BESZEL_EVENT_INTERVAL: %v", err)
	}

	hub := beszel.NewEventHubWithInterval(client.Snapshot, eventInterval)
	defer hub.Close()

	origins, err := api.ParseAllowedOrigins(os.Getenv("BESZEL_CORS_ORIGINS"))
	if err != nil {
		log.Fatalf("invalid BESZEL_CORS_ORIGINS: %v", err)
	}
	h := api.WithCORS(api.New(client, hub), origins)
	s := &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		// WriteTimeout is intentionally unset so long-lived SSE streams are not terminated;
		// individual handlers enforce per-request/per-frame deadlines via http.ResponseController.
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 16 << 10,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("beszel-api listening on %s (event interval: %s)", addr, eventInterval)
		errCh <- s.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case sig := <-stop:
		log.Printf("received %s; shutting down", sig)
		hub.Close()
		client.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.Shutdown(ctx); err != nil {
			log.Fatalf("shutdown: %v", err)
		}
		if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server: %v", err)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}
}
