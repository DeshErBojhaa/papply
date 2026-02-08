package queue

import (
	"context"
	"testing"
)

type stubQueue struct{}

func (stubQueue) Enqueue(ctx context.Context, topic string, payload []byte) error {
	return nil
}

func TestQueueInterface(t *testing.T) {
	var _ Queue = stubQueue{}
}
