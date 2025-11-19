package queue

import (
	"sync"
)

// Broker manages multiple queues
type Broker struct {
	queues map[string]*Queue
	mutex  sync.RWMutex
}

// NewBroker creates a new message broker
func NewBroker() *Broker {
	return &Broker{
		queues: make(map[string]*Queue),
	}
}

// CreateQueue creates a new queue
func (b *Broker) CreateQueue(name string) *Queue {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if q, exists := b.queues[name]; exists {
		return q
	}

	q := New(name)
	b.queues[name] = q
	return q
}

// GetQueue retrieves a queue by name
func (b *Broker) GetQueue(name string) (*Queue, bool) {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	q, exists := b.queues[name]
	return q, exists
}

// DeleteQueue removes a queue
func (b *Broker) DeleteQueue(name string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	delete(b.queues, name)
}

// ListQueues returns all queue names
func (b *Broker) ListQueues() []string {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	names := make([]string, 0, len(b.queues))
	for name := range b.queues {
		names = append(names, name)
	}
	return names
}

// Publish sends a message to a queue
func (b *Broker) Publish(queueName string, payload interface{}) (*Message, error) {
	q, exists := b.GetQueue(queueName)
	if !exists {
		q = b.CreateQueue(queueName)
	}
	return q.Push(payload)
}

// Stats returns broker statistics
func (b *Broker) Stats() map[string]int {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	stats := make(map[string]int)
	for name, q := range b.queues {
		stats[name] = q.Size()
	}
	return stats
}
