package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"dragonfieldserver/gen/api/card"
)

type LocalStorage struct {
	dir     string
	baseURL string
}

func NewLocalStorage(dir, baseURL string) (*LocalStorage, error) {
	if dir == "" {
		return nil, errors.New("storage: dir is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("storage: mkdir %q: %w", dir, err)
	}
	return &LocalStorage{dir: dir, baseURL: strings.TrimRight(baseURL, "/")}, nil
}

var _ interface {
	Save(context.Context, *card.FileUpload) (string, error)
	Delete(context.Context, string) error
} = (*LocalStorage)(nil)

func (s *LocalStorage) Save(_ context.Context, f *card.FileUpload) (string, error) {
	if f == nil || len(f.GetContent()) == 0 {
		return "", errors.New("storage: empty file")
	}

	ext := strings.ToLower(filepath.Ext(f.GetFilename()))
	if ext == "" {
		ext = extByMime(f.GetMimeType())
	}

	name, err := randomName()
	if err != nil {
		return "", err
	}
	name += ext

	path := filepath.Join(s.dir, name)
	if err := os.WriteFile(path, f.GetContent(), 0o644); err != nil {
		return "", fmt.Errorf("storage: write %q: %w", path, err)
	}

	return s.baseURL + "/" + name, nil
}

func (s *LocalStorage) Delete(_ context.Context, url string) error {
	if url == "" {
		return nil
	}
	name := url
	if i := strings.LastIndex(url, "/"); i >= 0 {
		name = url[i+1:]
	}
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("storage: invalid name %q", name)
	}
	path := filepath.Join(s.dir, name)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage: remove %q: %w", path, err)
	}
	return nil
}

func randomName() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func extByMime(mime string) string {
	switch strings.ToLower(mime) {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ""
	}
}
