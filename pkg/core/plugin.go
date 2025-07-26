package core

import (
	"context"
	"time"
)

type Result struct {
	Success  bool
	Error    error
	WorkerID int
	Duration time.Duration
}

type LoadTester interface {
	Name() string
	Description() string
	Configure(config map[string]interface{}) error
	Execute(ctx context.Context, data []byte, workerID int) (*Result, error)
	Cleanup(ctx context.Context) error
}

type DataProvider interface {
	Format() string
	Parse(input []byte) ([][]byte, error)
	Validate() error
}
