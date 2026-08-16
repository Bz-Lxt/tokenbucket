package tokenbucket

import (
	"context"
	"errors"
	"testing"
	"time"
)

type manualClock struct {
	t time.Time
}

func (c *manualClock) Now() time.Time {
	return c.t
}

func (c *manualClock) advance(d time.Duration) {
	c.t = c.t.Add(d)
}

func TestBurstThenDeny(t *testing.T) {
	b, err := New(10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Allow() || !b.Allow() {
		t.Fatal("first two Allow should succeed")
	}
	if b.Allow() {
		t.Fatal("third Allow should fail immediately")
	}
}

func TestAllowAfterClockAdvance(t *testing.T) {
	clk := &manualClock{t: time.Now().In(cst)}
	b, err := NewWithClock(10, 2, clk)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Allow() || !b.Allow() {
		t.Fatal("burst should succeed")
	}
	if b.Allow() {
		t.Fatal("bucket should be empty")
	}
	clk.advance(time.Second)
	if !b.Allow() {
		t.Fatal("Allow should succeed after one second of refill")
	}
}

func TestWaitCanceled(t *testing.T) {
	b, err := New(10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Allow() || !b.Allow() {
		t.Fatal("need empty bucket")
	}
	before := b.Tokens()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = b.Wait(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	after := b.Tokens()
	if after < before-1e-9 {
		t.Fatalf("tokens decreased: before=%v after=%v", before, after)
	}
}

func TestNewInvalidConfig(t *testing.T) {
	_, err := New(0, 1)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("New(0,1) want ErrInvalidConfig, got %v", err)
	}
	_, err = New(1, 0)
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("New(1,0) want ErrInvalidConfig, got %v", err)
	}
}
