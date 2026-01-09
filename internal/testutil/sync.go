package testutil

import (
	"errors"
	"testing"
	"time"
)

//--------------------------------------------------------------------------------------|

var (
	// ErrTimeout is returned when a condition is not met within the timeout period
	ErrTimeout = errors.New("timeout waiting for condition")
)

//--------------------------------------------------------------------------------------|

// WaitForCondition polls a condition function until it returns true or timeout occurs.
// This replaces fragile time.Sleep() calls in tests.
//
// Example usage:
//
//	WaitForCondition(t, 1*time.Second, func() bool {
//	    return len(hub.GetOnlineUsers()) == expectedCount
//	})
func WaitForCondition(t *testing.T, timeout time.Duration, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if condition() {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("timeout after %v waiting for condition", timeout)
			}
		}
	}
}

//--------------------------------------------------------------------------------------|

// WaitForConditionWithError is like WaitForCondition but returns an error instead of failing the test.
// Useful when you want to handle the timeout yourself.
func WaitForConditionWithError(timeout time.Duration, condition func() bool) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if condition() {
				return nil
			}
			if time.Now().After(deadline) {
				return ErrTimeout
			}
		}
	}
}

//--------------------------------------------------------------------------------------|

// WaitForChannel waits for a value on a channel or times out.
//
// Example usage:
//
//	msg := WaitForChannel(t, receiver.send, 1*time.Second)
func WaitForChannel[T any](t *testing.T, ch <-chan T, timeout time.Duration) T {
	t.Helper()
	select {
	case val := <-ch:
		return val
	case <-time.After(timeout):
		var zero T
		t.Fatalf("timeout after %v waiting for channel", timeout)
		return zero
	}
}

//--------------------------------------------------------------------------------------|

// DrainChannel removes all pending messages from a channel without blocking.
// Useful for cleaning up status updates before testing specific messages.
//
// Example usage:
//
//	DrainChannel(client.send)
func DrainChannel[T any](ch <-chan T) {
	for {
		select {
		case <-ch:
			// Keep draining
		default:
			return
		}
	}
}
