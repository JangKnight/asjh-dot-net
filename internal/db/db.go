package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//uppercase vs lowercase matters for json serialization.
// lowercase fields will not be serialized to json
// lowercase fields are private to the package and cannot be accessed outside of the package

type BootEvent struct {
	BootID    string    `json:"boot_id"`
	StartedAt time.Time `json:"started_at"`
	Hostname  string    `json:"hostname"`
}

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) EnsureSchema(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS boot_events (
            boot_id TEXT PRIMARY KEY,
            started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
            hostname TEXT NOT NULL
        )`); err != nil {
		return fmt.Errorf("create boot_events table: %w", err)
	}

	if _, err := s.pool.Exec(ctx, `
        CREATE INDEX IF NOT EXISTS idx_boot_events_started_at
        ON boot_events (started_at DESC)`); err != nil {
		return fmt.Errorf("create boot_events index: %w", err)
	}

	return nil
}

func (s *Store) RecordBoot(ctx context.Context, bootID, hostname string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO boot_events (boot_id, hostname)
		VALUES ($1, $2)
		ON CONFLICT (boot_id) DO NOTHING`, bootID, hostname)
	if err != nil {
		return fmt.Errorf("insert boot event: %w", err)
	}
	return nil
}

func (s *Store) RecentBoots(ctx context.Context, limit int) ([]BootEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT boot_id, started_at, hostname
		FROM boot_events
		ORDER BY started_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("query recent boots: %w", err)
	}
	defer rows.Close()

	boots := make([]BootEvent, 0)

	for rows.Next() {
		var boot BootEvent
		if err := rows.Scan(&boot.BootID, &boot.StartedAt, &boot.Hostname); err != nil {
			return nil, fmt.Errorf("scan boot event: %w", err)
		}
		boots = append(boots, boot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate boot events: %w", err)
	}

	return boots, nil
}

func (s *Store) Healthy(ctx context.Context) error {
	var one int
	if err := s.pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	return nil
}
