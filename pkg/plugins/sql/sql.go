package sql

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pmdroid/overwhelmer/pkg/core"
	"github.com/rs/zerolog/log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

type Plugin struct {
	driver  string
	uri     string
	timeout time.Duration
	db      *sql.DB
	maxIdle int
	maxOpen int
	connTTL time.Duration
}

func NewPlugin() *Plugin {
	return &Plugin{}
}

func (s *Plugin) Name() string {
	return "sql"
}

func (s *Plugin) Description() string {
	return "A plugin for executing SQL queries"
}

func (s *Plugin) Configure(config map[string]interface{}) error {
	log.
		Debug().
		Msg("Configuring SQL plugin")

	if driver, ok := config["driver"].(string); ok {
		s.driver = driver
	}

	if uri, ok := config["uri"].(string); ok {
		s.uri = uri
	}

	if timeoutStr, ok := config["timeout"].(string); ok {
		if timeout, err := time.ParseDuration(timeoutStr); err == nil {
			s.timeout = timeout
		}
	}

	if maxIdle, ok := config["max_idle_connections"].(int); ok {
		s.maxIdle = maxIdle
	}

	if maxOpen, ok := config["max_open_connections"].(int); ok {
		s.maxOpen = maxOpen
	}

	if connTTLStr, ok := config["connection_ttl"].(string); ok {
		if connTTL, err := time.ParseDuration(connTTLStr); err == nil {
			s.connTTL = connTTL
		}
	}

	if s.timeout == 0 {
		s.timeout = 30 * time.Second
	}

	db, err := sql.Open(s.driver, s.uri)
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Error opening database connection")

		return err
	}

	s.db = db
	s.db.SetMaxIdleConns(s.maxIdle)
	s.db.SetMaxOpenConns(s.maxOpen)
	s.db.SetConnMaxLifetime(s.connTTL)

	log.Debug().
		Int("max_idle", s.maxIdle).
		Int("max_open", s.maxOpen).
		Dur("connection_ttl", s.connTTL).
		Msg("Configured SQL plugin")

	return nil
}

func (s *Plugin) Execute(ctx context.Context, data []byte, workerID int) (*core.Result, error) {
	testCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	result, err := s.db.ExecContext(testCtx, string(data))
	if err != nil {
		return &core.Result{
			Success: false,
			Error:   err,
		}, err
	}

	affectedRows, err := result.RowsAffected()
	if affectedRows == 0 {
		return &core.Result{
			Success: false,
			Error:   fmt.Errorf("affected rows: %d", affectedRows),
		}, nil
	}

	return &core.Result{
		Success: true,
		Error:   nil,
	}, nil
}

func (s *Plugin) Cleanup(ctx context.Context) error {
	err := s.db.Close()
	if err != nil {
		log.
			Error().
			Err(err).
			Msg("Error closing database connection")

		return err
	}

	return nil
}
