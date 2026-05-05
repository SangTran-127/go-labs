package main

import (
	"container/list"
	"sync"
)

type Channel[T any] struct {
	// for producer
	capacity *Semaphore
	// for consumer
	size   *Semaphore
	mu     sync.Mutex
	buffer *list.List
}

func NewChannel[T any](capacity int) *Channel[T] {
	return &Channel[T]{
		capacity: NewSemaphore(capacity),
		size:     NewSemaphore(0),
		buffer:   list.New(),
	}
}

func (c *Channel[T]) Send(message T) {
	// Block the goroutine if buffer is full
	// Otherwise, safely add the Message to buffer
	// If any Receiver goroutines are blocked,
	// waiting for the messages, resume one of them
	c.capacity.Accquire()
	c.mu.Lock()
	c.buffer.PushBack(message)
	c.mu.Unlock()
	c.size.Release()

}

func (c *Channel[T]) Receive() T {
	c.size.Accquire()

	c.mu.Lock()
	front := c.buffer.Front()
	v := c.buffer.Remove(front).(T)

	c.mu.Unlock()

	c.capacity.Release()

	return v
}
