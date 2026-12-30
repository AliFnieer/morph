package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Artifact is a converted file that is available for download until it
// expires.
type Artifact struct {
	ID          string
	Filename    string
	ContentType string
	Size        int64
	Path        string
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

// Store owns the lifecycle of converted artifacts on disk. Files are written
// with restrictive permissions and removed once their TTL elapses.
type Store struct {
	mu    sync.RWMutex
	dir   string
	ttl   time.Duration
	items map[string]*Artifact
}

func NewStore(dir string, ttl time.Duration) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{
		dir:   dir,
		ttl:   ttl,
		items: make(map[string]*Artifact),
	}, nil
}

func (s *Store) Save(filename, contentType string, r io.Reader) (*Artifact, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(s.dir, id)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}

	size, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(path)
		return nil, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(path)
		return nil, closeErr
	}

	now := time.Now()
	artifact := &Artifact{
		ID:          id,
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
		Path:        path,
		CreatedAt:   now,
		ExpiresAt:   now.Add(s.ttl),
	}

	s.mu.Lock()
	s.items[id] = artifact
	s.mu.Unlock()

	return artifact, nil
}

func (s *Store) Get(id string) (*Artifact, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	artifact, ok := s.items[id]
	return artifact, ok
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	artifact, ok := s.items[id]
	delete(s.items, id)
	s.mu.Unlock()

	if ok {
		_ = os.Remove(artifact.Path)
	}
}

// Cleanup removes artifacts whose TTL has elapsed. It is safe to call
// concurrently with Save and Get.
func (s *Store) Cleanup() int {
	now := time.Now()
	var expired []*Artifact

	s.mu.Lock()
	for id, artifact := range s.items {
		if now.After(artifact.ExpiresAt) {
			expired = append(expired, artifact)
			delete(s.items, id)
		}
	}
	s.mu.Unlock()

	for _, artifact := range expired {
		_ = os.Remove(artifact.Path)
	}
	return len(expired)
}

func newID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
