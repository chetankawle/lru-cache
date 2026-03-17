

This implementation provides a **generic, thread-safe Least Recently Used (LRU) cache** in Go using Go 1.25.6 features.

It supports:

* **O(1)** average time complexity for `Get` and `Put`
* **Automatic eviction** of least recently used items
* **Type safety** via Go generics (`[K comparable, V any]`)
* **Concurrent access** using synchronization primitives
* **Structured logging** using `log/slog`

---

## Design Architecture

### Core Data Structures

#### 1. Hash Map (`map[K]*list.Element`)

* Stores mapping from key → linked list node
* Enables **O(1) lookup**

#### 2. Doubly Linked List (`container/list`)

* Maintains **usage order**
* Front = Most Recently Used (MRU)
* Back = Least Recently Used (LRU)
* Supports:

  * O(1) insert
  * O(1) delete
  * O(1) move-to-front

#### 3. Pair Struct

```go
type Pair[K comparable, V any] struct {
	key   K
	value V
}
```

* Stored inside linked list nodes
* Keeps both key and value for eviction handling

---

## LRU Eviction Strategy

* On every `Get`, the accessed item is moved to the **front**
* On `Put`:

  * If key exists → update value and move to front
  * If capacity reached:

    * Remove item from **back (LRU)**
    * Delete from map
    * Insert new item at front

---

## Thread Safety

### Synchronization Strategy: `sync.RWMutex`

* `Put()` → uses `Lock()` (write lock)
* `Get()` → uses `Lock()` (since it mutates order)
* `Len()` → uses `RLock()` (read-only operation)

### Why `RWMutex`?

* Allows multiple concurrent readers (`Len`)
* Ensures exclusive access for writes (`Put`, `Get`)
* Provides a balance between **performance and simplicity**

### Why not Channels?

* Channels are better suited for **communication between goroutines**
* This cache is a **shared mutable state problem**
* Mutex-based design is:

  * Simpler
  * More efficient
  * More idiomatic for this use case

---

## Logging

* Uses Go’s structured logging via `log/slog`
* Logs:

  * Cache creation
  * Cache hits/misses
  * Insertions
  * Updates
  * Evictions

Example:

```go
logger.Info("evicted LRU item", slog.Any("key-val", pair))
```

This improves:

* Observability
* Debugging
* Production monitoring readiness

---

## API Design

```go
NewLRU[K comparable, V any](capacity int) (*LRUCache[K, V], error)
Get(key K) (V, bool)
Put(key K, value V)
Len() int
```

### Notes:

* Constructor returns `(cache, error)` for safe initialization
* `Get` returns `(value, bool)` to indicate existence
* Fully generic → reusable across types

---

## Time Complexity

Get and Put O(1)

---

## Production Scaling Considerations

To scale this cache for high-throughput systems:

### 1. Sharding (Highly Recommended)

* Split cache into multiple shards (e.g., 16/32)
* Each shard has its own lock
* Reduces loc
