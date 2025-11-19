package main

import (
	"fmt"
	"time"

	"github.com/nathannewyen/go-queue/queue"
)

func main() {
	// Basic queue usage
	fmt.Println("=== Basic Queue ===")
	q := queue.New("tasks")

	q.Push("task 1")
	q.Push("task 2")
	q.Push("task 3")

	fmt.Printf("Queue size: %d\n", q.Size())

	msg, _ := q.Pop()
	fmt.Printf("Popped: %v\n", msg.Payload)

	// Priority queue
	fmt.Println("\n=== Priority Queue ===")
	pq := queue.NewPriorityQueue("priority-tasks")

	pq.Push("low priority", 1)
	pq.Push("high priority", 10)
	pq.Push("medium priority", 5)

	for pq.Size() > 0 {
		msg, _ := pq.Pop()
		fmt.Printf("Priority %d: %v\n", msg.Priority, msg.Payload)
	}

	// Consumer
	fmt.Println("\n=== Consumer ===")
	workQueue := queue.New("work")

	consumer := queue.NewConsumer(workQueue, func(msg *queue.Message) error {
		fmt.Printf("Processing: %v\n", msg.Payload)
		return nil
	})

	consumer.Start()

	workQueue.Push("job 1")
	workQueue.Push("job 2")

	time.Sleep(500 * time.Millisecond)
	consumer.Stop()

	// Broker
	fmt.Println("\n=== Broker ===")
	broker := queue.NewBroker()

	broker.Publish("emails", "email1@test.com")
	broker.Publish("emails", "email2@test.com")
	broker.Publish("notifications", "notify1")

	fmt.Printf("Queues: %v\n", broker.ListQueues())
	fmt.Printf("Stats: %v\n", broker.Stats())

	fmt.Println("\nExamples completed!")
}
