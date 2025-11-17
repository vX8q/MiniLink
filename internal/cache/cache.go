package cache

import (
	"sync"
	"time"
)

type Entry struct {
	URL       string
	ExpiresAt time.Time
}

type MemoryCache struct {
	mu    sync.RWMutex
	data  map[string]Entry
	ttl   time.Duration
	limit int
}

func NewMemoryCache(limit int, ttl time.Duration) *MemoryCache {
	c := &MemoryCache{
		data:  make(map[string]Entry),
		ttl:   ttl,
		limit: limit,
	}
	go c.janitor()
	return c
}

func (c *MemoryCache) janitor() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		c.mu.Lock()
		for k, v := range c.data {
			if v.ExpiresAt.Before(now) {
				delete(c.data, k)
			}
		}
		c.mu.Unlock()
	}
}

func (c *MemoryCache) Set(code, url string) {
	c.mu.Lock()
	if len(c.data) >= c.limit {
		c.mu.Unlock()
		return
	}
	c.data[code] = Entry{URL: url, ExpiresAt: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

func (c *MemoryCache) Get(code string) (string, bool) {
	c.mu.RLock()
	e, ok := c.data[code]
	c.mu.RUnlock()
	if !ok {
		return "", false
	}
	if time.Now().After(e.ExpiresAt) {
		c.mu.Lock()
		delete(c.data, code)
		c.mu.Unlock()
		return "", false
	}
	return e.URL, true
}
