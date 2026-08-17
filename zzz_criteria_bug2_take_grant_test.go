package tokenbucket_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Bz-Lxt/tokenbucket"
)

type frozenClock struct {
	t time.Time
}

func (c frozenClock) Now() time.Time {
	return c.t
}

func TestParallelTakeRespectsBurst(t *testing.T) {
	clk := frozenClock{t: time.Date(2026, 8, 17, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))}
	b, err := tokenbucket.NewWithClock(10, 1, clk)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	var granted int32
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			<-start
			if b.Take(1) {
				atomic.AddInt32(&granted, 1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if got := atomic.LoadInt32(&granted); got != 1 {
		t.Fatalf("granted=%d want 1", got)
	}
}
