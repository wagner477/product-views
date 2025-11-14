package queue

import (
	"context"

	"github.com/wagner477/product-views/internal/domain"
)

type EventQueue struct {
	ch chan domain.ProductView
}

func NewEventQueue(bufferSize int) *EventQueue {
	return &EventQueue{
		ch: make(chan domain.ProductView, bufferSize),
	}
}

func (q *EventQueue) Enqueue(view domain.ProductView) bool {
	select {
	case q.ch <- view:
		return true
	default:
		return false
	}
}

func (q *EventQueue) StartWorkers(
	ctx context.Context,
	n int,
	handler func(context.Context, domain.ProductView),
) {
	for i := 0; i < n; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case evt := <-q.ch:
					handler(ctx, evt)
				}
			}
		}()
	}
}
