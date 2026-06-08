package command

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/theepan/chorely/internal/api"
	"github.com/theepan/chorely/internal/config"
	"github.com/theepan/chorely/internal/domain"
	"github.com/theepan/chorely/internal/jobs"
	"github.com/theepan/chorely/internal/store"
)

const (
	// horizonDays is how far ahead the materializer fills assignments.
	horizonDays = 14
	// sessionTTL is the parent session lifetime.
	sessionTTL = 12 * time.Hour
	// rematerializeInterval is how often the background job refreshes the
	// rolling horizon so it stays filled as days roll over.
	rematerializeInterval = 6 * time.Hour
	// shutdownTimeout bounds graceful HTTP shutdown.
	shutdownTimeout = 15 * time.Second
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runServe()
	},
}

func runServe() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	loc, err := domain.LoadLocation(cfg.AppTZ)
	if err != nil {
		return err
	}

	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if cfg.SessionSecret == "" {
		return errors.New("SESSION_SECRET is required")
	}

	// Root context cancelled on SIGINT/SIGTERM; drives both shutdown and the
	// background materialization loop.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := store.New(ctx, cfg.DatabaseURL, cfg.DBSchema)
	if err != nil {
		return err
	}
	defer st.Close()

	if err := st.Migrate(ctx); err != nil {
		return err
	}

	auth := api.NewAuthService(st, []byte(cfg.SessionSecret), cfg.CookieSecure, sessionTTL)
	mat := jobs.NewMaterializer(st, loc)
	a := api.New(st, auth, mat, loc, horizonDays)

	// Initial materialization. Failures here are logged, not fatal: the server
	// should still come up and serve already-materialized data.
	if created, err := mat.Materialize(ctx, horizonDays); err != nil {
		log.Printf("initial materialize failed: %v", err)
	} else {
		log.Printf("initial materialize created %d assignment(s)", created)
	}

	// Background loop keeps the rolling horizon filled.
	go func() {
		ticker := time.NewTicker(rematerializeInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				created, err := mat.Materialize(ctx, horizonDays)
				if err != nil {
					log.Printf("periodic materialize failed: %v", err)
					continue
				}
				log.Printf("periodic materialize created %d assignment(s)", created)
			}
		}
	}()

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: api.NewServer(a),
	}

	// Serve in the background; surface listen errors via a channel.
	serveErr := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
			return
		}
		serveErr <- nil
	}()

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		log.Print("shutdown signal received; draining connections")
		stop() // restore default signal handling so a second Ctrl-C force-quits
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return nil
	}
}
