package notify

import "sync"

// Queue is a minimal generic FIFO queue with bounded capacity. The point
// of this file is to exercise Go generics (1.18+) in a real-looking
// structure — the RepoMapper should notice the type parameter.
type Queue[T any] struct {
	mu    sync.Mutex
	items []T
	cap   int
}

// NewQueue constructs a Queue with the given capacity. Capacity <= 0
// means unbounded.
func NewQueue[T any](capacity int) *Queue[T] {
	return &Queue[T]{cap: capacity}
}

// Push returns false if the queue is full (bounded) and true otherwise.
func (q *Queue[T]) Push(item T) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.cap > 0 && len(q.items) >= q.cap {
		return false
	}
	q.items = append(q.items, item)
	return true
}

// Pop returns the oldest item (and true) or the zero value (and false)
// when empty.
func (q *Queue[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var zero T
	if len(q.items) == 0 {
		return zero, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

// Len returns the current item count.
func (q *Queue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.items)
}
