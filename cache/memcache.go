package cache

import (
	"container/list"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type entry[T any] struct {
	key       string
	value     T
	expiresAt time.Time
}

// LRU is a concurrency-safe bounded in-memory cache with TTL eviction and hit/miss counters.
type LRU[T any] struct {
	mu         sync.Mutex
	maxEntries int
	ttl        time.Duration
	ll         *list.List
	items      map[string]*list.Element
	hits       atomic.Uint64
	misses     atomic.Uint64
}

func NewLRU[T any](maxEntries int, ttl time.Duration) *LRU[T] {
	if maxEntries <= 0 {
		maxEntries = 1024
	}
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return &LRU[T]{
		maxEntries: maxEntries,
		ttl:        ttl,
		ll:         list.New(),
		items:      make(map[string]*list.Element, maxEntries),
	}
}

func (c *LRU[T]) Get(key string) (T, bool) {
	var zero T
	c.mu.Lock()
	el, ok := c.items[key]
	if !ok {
		c.mu.Unlock()
		c.misses.Add(1)
		return zero, false
	}
	e := el.Value.(*entry[T])
	if time.Now().After(e.expiresAt) {
		c.ll.Remove(el)
		delete(c.items, key)
		c.mu.Unlock()
		c.misses.Add(1)
		return zero, false
	}
	c.ll.MoveToFront(el)
	val := e.value
	c.mu.Unlock()
	c.hits.Add(1)
	return val, true
}

func (c *LRU[T]) Set(key string, val T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	exp := time.Now().Add(c.ttl)
	if el, ok := c.items[key]; ok {
		e := el.Value.(*entry[T])
		e.value = val
		e.expiresAt = exp
		c.ll.MoveToFront(el)
		return
	}
	el := c.ll.PushFront(&entry[T]{key: key, value: val, expiresAt: exp})
	c.items[key] = el
	if c.ll.Len() > c.maxEntries {
		oldest := c.ll.Back()
		if oldest != nil {
			c.ll.Remove(oldest)
			delete(c.items, oldest.Value.(*entry[T]).key)
		}
	}
}

func (c *LRU[T]) InvalidatePrefix(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, el := range c.items {
		if strings.HasPrefix(k, prefix) {
			c.ll.Remove(el)
			delete(c.items, k)
		}
	}
}

func (c *LRU[T]) Stats() (hits, misses uint64, size int) {
	c.mu.Lock()
	size = len(c.items)
	c.mu.Unlock()
	return c.hits.Load(), c.misses.Load(), size
}

// CatalogCache holds hot DGIS/SAT/CIE-10/SEPOMEX lookup results in memory (<1ms response).
var CatalogCache = NewLRU[any](2048, 15*time.Minute)
