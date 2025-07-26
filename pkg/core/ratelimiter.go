package core

import (
	"context"
	"sync"
	"time"
)

type RateLimiter struct {
	rate     float64
	interval time.Duration
	tokens   chan struct{}
	ticker   *time.Ticker
	stopCh   chan struct{}
	once     sync.Once
}

func NewRateLimiter(requestsPerSecond float64) *RateLimiter {
	if requestsPerSecond <= 0 {
		return nil
	}

	interval := time.Duration(float64(time.Second) / requestsPerSecond)
	bufferSize := 1

	rl := &RateLimiter{
		rate:     requestsPerSecond,
		interval: interval,
		tokens:   make(chan struct{}, bufferSize),
		stopCh:   make(chan struct{}),
	}

	rl.tokens <- struct{}{}

	return rl
}

func (rl *RateLimiter) Start() {
	if rl == nil {
		return
	}

	rl.ticker = time.NewTicker(rl.interval)
	go func() {
		defer rl.ticker.Stop()

		for {
			select {
			case <-rl.ticker.C:
				select {
				case rl.tokens <- struct{}{}:
				default:
				}
			case <-rl.stopCh:
				return
			}
		}
	}()
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
	if rl == nil {
		return nil
	}

	select {
	case <-rl.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (rl *RateLimiter) TryWait() bool {
	if rl == nil {
		return true
	}

	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

func (rl *RateLimiter) Stop() {
	if rl == nil {
		return
	}

	rl.once.Do(func() {
		close(rl.stopCh)
	})
}

func (rl *RateLimiter) Rate() float64 {
	if rl == nil {
		return 0
	}
	return rl.rate
}

func (rl *RateLimiter) IsEnabled() bool {
	return rl != nil
}
