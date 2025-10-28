package eventbus

import "sync"

type Event struct {
	Type string
	Data interface{}
}

type Handler func(event Event)

type Bus struct {
	subscribers map[string][]Handler
	mu          sync.RWMutex
}

func New() *Bus {
	return &Bus{
		subscribers: make(map[string][]Handler),
	}
}

func (b *Bus) Subscribe(eventType string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[eventType] = append(b.subscribers[eventType], handler)
}

// Publish sends an event to all subscribers of that type
func (b *Bus) Publish(eventType string, data any) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if handlers, ok := b.subscribers[eventType]; ok {
		for _, h := range handlers {
			// Run asynchronously so one slow subscriber doesn't block others
			go h(Event{Type: eventType, Data: data})
		}
	}
}
