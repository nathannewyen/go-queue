package queue

import (
	"sync"
)

// Message represents a queue message
type Message struct {
	ID      string
	Payload interface{}
	Headers map[string]string
}

// Queue is a thread-safe in-memory message queue
type Queue struct {
	name     string
	messages []Message
	mutex    sync.RWMutex
	maxSize  int
}

// New creates a new Queue
func New(name string) *Queue {
	return &Queue{
		name:     name,
		messages: make([]Message, 0),
		maxSize:  0,
	}
}

// NewWithMaxSize creates a queue with size limit
func NewWithMaxSize(name string, maxSize int) *Queue {
	return &Queue{
		name:     name,
		messages: make([]Message, 0),
		maxSize:  maxSize,
	}
}

// Name returns the queue name
func (q *Queue) Name() string {
	return q.name
}

// Size returns the number of messages in queue
func (q *Queue) Size() int {
	q.mutex.RLock()
	defer q.mutex.RUnlock()
	return len(q.messages)
}

// IsEmpty returns true if queue is empty
func (q *Queue) IsEmpty() bool {
	return q.Size() == 0
}

// IsFull returns true if queue is at max size
func (q *Queue) IsFull() bool {
	if q.maxSize == 0 {
		return false
	}
	return q.Size() >= q.maxSize
}
