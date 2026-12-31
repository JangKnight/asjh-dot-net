package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jangknight/asjh-dot-net/internal/db"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("fatal: %v", err)
	}
}

func run() error {
	//Reading from env (quick fail if missing)
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "4000"
	}

	// instant stop on SIGTERM (docker stop) or SIGINT (Ctrl+C)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// upon connecting to Postgres, ensure schema, and log this boot event
	startupCtx, cancelStartup := context.WithTimeout(ctx, 10*time.Second)
	defer cancelStartup()

	store, err := db.New(startupCtx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer store.Close()

	if err := store.EnsureSchema(startupCtx); err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	bootID := newBootID()

	if err := store.RecordBoot(startupCtx, bootID, hostname); err != nil {
		return fmt.Errorf("record boot: %w", err)
	}
	log.Printf("recorded boot_id=%s hostname=%s", bootID, hostname)

	// register routes on native ServeMux
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"service": "boot-ledger",
			"endpoints": map[string]string{
				"health": "/healthz",
				"boots":  "/boots",
			},
		})
	})

	mux.HandleFunc("GET /about", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("Anthony Henry\nPlatform Engineer\nanthen633@gmail.com\n"))
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		reqCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := store.Healthy(reqCtx); err != nil {
			log.Printf("healthz failed: %v", err)
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("GET /boots", func(w http.ResponseWriter, r *http.Request) {
		reqCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		boots, err := store.RecentBoots(reqCtx, 20)
		if err != nil {
			log.Printf("recent boots failed: %v", err)
			http.Error(w, "failed to load boots", http.StatusInternalServerError)
			return
		}

		// warning: always set headers BEFORE writing status or body
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(boots); err != nil {
			log.Printf("encode boots: %v", err)
		}
	})

	// start http server in a goroutine and wait for either an error or sigterm
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		log.Printf("shutdown signal received, draining connections...")
		// context.Background() here because ctx is already canceled
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		log.Printf("shutdown complete")
		return nil
	}
}

func newBootID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
