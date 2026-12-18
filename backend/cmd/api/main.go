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

	"github.com/rasz60/daypad/backend/internal/config"
	"github.com/rasz60/daypad/backend/internal/platform/auth"
	"github.com/rasz60/daypad/backend/internal/platform/crypto"
	"github.com/rasz60/daypad/backend/internal/provider"
	"github.com/rasz60/daypad/backend/internal/repository/postgres"
	transport "github.com/rasz60/daypad/backend/internal/transport/http"
	"github.com/rasz60/daypad/backend/internal/usecase"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if err := run(); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL, postgres.Options{
		MaxConns:  cfg.DBMaxConns,
		QueryMode: cfg.DBQueryMode,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	sealer, err := crypto.NewSealer(cfg.TokenKey)
	if err != nil {
		return err
	}

	// 의존성 조립: repository → usecase → transport.
	studio := usecase.NewStudio(postgres.NewStudioRepository(pool), sealer, cfg.CallbackURL,
		provider.NewYouTube(cfg.GoogleClientID, cfg.GoogleClientSecret),
		provider.NewInstagram(cfg.IGAppID, cfg.IGAppSecret, cfg.IGGraphVersion),
	)
	go studio.RunScheduler(ctx, cfg.SyncHourKST)

	router := transport.NewRouter(transport.Deps{
		Config:   cfg,
		Verifier: auth.NewVerifier(cfg.SupabaseURL),
		Studio:   studio,
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
