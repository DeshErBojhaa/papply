package storage

import (
	"context"
	"io"
	"strings"
	"testing"
)

type stubStore struct{}

func (stubStore) Put(ctx context.Context, key string, data io.Reader) (string, error) {
	return "", nil
}

func (stubStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("")), nil
}

func (stubStore) Delete(ctx context.Context, key string) error {
	return nil
}

func TestObjectStoreInterface(t *testing.T) {
	var _ ObjectStore = stubStore{}
}
