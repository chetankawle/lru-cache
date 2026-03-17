package lru

import (
	"container/list"
	"errors"
	"log/slog"
	"sync"
)

type Pair[K comparable, V any] struct {
	key   K
	value V
}

type LRUCache[K comparable, V any] struct {
	mu       sync.RWMutex
	capacity int
	ll       *list.List
	items    map[K]*list.Element
	logger   *slog.Logger
}

func NewLRU[K comparable, V any](capacity int) (*LRUCache[K, V], error) {
	if capacity <= 0 {
		return nil, errors.New("lru: capacity must be greater than zero")
	}

	logger := slog.Default().With(slog.String("component", "lru-cache"))

	logger.Info("creating new LRU cache", slog.Int("capacity", capacity))

	return &LRUCache[K, V]{
		capacity: capacity,
		items:    make(map[K]*list.Element, capacity),
		ll:    list.New(),
		logger:   logger,
	}, nil
}

func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	element, ok := c.items[key]
	if !ok {
		c.logger.Debug("cache miss", slog.Any("key", key))
		var zero V
		return zero, false
	}

	// Promote to front (most recently used).
	c.ll.MoveToFront(element)
	e := element.Value.(*Pair[K, V])

	c.logger.Debug("cache hit", slog.Any("key", key))
	return e.value, true
}

func (c *LRUCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Update existing entry.
	if element, ok := c.items[key]; ok {
		c.ll.MoveToFront(element)
		element.Value.(*Pair[K, V]).value = value
		c.logger.Debug("cache update", slog.Any("key", key))
		return
	}

	// Evict LRU item if we are at capacity.
	if c.ll.Len() >= c.capacity {

		lastelement := c.ll.Back()
		ele:= lastelement.Value.(*Pair[K,V])
		if lastelement == nil {
			return
		}
		c.ll.Remove(lastelement)
		delete(c.items, lastelement.Value.(*Pair[K, V]).key)
		
		c.logger.Info("evicted LRU item",
			slog.Any("key-val", *ele),
			slog.Int("capacity", c.capacity),
		)

	}

	// Insert new entry at the front.
	e := &Pair[K, V]{key: key, value: value}
	el := c.ll.PushFront(e)
	c.items[key] = el
	// c.capacity--

	c.logger.Debug("cache insert",
		slog.Any("key", key),
		slog.Int("len", c.ll.Len()),
		slog.Int("capacity", c.capacity),
	)
}

func (c *LRUCache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ll.Len()
}


