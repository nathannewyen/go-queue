package queue

import (
	"errors"
	"github.com/google/uuid"
)

var (
	ErrQueueFull  = errors.New("queue is full")
	ErrQueueEmpty = errors.New("queue is empty")
)

// Push adds a message to the end of the queue
func (q *Queue) Push(payload interface{}) (*Message, error) {
	return q.PushWithHeaders(payload, nil)
}

// PushWithHeaders adds a message with custom headers
func (q *Queue) PushWithHeaders(payload interface{}, headers map[string]string) (*Message, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.maxSize > 0 && len(q.messages) >= q.maxSize {
		return nil, ErrQueueFull
	}

	msg := Message{
		ID:      generateID(),
		Payload: payload,
		Headers: headers,
	}

	q.messages = append(q.messages, msg)
	return &msg, nil
}

// Pop removes and returns the first message
func (q *Queue) Pop() (*Message, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if len(q.messages) == 0 {
		return nil, ErrQueueEmpty
	}

	msg := q.messages[0]
	q.messages = q.messages[1:]
	return &msg, nil
}

// Peek returns the first message without removing it
func (q *Queue) Peek() (*Message, error) {
	q.mutex.RLock()
	defer q.mutex.RUnlock()

	if len(q.messages) == 0 {
		return nil, ErrQueueEmpty
	}

	return &q.messages[0], nil
}

// Clear removes all messages from the queue
func (q *Queue) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.messages = make([]Message, 0)
}

// generateID creates a unique message ID
func generateID() string {
	return uuid.New().String()
}
