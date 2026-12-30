package llmpool

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// Inside synctest the clock moves only when all goroutines block. Exercise
// both sides of the exact expiry without waiting for a real cooldown.
func checkCooldown(t *testing.T, reg *Registry, want time.Duration) {
	t.Helper()
	if got := time.Until(reg.Get(1).OpenUntil); got != want {
		t.Fatalf("cooldown = %v, want %v", got, want)
	}
	time.Sleep(want - time.Nanosecond)
	if !reg.IsOpen(1) {
		t.Fatalf("breaker closed before %v elapsed", want)
	}
	time.Sleep(time.Nanosecond)
	if reg.IsOpen(1) {
		t.Fatalf("breaker still open at %v", want)
	}
}

// A configured soft-trip threshold replaces the default: two transient failures
// are enough, and the fixed cooldown replaces the 1/5/30min ladder.
func TestSetPolicyOverridesThresholdAndCooldown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reg := NewRegistry(nil, nil)
		reg.SetPolicy(2, 90*time.Second)
		if reg.Trip(1, "429", false) {
			t.Fatal("tripped on the first transient failure, want the second")
		}
		if !reg.Trip(1, "429", false) {
			t.Fatal("should trip on transient failure #2")
		}
		checkCooldown(t, reg, 90*time.Second)
		// Every later trip keeps the same fixed window.
		reg.Trip(1, "429", true)
		checkCooldown(t, reg, 90*time.Second)
	})
}

// A negative threshold turns off soft tripping entirely: transient failures never
// open the breaker, deterministic ones still do immediately.
func TestSetPolicyDisablesSoftTrip(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reg := NewRegistry(nil, nil)
		reg.SetPolicy(-1, 0)
		for i := range 10 {
			if reg.Trip(1, "429", false) {
				t.Fatalf("transient failure #%d tripped the breaker, want never", i+1)
			}
		}
		if reg.IsOpen(1) {
			t.Fatal("breaker should stay closed for transient failures")
		}
		if !reg.Trip(1, "no credit", true) {
			t.Fatal("a hard failure must still trip immediately")
		}
		checkCooldown(t, reg, time.Minute)
	})
}

// Repeated 429 trips never escalate past one minute: a rate limit refills on
// the quota window, so the 5min/30min rungs would only shrink the failover
// chain during the saturation the pool's retry ladder is waiting out.
func TestRateLimitTripsStayCappedAtOneMinute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reg := NewRegistry(nil, nil)
		err429 := errors.New(`openai: status 429: {"status":429,"title":"Too Many Requests"}`)
		trip := func() {
			t.Helper()
			for i := 0; i < softTripAfter; i++ {
				reg.RecordCall(context.Background(), 1, false, false, err429)
			}
			if !reg.IsOpen(1) {
				t.Fatal("breaker should be open after consecutive 429s")
			}
		}
		trip()
		checkCooldown(t, reg, time.Minute)
		// Second trip: the ladder alone would give 5 minutes.
		trip()
		checkCooldown(t, reg, time.Minute)
	})
}

// The zero policy is the historical behaviour: 3 transient failures, ladder cooldown.
func TestZeroPolicyKeepsDefaults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reg := NewRegistry(nil, nil)
		reg.SetPolicy(0, 0)
		for i := 1; i < softTripAfter; i++ {
			if reg.Trip(1, "429", false) {
				t.Fatalf("tripped after %d transient failures, want %d", i, softTripAfter)
			}
		}
		if !reg.Trip(1, "429", false) {
			t.Fatalf("should trip on failure #%d", softTripAfter)
		}
		checkCooldown(t, reg, time.Minute)
	})
}
