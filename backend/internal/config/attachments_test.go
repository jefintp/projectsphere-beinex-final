package config

import (
	"path/filepath"
	"testing"
)

func TestLoadAttachmentConfigValidatesAndParsesRestrictions(t *testing.T) {
	storageDir := filepath.Join(t.TempDir(), "files")
	t.Setenv("ATTACHMENT_STORAGE_DIR", storageDir)
	t.Setenv("ATTACHMENT_MAX_BYTES", "2048")
	t.Setenv(
		"ATTACHMENT_ALLOWED_CONTENT_TYPES",
		"text/plain, application/pdf, application/msword, application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	)

	cfg, err := LoadAttachmentConfig()
	if err != nil {
		t.Fatalf("load attachment configuration: %v", err)
	}
	if cfg.StorageDir != filepath.Clean(storageDir) ||
		cfg.MaxFileSizeBytes != 2048 ||
		len(cfg.AllowedContentTypes) != 4 {
		t.Fatalf("loaded attachment configuration = %+v", cfg)
	}
	if _, allowed := cfg.AllowedContentTypes["text/plain"]; !allowed {
		t.Fatal("configured text/plain media type was not allowed")
	}
	if _, allowed := cfg.AllowedContentTypes["application/pdf"]; !allowed {
		t.Fatal("configured application/pdf media type was not allowed")
	}
	if _, allowed := cfg.AllowedContentTypes["application/msword"]; !allowed {
		t.Fatal("configured application/msword media type was not allowed")
	}
	if _, allowed := cfg.AllowedContentTypes["application/vnd.openxmlformats-officedocument.wordprocessingml.document"]; !allowed {
		t.Fatal("configured DOCX media type was not allowed")
	}
}

func TestLoadAttachmentConfigRejectsInvalidLimitsAndWildcards(t *testing.T) {
	t.Setenv("ATTACHMENT_STORAGE_DIR", filepath.Join(t.TempDir(), "files"))
	t.Setenv("ATTACHMENT_MAX_BYTES", "0")
	if _, err := LoadAttachmentConfig(); err == nil {
		t.Fatal("expected a non-positive attachment limit to be rejected")
	}

	t.Setenv("ATTACHMENT_MAX_BYTES", "1024")
	t.Setenv("ATTACHMENT_ALLOWED_CONTENT_TYPES", "image/*")
	if _, err := LoadAttachmentConfig(); err == nil {
		t.Fatal("expected wildcard media types to be rejected")
	}
}
