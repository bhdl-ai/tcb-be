package memcache

import (
	"sync"
	"time"
)

const renewSession = 100
const clearDuration = 5 * time.Minute

type Cache[T any] interface {
	Set(key string, value T)
	SetDuration(key string, value T, dur time.Duration)
	Get(key string) (T, bool)
	GetOrCreate(key string, createFunc func() (T, error)) (T, error)
	Keys() []string
	Delete(key string)
}

type cacheItem[T any] struct {
	Key       string
	Value     T
	ExpiredAt time.Time
}

func (c *cacheItem[T]) Expired() bool {
	return c.ExpiredAt.Before(time.Now())
}

type cache[T any] struct {
	mu              sync.RWMutex
	mem             map[string]*cacheItem[T]
	defaultDuration time.Duration
	empty           T
	session         int
	ticker          *time.Ticker
}

func New[T any](dur time.Duration) Cache[T] {
	ticker := time.NewTicker(clearDuration)
	c := &cache[T]{
		mem:             make(map[string]*cacheItem[T]),
		defaultDuration: dur,
		ticker:          ticker,
	}
	go func() {
		for range ticker.C {
			c.clear()
		}
	}()
	return c
}

func (c *cache[T]) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.session++
	if c.session > renewSession {
		c.session = 0
		newMem := make(map[string]*cacheItem[T])
		for k, v := range c.mem {
			if v.ExpiredAt.After(time.Now()) {
				newMem[k] = v
			}
		}
		c.mem = newMem
		return
	}
	for k, v := range c.mem {
		if v.ExpiredAt.Before(time.Now()) {
			delete(c.mem, k)
		}
	}
}

func (c *cache[T]) Set(key string, value T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mem[key] = &cacheItem[T]{
		Key:       key,
		Value:     value,
		ExpiredAt: time.Now().Add(c.defaultDuration),
	}
}

func (c *cache[T]) SetDuration(key string, value T, dur time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mem[key] = &cacheItem[T]{
		Key:       key,
		Value:     value,
		ExpiredAt: time.Now().Add(dur),
	}
}

func (c *cache[T]) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.mem[key]; !ok {
		return
	}
	delete(c.mem, key)
}

func (c *cache[T]) Get(key string) (T, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	item, ok := c.mem[key]
	if !ok {
		return c.empty, false
	}
	if item.Expired() {
		return c.empty, false
	}
	return item.Value, true
}

func (c *cache[T]) GetOrCreate(key string, createFunc func() (T, error)) (T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.mem[key]
	if ok && !item.Expired() {
		return item.Value, nil
	}
	value, err := createFunc()
	if err != nil {
		return c.empty, err
	}
	c.mem[key] = &cacheItem[T]{
		Key:       key,
		Value:     value,
		ExpiredAt: time.Now().Add(c.defaultDuration),
	}
	return value, nil
}

func (c *cache[T]) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	keys := make([]string, 0, len(c.mem))
	for k, v := range c.mem {
		if v.Expired() {
			continue
		}
		keys = append(keys, k)
	}
	return keys
}
