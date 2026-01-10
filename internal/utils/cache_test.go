// Package utils provides common helper functions and utilities used across the application,
// including caching, database transaction management, and environment variable handling.
package utils

import (
	"testing"
	"time"
)

//--------------------------------------------------------------------------------------|

// TestCache verifies the functionality of the in-memory cache, including setting values,
// retrieving values, handling expiration, deletion, and clearing the cache.
func TestCache(t *testing.T) {
	c := NewCache()

	t.Run("Set and Get", func(t *testing.T) {
		c.Set("key1", "value1", 100*time.Millisecond)
		val, found := c.Get("key1")
		if !found {
			t.Errorf("expected to find key1")
		}
		if val != "value1" {
			t.Errorf("expected value1, got %v", val)
		}
	})

	t.Run("Expiration", func(t *testing.T) {
		c.Set("exp_key", "exp_value", 10*time.Millisecond)
		time.Sleep(20 * time.Millisecond)
		_, found := c.Get("exp_key")
		if found {
			t.Errorf("expected exp_key to be expired")
		}
	})

	t.Run("Delete", func(t *testing.T) {
		c.Set("del_key", "del_value", 1*time.Hour)
		c.Delete("del_key")
		_, found := c.Get("del_key")
		if found {
			t.Errorf("expected del_key to be deleted")
		}
	})

	t.Run("Clear", func(t *testing.T) {
		c.Set("k1", "v1", 1*time.Hour)
		c.Set("k2", "v2", 1*time.Hour)
		c.Clear()
		if len(c.items) != 0 {
			t.Errorf("expected cache to be empty after Clear()")
		}
	})

	t.Run("Get Non-existent", func(t *testing.T) {
		_, found := c.Get("missing")
		if found {
			t.Errorf("expected missing key not to be found")
		}
	})
}
