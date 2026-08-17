package tokenbucket_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Bz-Lxt/tokenbucket"
)

type holdClock struct {
	now time.Time
}

func (c holdClock) Now() time.Time {
	return c.now
}

func TestAllowDoesNotExceedBurst(t *testing.T) {
	clk := holdClock{now: time.Date(2026, 8, 17, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))}
	b, err := tokenbucket.NewWithClock(10, 1, clk)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	var granted int64
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if b.Allow() {
				atomic.AddInt64(&granted, 1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if granted != 1 {
		t.Fatalf("granted=%d want 1", granted)
	}
}
