package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalStorageStoresAndOpensOpaqueObject(t *testing.T) {
	local, err := NewLocal(filepath.Join(t.TempDir(), "attachments"))
	if err != nil {
		t.Fatalf("create local storage: %v", err)
	}
	content := []byte("ProjectSphere attachment")
	object, err := local.Store(context.Background(), strings.NewReader(string(content)), int64(len(content)))
	if err != nil {
		t.Fatalf("store attachment: %v", err)
	}
	if object.Key == "" || object.Size != int64(len(content)) || object.ContentType != "text/plain" {
		t.Fatalf("stored object metadata = %+v", object)
	}
	if strings.Contains(object.Key, string(filepath.Separator)) {
		t.Fatalf("storage key contains a path separator: %q", object.Key)
	}

	reader, err := local.Open(context.Background(), object.Key)
	if err != nil {
		t.Fatalf("open attachment: %v", err)
	}
	defer func() {
		if err := reader.Close(); err != nil {
			t.Errorf("close attachment: %v", err)
		}
	}()
	storedContent, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read stored attachment: %v", err)
	}
	if string(storedContent) != string(content) {
		t.Fatalf("stored content = %q, want %q", storedContent, content)
	}
}

func TestLocalStorageRejectsOversizeAndTraversalKeys(t *testing.T) {
	root := filepath.Join(t.TempDir(), "attachments")
	local, err := NewLocal(root)
	if err != nil {
		t.Fatalf("create local storage: %v", err)
	}
	_, err = local.Store(context.Background(), strings.NewReader("too large"), 4)
	if !errors.Is(err, ErrSizeLimit) {
		t.Fatalf("oversized store error = %v, want ErrSizeLimit", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read storage directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("oversized upload left %d file(s) behind", len(entries))
	}

	for _, key := range []string{"../outside", `..\outside`, "not-a-uuid"} {
		if _, err := local.Open(context.Background(), key); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("Open(%q) error = %v, want ErrInvalidKey", key, err)
		}
	}
	if err := local.Delete(context.Background(), "../outside"); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("Delete traversal key error = %v, want ErrInvalidKey", err)
	}
}

func TestLocalStorageRejectsInvalidConfiguration(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(file, []byte("file"), 0o600); err != nil {
		t.Fatalf("create file for configuration test: %v", err)
	}
	if _, err := NewLocal(file); err == nil {
		t.Fatal("expected a file path to be rejected as storage directory")
	}
}
