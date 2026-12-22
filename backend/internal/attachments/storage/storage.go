package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/google/uuid"
)

const mediaTypeDetectionLimit uint32 = 8192

func init() {
	mimetype.SetLimit(mediaTypeDetectionLimit)
}

var (
	ErrSizeLimit      = errors.New("attachment exceeds size limit")
	ErrInvalidKey     = errors.New("invalid attachment storage key")
	ErrCleanupFailure = errors.New("attachment cleanup failed")
)

type Object struct {
	Key         string
	Size        int64
	ContentType string
}

type Storage interface {
	Store(context.Context, io.Reader, int64) (Object, error)
	Open(context.Context, string) (io.ReadCloser, error)
	Delete(context.Context, string) error
}

type LocalStorage struct {
	root string
}

func NewLocal(root string) (*LocalStorage, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("attachment storage directory must not be empty")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve attachment storage directory: %w", err)
	}
	if err := os.MkdirAll(absoluteRoot, 0o700); err != nil {
		return nil, fmt.Errorf("create attachment storage directory: %w", err)
	}
	if err := os.Chmod(absoluteRoot, 0o700); err != nil {
		return nil, fmt.Errorf("restrict attachment storage directory permissions: %w", err)
	}
	info, err := os.Stat(absoluteRoot)
	if err != nil {
		return nil, fmt.Errorf("inspect attachment storage directory: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("attachment storage path must be a directory")
	}
	return &LocalStorage{root: absoluteRoot}, nil
}

func (s *LocalStorage) Store(ctx context.Context, source io.Reader, maxBytes int64) (object Object, resultErr error) {
	if maxBytes < 1 {
		return object, errors.New("attachment size limit must be positive")
	}
	key := uuid.NewString()
	destination, err := s.objectPath(key)
	if err != nil {
		return object, err
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return object, fmt.Errorf("create attachment object: %w", err)
	}
	keep := false
	closed := false
	defer func() {
		if !closed {
			if closeErr := file.Close(); closeErr != nil {
				resultErr = errors.Join(
					resultErr,
					ErrCleanupFailure,
					fmt.Errorf("close incomplete attachment object: %w", closeErr),
				)
			}
		}
		if !keep {
			if removeErr := os.Remove(destination); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				resultErr = errors.Join(
					resultErr,
					ErrCleanupFailure,
					fmt.Errorf("remove incomplete attachment object: %w", removeErr),
				)
			}
		}
	}()

	var prefix bytes.Buffer
	prefixWriter := &prefixCapture{buffer: &prefix, maxBytes: int(mediaTypeDetectionLimit)}
	limited := io.LimitReader(&contextReader{ctx: ctx, reader: io.TeeReader(source, prefixWriter)}, maxBytes+1)
	size, err := io.Copy(file, limited)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return object, err
		}
		return object, fmt.Errorf("copy attachment content: %w", err)
	}
	if size > maxBytes {
		return object, ErrSizeLimit
	}
	if size == 0 {
		if err := file.Close(); err != nil {
			closed = true
			return object, fmt.Errorf("close empty attachment object: %w", err)
		}
		closed = true
		if err := os.Remove(destination); err != nil {
			return object, fmt.Errorf("remove empty attachment object: %w", err)
		}
		keep = true
		return Object{}, nil
	}
	if err := file.Sync(); err != nil {
		return object, fmt.Errorf("sync attachment content: %w", err)
	}
	if err := file.Close(); err != nil {
		closed = true
		return object, fmt.Errorf("close attachment content: %w", err)
	}
	closed = true
	keep = true
	return Object{
		Key:         key,
		Size:        size,
		ContentType: DetectMediaType(prefix.Bytes()),
	}, nil
}

func (s *LocalStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, err := s.objectPath(key)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open attachment object: %w", err)
	}
	return file, nil
}

func (s *LocalStorage) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.objectPath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete attachment object: %w", err)
	}
	return nil
}

func (s *LocalStorage) objectPath(key string) (string, error) {
	parsed, err := uuid.Parse(key)
	if err != nil || parsed.String() != key {
		return "", ErrInvalidKey
	}
	return filepath.Join(s.root, key), nil
}

func DetectMediaType(content []byte) string {
	mediaType, _, err := mime.ParseMediaType(mimetype.Detect(content).String())
	if err != nil {
		return "application/octet-stream"
	}
	return mediaType
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r *contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(buffer)
}

type prefixCapture struct {
	buffer   *bytes.Buffer
	maxBytes int
}

func (w *prefixCapture) Write(content []byte) (int, error) {
	length := len(content)
	remaining := w.maxBytes - w.buffer.Len()
	if remaining > 0 {
		if remaining > length {
			remaining = length
		}
		if _, err := w.buffer.Write(content[:remaining]); err != nil {
			return 0, err
		}
	}
	return length, nil
}
