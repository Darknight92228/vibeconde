package ringbuffer

import "sync"

// RingBuffer is a thread-safe fixed-size circular buffer for strings.
type RingBuffer struct {
	mu       sync.RWMutex
	buffer   []string
	capacity int
	head     int // Next write position
	count    int // Number of elements
}

// New creates a new RingBuffer with the given capacity.
func New(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = 1000
	}
	return &RingBuffer{
		buffer:   make([]string, capacity),
		capacity: capacity,
	}
}

// Write adds a string to the buffer.
// If the buffer is full, the oldest entry is overwritten.
func (r *RingBuffer) Write(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.buffer[r.head] = s
	r.head = (r.head + 1) % r.capacity
	if r.count < r.capacity {
		r.count++
	}
}

// Lines returns the last n lines from the buffer in order.
// If n <= 0 or n > count, returns all available lines.
func (r *RingBuffer) Lines(n int) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if n <= 0 || n > r.count {
		n = r.count
	}

	if n == 0 {
		return nil
	}

	result := make([]string, n)

	// Calculate the starting position for the last n elements
	// head points to the next write position, so head-1 is the most recent
	start := (r.head - n + r.capacity) % r.capacity

	for i := 0; i < n; i++ {
		idx := (start + i) % r.capacity
		result[i] = r.buffer[idx]
	}

	return result
}

// All returns all lines in the buffer in order.
func (r *RingBuffer) All() []string {
	return r.Lines(0)
}

// Count returns the number of lines currently in the buffer.
func (r *RingBuffer) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.count
}

// Clear removes all entries from the buffer.
func (r *RingBuffer) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.head = 0
	r.count = 0
}
