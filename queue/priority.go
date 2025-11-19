package queue

import (
	"container/heap"
	"sync"
)

// PriorityMessage extends Message with priority
type PriorityMessage struct {
	Message
	Priority int
	index    int
}

// PriorityQueue is a priority-based queue
type PriorityQueue struct {
	name  string
	items priorityHeap
	mutex sync.RWMutex
}

// priorityHeap implements heap.Interface
type priorityHeap []*PriorityMessage

func (h priorityHeap) Len() int { return len(h) }

func (h priorityHeap) Less(i, j int) bool {
	return h[i].Priority > h[j].Priority
}

func (h priorityHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *priorityHeap) Push(x interface{}) {
	n := len(*h)
	item := x.(*PriorityMessage)
	item.index = n
	*h = append(*h, item)
}

func (h *priorityHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*h = old[0 : n-1]
	return item
}

// NewPriorityQueue creates a new priority queue
func NewPriorityQueue(name string) *PriorityQueue {
	pq := &PriorityQueue{
		name:  name,
		items: make(priorityHeap, 0),
	}
	heap.Init(&pq.items)
	return pq
}

// Push adds a message with priority
func (pq *PriorityQueue) Push(payload interface{}, priority int) *PriorityMessage {
	pq.mutex.Lock()
	defer pq.mutex.Unlock()

	msg := &PriorityMessage{
		Message: Message{
			ID:      generateID(),
			Payload: payload,
		},
		Priority: priority,
	}

	heap.Push(&pq.items, msg)
	return msg
}

// Pop removes and returns highest priority message
func (pq *PriorityQueue) Pop() (*PriorityMessage, error) {
	pq.mutex.Lock()
	defer pq.mutex.Unlock()

	if pq.items.Len() == 0 {
		return nil, ErrQueueEmpty
	}

	return heap.Pop(&pq.items).(*PriorityMessage), nil
}

// Size returns queue size
func (pq *PriorityQueue) Size() int {
	pq.mutex.RLock()
	defer pq.mutex.RUnlock()
	return pq.items.Len()
}
