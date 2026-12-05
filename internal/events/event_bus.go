// Package events содержит шину событий.
package events

import (
	"github.com/alexander-pogorelov/go-basic-homeworks/internal/model"
)

// EventBus — шина событий.
type EventBus struct {
	events chan model.Event
	done   chan struct{}
}

// NewEventBus создаёт шину.
func NewEventBus(buffer int) *EventBus {
	return &EventBus{
		events: make(chan model.Event, buffer),
		done:   make(chan struct{}),
	}
}

// EventChannel — канал событий для чтения в select.
func (b *EventBus) EventChannel() <-chan model.Event {
	return b.events
}

// Emit отправляет событие в шину.
func (b *EventBus) Emit(event model.Event) {
	b.events <- event
}

// Close закрывает канал событий. Вызывать ОДИН раз.
func (b *EventBus) Close() {
	close(b.events)
}
