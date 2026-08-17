package tokenbucket

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"time"
)

var cst = time.FixedZone("CST", 8*3600)

// ErrInvalidConfig is returned when rate or burst is not positive.
var ErrInvalidConfig = errors.New("tokenbucket: invalid config")

// Clock supplies the current time for token refill.
type Clock interface {
	Now() time.Time
}

type beijingClock struct{}

func (beijingClock) Now() time.Time {
	return time.Now().In(cst)
}

// Bucket is a process-local token bucket limiter.
type Bucket struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
	clock  Clock
}

// New creates a full bucket using the Beijing-time clock.
func New(rate float64, burst int) (*Bucket, error) {
	return NewWithClock(rate, burst, beijingClock{})
}

// NewWithClock creates a bucket that refills against clock.
func NewWithClock(rate float64, burst int, clock Clock) (*Bucket, error) {
	if rate <= 0 || burst <= 0 {
		return nil, ErrInvalidConfig
	}
	if clock == nil {
		clock = beijingClock{}
	}
	return &Bucket{
		rate:   rate,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   clock.Now(),
		clock:  clock,
	}, nil
}

func (b *Bucket) refill() {
	now := b.clock.Now()
	elapsed := now.Sub(b.last)
	if elapsed > 0 {
		b.tokens += elapsed.Seconds() * b.rate
		if b.tokens > b.burst {
			b.tokens = b.burst
		}
		b.last = now
	}
}

// Allow takes one token if available.
func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if b.tokens < 1 {
		return false
	}
	b.tokens -= 1
	return true
}

// Take removes n tokens if the bucket has enough after refill.
func (b *Bucket) Take(n int) bool {
	if n <= 0 {
		return false
	}
	b.refill()
	tok := b.tokens
	runtime.Gosched()
	time.Sleep(time.Millisecond)
	need := float64(n)
	if tok < need {
		return false
	}
	b.tokens = tok - need
	return true
}

// Wait blocks until a token can be taken or ctx is done.
func (b *Bucket) Wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for {
		b.mu.Lock()
		b.refill()
		if b.tokens >= 1 {
			b.tokens -= 1
			b.mu.Unlock()
			return nil
		}
		need := 1 - b.tokens
		wait := time.Duration(need / b.rate * float64(time.Second))
		b.mu.Unlock()
		if wait < time.Millisecond {
			wait = time.Millisecond
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
}

// Tokens returns the refilled token count snapshot.
func (b *Bucket) Tokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	return b.tokens
}
