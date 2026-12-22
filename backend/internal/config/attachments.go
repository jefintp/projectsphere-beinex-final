package config

import (
	"errors"
	"fmt"
	"math"
	"mime"
	"path/filepath"
	"strings"
)

const defaultAttachmentMaxBytes = 10 * 1024 * 1024

type AttachmentConfig struct {
	StorageDir          string
	MaxFileSizeBytes    int64
	AllowedContentTypes map[string]struct{}
}

func LoadAttachmentConfig() (AttachmentConfig, error) {
	if err := loadDotEnv(); err != nil {
		return AttachmentConfig{}, err
	}

	maxFileSize, err := envInt("ATTACHMENT_MAX_BYTES", defaultAttachmentMaxBytes)
	if err != nil || maxFileSize < 1 || int64(maxFileSize) > math.MaxInt64-(1<<20) {
		return AttachmentConfig{}, errors.New("ATTACHMENT_MAX_BYTES must be a positive integer")
	}
	allowedContentTypes, err := parseAllowedContentTypes(env(
		"ATTACHMENT_ALLOWED_CONTENT_TYPES",
		"application/pdf,image/jpeg,image/png,text/plain,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	))
	if err != nil {
		return AttachmentConfig{}, err
	}

	storageDir := strings.TrimSpace(env("ATTACHMENT_STORAGE_DIR", filepath.Join("var", "attachments")))
	if storageDir == "" {
		return AttachmentConfig{}, errors.New("ATTACHMENT_STORAGE_DIR must not be empty")
	}

	return AttachmentConfig{
		StorageDir:          filepath.Clean(storageDir),
		MaxFileSizeBytes:    int64(maxFileSize),
		AllowedContentTypes: allowedContentTypes,
	}, nil
}

func parseAllowedContentTypes(raw string) (map[string]struct{}, error) {
	allowed := make(map[string]struct{})
	for _, entry := range strings.Split(raw, ",") {
		value := strings.TrimSpace(entry)
		if value == "" {
			return nil, errors.New("ATTACHMENT_ALLOWED_CONTENT_TYPES must contain valid media types")
		}
		mediaType, params, err := mime.ParseMediaType(value)
		if err != nil || len(params) != 0 || strings.Contains(mediaType, "*") {
			return nil, fmt.Errorf("ATTACHMENT_ALLOWED_CONTENT_TYPES contains an invalid media type")
		}
		allowed[mediaType] = struct{}{}
	}
	if len(allowed) == 0 {
		return nil, errors.New("ATTACHMENT_ALLOWED_CONTENT_TYPES must not be empty")
	}
	return allowed, nil
}
