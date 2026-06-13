// Package objectstore is the artifact blob port (SCOPE §2.2): MinIO
// S3-compatible backend in deployment, in-memory fake for tests.
package objectstore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// ErrObjectNotFound is returned by Open when the key has no blob, so
// callers (e.g. the gateway MCP-release route) can map it to a 404
// distinct from a transient store failure.
var ErrObjectNotFound = errors.New("objectstore: object not found")

type Store interface {
	// SignGetURL returns a presigned download URL for key.
	SignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error)
	// Put uploads a blob.
	Put(ctx context.Context, key string, data []byte, contentType string) error
	// Head reports whether the blob exists.
	Head(ctx context.Context, key string) (bool, error)
}

// Blob is a streaming read handle over a stored object plus the
// metadata a caller needs to relay it (Content-Type / Content-Length).
// Callers must Close it.
type Blob struct {
	io.ReadCloser
	ContentType string
	Size        int64
}

// MinIO implements Store against a MinIO/S3 endpoint.
type MinIO struct {
	client *minio.Client // internal endpoint: put/head/ensure-bucket
	signer *minio.Client // public endpoint: presign only (OPEN_ISSUES §7.5)
	bucket string
}

// NewMinIO builds a Store. endpoint (compose-internal DNS) serves all data
// operations. publicEndpoint, when non-empty, is the browser-reachable host
// baked into presigned download URLs -- SigV4 covers the host, so the signing
// client must target the endpoint the client will actually dial. Empty
// publicEndpoint falls back to the internal endpoint (dev/test single-endpoint
// behavior, backward compatible).
func NewMinIO(endpoint, publicEndpoint, accessKey, secretKey, bucket string) (*MinIO, error) {
	client, err := newClient(endpoint, accessKey, secretKey, "")
	if err != nil {
		return nil, err
	}
	signer := client
	if publicEndpoint != "" && publicEndpoint != endpoint {
		// Pin the region so the SDK never issues a GetBucketLocation call
		// against the public host (unreachable from inside the compose
		// network). us-east-1 is MinIO's default when no site region is set.
		signer, err = newClient(publicEndpoint, accessKey, secretKey, "us-east-1")
		if err != nil {
			return nil, err
		}
	}
	return &MinIO{client: client, signer: signer, bucket: bucket}, nil
}

func newClient(endpoint, accessKey, secretKey, region string) (*minio.Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse minio endpoint %q: %w", endpoint, err)
	}
	if u.Host == "" || (u.Path != "" && u.Path != "/") {
		// minio-go has no base-path support: a path component would be
		// silently dropped and the signature would not match the final URL.
		return nil, fmt.Errorf("minio endpoint %q must be scheme://host[:port] without path", endpoint)
	}
	client, err := minio.New(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: u.Scheme == "https",
		Region: region,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client %q: %w", endpoint, err)
	}
	return client, nil
}

// EnsureBucket creates the bucket when missing (single-node bring-up).
func (m *MinIO) EnsureBucket(ctx context.Context) error {
	exists, err := m.client.BucketExists(ctx, m.bucket)
	if err != nil {
		return err
	}
	if !exists {
		return m.client.MakeBucket(ctx, m.bucket, minio.MakeBucketOptions{})
	}
	return nil
}

func (m *MinIO) SignGetURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	u, err := m.signer.PresignedGetObject(ctx, m.bucket, key, ttl, url.Values{})
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (m *MinIO) Put(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := m.client.PutObject(ctx, m.bucket, key, bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: contentType})
	return err
}

// Open streams the blob at key. It returns ErrObjectNotFound when the
// key is absent so the caller can answer 404 vs 502. The returned Blob
// must be closed by the caller.
func (m *MinIO) Open(ctx context.Context, key string) (*Blob, error) {
	obj, err := m.client.GetObject(ctx, m.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	// GetObject is lazy; Stat triggers the request and surfaces the
	// not-found / transport error before we hand back a reader.
	info, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" || resp.Code == "NoSuchBucket" || resp.StatusCode == 404 {
			return nil, ErrObjectNotFound
		}
		return nil, err
	}
	return &Blob{ReadCloser: obj, ContentType: info.ContentType, Size: info.Size}, nil
}

func (m *MinIO) Head(ctx context.Context, key string) (bool, error) {
	_, err := m.client.StatObject(ctx, m.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" || resp.StatusCode == 404 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// Memory is the test fake.
type Memory struct {
	mu    sync.RWMutex
	blobs map[string][]byte
}

func NewMemory() *Memory {
	return &Memory{blobs: map[string][]byte{}}
}

func (m *Memory) SignGetURL(_ context.Context, key string, ttl time.Duration) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.blobs[key]; !ok {
		return "", fmt.Errorf("object %s not found", key)
	}
	expires := time.Now().Add(ttl).Unix()
	return fmt.Sprintf("https://objectstore.local/%s?expires=%d&sig=fake", strings.TrimPrefix(key, "/"), expires), nil
}

func (m *Memory) Put(_ context.Context, key string, data []byte, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blobs[key] = append([]byte(nil), data...)
	return nil
}

func (m *Memory) Head(_ context.Context, key string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.blobs[key]
	return ok, nil
}

func (m *Memory) Get(key string) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.blobs[key]
	return b, ok
}

func (m *Memory) Open(_ context.Context, key string) (*Blob, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.blobs[key]
	if !ok {
		return nil, ErrObjectNotFound
	}
	return &Blob{ReadCloser: io.NopCloser(bytes.NewReader(b)), Size: int64(len(b))}, nil
}
