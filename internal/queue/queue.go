package queue

import "context"

type Queue interface {
	Enqueue(ctx context.Context, topic string, payload []byte) error
}
