package storage

import (
	"context"
	"io"
)

type ObjectStore interface {
	Put(ctx context.Context, key string, data io.Reader) (string, error)
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}
