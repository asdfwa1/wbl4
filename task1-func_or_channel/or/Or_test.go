package or

import (
	"testing"
	"time"
)

// Функция создания канала, который закроется через указанное время
var sig = func(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func TestOr_EmptyChannels(t *testing.T) {
	result := Or()
	select {
	case <-result:
		t.Log("Empty channels: channel closed immediately - OK")
	case <-time.After(100 * time.Millisecond):
		t.Error("Empty channels: channel should close immediately")
	}
}

func TestOr_SingleChannel(t *testing.T) {
	start := time.Now()
	<-Or(sig(50 * time.Millisecond))
	end := time.Since(start)

	if end < 45*time.Millisecond || end > 70*time.Millisecond {
		t.Errorf("Single channel: expected ~50ms delay, got %v", end)
	}
}

func TestOr_TwoChannels(t *testing.T) {
	start := time.Now()
	<-Or(
		sig(100*time.Millisecond),
		sig(50*time.Millisecond),
	)
	end := time.Since(start)

	if end < 45*time.Millisecond || end > 70*time.Millisecond {
		t.Errorf("Two channels: expected ~50ms delay, got %v", end)
	}
}

func TestOr_MultipleChannels(t *testing.T) {
	start := time.Now()
	<-Or(
		sig(2*time.Hour),
		sig(1*time.Hour),
		sig(50*time.Millisecond),
		sig(30*time.Minute),
		sig(5*time.Minute),
	)
	end := time.Since(start)

	if end < 45*time.Millisecond || end > 70*time.Millisecond {
		t.Errorf("Multiple channels: expected ~50ms delay, got %v", end)
	}
}

func TestOr_AllChannelsClosed(t *testing.T) {
	ch1 := make(chan interface{})
	ch2 := make(chan interface{})
	ch3 := make(chan interface{})

	close(ch1)
	close(ch2)
	close(ch3)

	result := Or(ch1, ch2, ch3)
	select {
	case <-result:
		t.Log("All channels closed: result channel closed immediately - OK")
	case <-time.After(100 * time.Millisecond):
		t.Error("All channels closed: result channel should close immediately")
	}
}

func TestOr_RecursiveBehavior(t *testing.T) {
	channels := []<-chan interface{}{
		sig(2 * time.Hour),
		sig(1 * time.Hour),
		sig(30 * time.Minute),
		sig(20 * time.Minute),
		sig(10 * time.Minute),
		sig(5 * time.Minute),
		sig(2 * time.Minute),
		sig(20 * time.Millisecond),
		sig(1 * time.Minute),
		sig(30 * time.Second),
	}

	start := time.Now()
	<-Or(channels...)
	elapsed := time.Since(start)

	if elapsed < 15*time.Millisecond || elapsed > 40*time.Millisecond {
		t.Errorf("Recursive behavior: expected ~20ms delay, got %v", elapsed)
	}
}

func TestOr_MixedFastChannels(t *testing.T) {
	start := time.Now()
	<-Or(
		sig(20*time.Millisecond),
		sig(15*time.Millisecond),
		sig(18*time.Millisecond),
	)
	elapsed := time.Since(start)

	if elapsed < 13*time.Millisecond || elapsed > 17*time.Millisecond {
		t.Errorf("Mixed fast channels: expected ~15ms delay, got %v", elapsed)
	}
}
