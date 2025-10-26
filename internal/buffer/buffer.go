package buffer

import (
	"errors"
	"sync"
)

type Buffer struct {
	size     int
	capacity int
	mu       sync.Mutex
}

func New(capacity int) *Buffer {
	return &Buffer{
		size:     0,
		capacity: capacity,
	}
}

func (b *Buffer) TryAdd() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.size >= b.capacity {
		return errors.New("buffer full")
	}

	b.size++
	return nil
}

func (b *Buffer) Remove() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.size == 0 {
		return errors.New("buffer empty")
	}

	b.size--
	return nil
}

func (b *Buffer) Size() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.size
}

func (b *Buffer) IsFull() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.size >= b.capacity
}

func (b *Buffer) Capacity() int {
	return b.capacity
}
