package logger

import "sync"

type RingBuffer struct {
	mu       sync.RWMutex
	capacity int
	entries  []string
}

func NewRingBuffer(capacity int) *RingBuffer {
	return &RingBuffer{
		capacity: capacity,
		entries:  make([]string, 0, capacity),
	}
}

func (r *RingBuffer) Append(entry string) {
	if entry == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	r.entries = append(r.entries, entry)
	if len(r.entries) > r.capacity {
		r.entries = r.entries[len(r.entries)-r.capacity:]
	}
}

func (r *RingBuffer) Entries() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]string, len(r.entries))
	copy(out, r.entries)
	return out
}
