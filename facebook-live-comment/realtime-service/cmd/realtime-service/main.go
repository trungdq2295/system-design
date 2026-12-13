package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/trungdq2295/realtime-service/internal/adapter/commentapi"
	"github.com/trungdq2295/realtime-service/internal/adapter/httpapi"
	"github.com/trungdq2295/realtime-service/internal/adapter/redispubsub"
	"github.com/trungdq2295/realtime-service/internal/usecase"
)

func main() {
	instanceID := env("INSTANCE_ID", "realtime-local")
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("instance", instanceID)
	if err := run(log, instanceID); err != nil {
		log.Error("realtime-service stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, instanceID string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rdb := redis.NewClient(&redis.Options{Addr: env("REDIS_ADDR", "localhost:6379")})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return err
	}

	sub := redispubsub.NewSubscriber(ctx, rdb, log)
	hub := usecase.NewHub(sub, commentapi.NewClient(env("COMMENT_SERVICE_URL", "http://localhost:8080")), log)
	go sub.Run(ctx, hub.Broadcast)

	// No WriteTimeout: SSE responses stay open for as long as the viewer watches.
	srv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           httpapi.NewHandler(hub, instanceID, log).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Info("realtime-service listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
