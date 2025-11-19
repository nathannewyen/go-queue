# go-queue

An in-memory message queue library for Go with priority queue and consumer support.

## Features

- Thread-safe FIFO queue
- Priority queue with heap
- Message consumers with handlers
- Multi-queue broker
- Configurable queue size limits

## Installation

```bash
go get github.com/nathannewyen/go-queue
```

## Usage

### Basic Queue

```go
q := queue.New("tasks")
q.Push("task 1")
q.Push("task 2")

msg, _ := q.Pop()
fmt.Println(msg.Payload)
```

### Priority Queue

```go
pq := queue.NewPriorityQueue("priority")
pq.Push("low", 1)
pq.Push("high", 10)

msg, _ := pq.Pop() // Returns "high" first
```

### Consumer

```go
consumer := queue.NewConsumer(q, func(msg *queue.Message) error {
    fmt.Println("Processing:", msg.Payload)
    return nil
})
consumer.Start()
defer consumer.Stop()
```

### Broker

```go
broker := queue.NewBroker()
broker.Publish("emails", "test@example.com")
broker.Publish("notifications", "alert")

stats := broker.Stats()
```

## License

MIT
