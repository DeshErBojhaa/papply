// Package storage provides file storage implementations.
package storage

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// FileStorage defines the interface for file operations.
type FileStorage interface {
	Upload(ctx context.Context, key string, data io.Reader, contentType string) error
	Download(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	SignedURL(ctx context.Context, key string, expiry time.Duration) (string, error)
	DeletePrefix(ctx context.Context, prefix string) error
}

// r2Client implements FileStorage using Cloudflare R2 (S3-compatible).
type r2Client struct {
	client    *s3.Client
	presigner *s3.PresignClient
	bucket    string
}

// NewR2Client creates an R2-compatible S3 client.
// If endpoint is empty, returns a no-op implementation for development.
func NewR2Client(endpoint, accessKey, secretKey, bucket string) FileStorage {
	if endpoint == "" {
		slog.Warn("R2 endpoint not configured, using no-op file storage")
		return &noopStorage{}
	}

	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		Region:       "auto",
	})

	return &r2Client{
		client:    client,
		presigner: s3.NewPresignClient(client),
		bucket:    bucket,
	}
}

func (r *r2Client) Upload(ctx context.Context, key string, data io.Reader, contentType string) error {
	_, err := r.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(r.bucket),
		Key:         aws.String(key),
		Body:        data,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("uploading to R2: %w", err)
	}
	return nil
}

func (r *r2Client) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	out, err := r.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("downloading from R2: %w", err)
	}
	return out.Body, nil
}

func (r *r2Client) Delete(ctx context.Context, key string) error {
	_, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("deleting from R2: %w", err)
	}
	return nil
}

func (r *r2Client) SignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	out, err := r.presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(r.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", fmt.Errorf("generating signed URL: %w", err)
	}
	return out.URL, nil
}

func (r *r2Client) DeletePrefix(ctx context.Context, prefix string) error {
	paginator := s3.NewListObjectsV2Paginator(r.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(r.bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("listing objects with prefix %q: %w", prefix, err)
		}
		for _, obj := range page.Contents {
			if err := r.Delete(ctx, *obj.Key); err != nil {
				return err
			}
		}
	}
	return nil
}

// noopStorage is a no-op FileStorage for development without R2.
type noopStorage struct{}

func (n *noopStorage) Upload(_ context.Context, key string, _ io.Reader, _ string) error {
	slog.Warn("noop storage: upload skipped", "key", key)
	return nil
}

func (n *noopStorage) Download(_ context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("noop storage: download not available for key %q", key)
}

func (n *noopStorage) Delete(_ context.Context, key string) error {
	slog.Warn("noop storage: delete skipped", "key", key)
	return nil
}

func (n *noopStorage) SignedURL(_ context.Context, key string, _ time.Duration) (string, error) {
	return "", fmt.Errorf("noop storage: signed URL not available for key %q", key)
}

func (n *noopStorage) DeletePrefix(_ context.Context, prefix string) error {
	slog.Warn("noop storage: delete prefix skipped", "prefix", prefix)
	return nil
}
