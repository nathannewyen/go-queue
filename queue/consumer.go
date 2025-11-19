package queue

import (
	"sync"
	"time"
)

// Handler processes queue messages
type Handler func(msg *Message) error

// Consumer consumes messages from a queue
type Consumer struct {
	queue       *Queue
	handler     Handler
	stopChan    chan bool
	running     bool
	mutex       sync.Mutex
	pollInterval time.Duration
}

// NewConsumer creates a new consumer for a queue
func NewConsumer(queue *Queue, handler Handler) *Consumer {
	return &Consumer{
		queue:        queue,
		handler:      handler,
		stopChan:     make(chan bool),
		pollInterval: 100 * time.Millisecond,
	}
}

// WithPollInterval sets the polling interval
func (c *Consumer) WithPollInterval(interval time.Duration) *Consumer {
	c.pollInterval = interval
	return c
}

// Start begins consuming messages
func (c *Consumer) Start() {
	c.mutex.Lock()
	if c.running {
		c.mutex.Unlock()
		return
	}
	c.running = true
	c.mutex.Unlock()

	go c.consume()
}

// consume is the main consumer loop
func (c *Consumer) consume() {
	ticker := time.NewTicker(c.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			return
		case <-ticker.C:
			msg, err := c.queue.Pop()
			if err == nil {
				c.handler(msg)
			}
		}
	}
}

// Stop stops the consumer
func (c *Consumer) Stop() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.running {
		c.stopChan <- true
		c.running = false
	}
}

// IsRunning returns true if consumer is running
func (c *Consumer) IsRunning() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.running
}
