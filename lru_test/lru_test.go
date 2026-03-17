package lru_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/chetankawle/lru-cache/lru"
	"github.com/stretchr/testify/assert"
)

func TestNewLRU_InvalidCapacity(t *testing.T) {
	_, err := lru.NewLRU[string, int](0)
	assert.ErrorIs(t, err, errors.New("lru: capacity must be greater than zero"))

	_, err = lru.NewLRU[string, int](-1)
	assert.ErrorIs(t, err, errors.New("lru: capacity must be greater than zero"))
}

func TestPutAndGet(t *testing.T) {
	c, _ := lru.NewLRU[string, int](5)

	c.Put("a", 1)
	c.Put("b", 2)

	v, ok := c.Get("a")
	assert.True(t, ok)
	assert.Equal(t, 1, v)

	_, ok = c.Get("missing")
	assert.False(t, ok)
}

func TestPut_UpdateExisting(t *testing.T) {
	c, _ := lru.NewLRU[string, int](5)

	c.Put("x", 10)
	c.Put("x", 99)

	v, ok := c.Get("x")
	assert.True(t, ok)
	assert.Equal(t, 99, v)
	assert.Equal(t, 1, c.Len())
}

func TestEviction_LRUOrder(t *testing.T) {
	// capacity 3: insert a, b, c — then insert d — expects a evicted.
	c, _ := lru.NewLRU[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)

	// Access "a" so it becomes MRU; now LRU is "b".
	c.Get("a")

	c.Put("d", 4) // should evict "b"

	_, ok := c.Get("b")
	assert.False(t, ok, "b should have been evicted")

	_, ok = c.Get("a")
	assert.True(t, ok, "a should still be present")
}

func TestEviction_ExactCapacity(t *testing.T) {
	c, _ := lru.NewLRU[int, int](2)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(3, 3) // evicts 1

	_, ok := c.Get(1)
	assert.False(t, ok)
	assert.Equal(t, 2, c.Len())
}

func TestGenericTypes(t *testing.T) {
	// int → struct
	type User struct{ Name string }
	c, _ := lru.NewLRU[int, User](3)
	c.Put(1, User{"Alice"})
	c.Put(2, User{"Bob"})

	u, ok := c.Get(1)
	assert.True(t, ok)
	assert.Equal(t, "Alice", u.Name)
	fmt.Println("completed")
}

func TestConcurrentEviction_NoDataRace(t *testing.T) {
	// Small cache flooded by many writers — stress-tests eviction under lock.
	c, _ := lru.NewLRU[int, int](10)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				c.Put(id*100+j, j)
				c.Get(id*100 + j)
			}
		}(i)
	}
	wg.Wait()
}
