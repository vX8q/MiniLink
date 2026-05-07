package cache

import (
	"testing"
	"time"
)

func TestMemoryCache_SetAndGet(t *testing.T) {
	c := NewMemoryCache(10, time.Second)
	c.Set("abc123", "https://example.com")

	got, ok := c.Get("abc123")
	if !ok {
		t.Fatal("expected value to exist in cache")
	}
	if got != "https://example.com" {
		t.Fatalf("expected cached url to be https://example.com, got %s", got)
	}
}

func TestMemoryCache_ExpiredEntry(t *testing.T) {
	c := NewMemoryCache(10, 20*time.Millisecond)
	c.Set("abc123", "https://example.com")

	time.Sleep(30 * time.Millisecond)

	_, ok := c.Get("abc123")
	if ok {
		t.Fatal("expected entry to expire")
	}
}

func TestMemoryCache_RespectsLimit(t *testing.T) {
	c := NewMemoryCache(1, time.Second)
	c.Set("first", "https://first.example")
	c.Set("second", "https://second.example")

	_, firstOK := c.Get("first")
	_, secondOK := c.Get("second")

	if !firstOK {
		t.Fatal("expected first item to stay in cache")
	}
	if secondOK {
		t.Fatal("expected second item to be rejected because of limit")
	}
}
