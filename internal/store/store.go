// Package store provides the starter's data store.
package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a requested widget does not exist.
var ErrNotFound = errors.New("store: not found")

// Widget is a demo domain object. Replace it with your own.
type Widget struct {
	ID        string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Store is the persistence interface the handlers depend on. Implement it with
// a database when you need persistence beyond a single process.
type Store interface {
	// Ping reports whether the store is reachable. It is used by the
	// readiness probe.
	Ping(ctx context.Context) error

	ListWidgets(ctx context.Context, limit int) ([]Widget, error)
	CreateWidget(ctx context.Context, name string) (Widget, error)
	WidgetByID(ctx context.Context, id string) (Widget, error)
	UpdateWidget(ctx context.Context, id, name string) (Widget, error)
	DeleteWidget(ctx context.Context, id string) error
}

// Memory is an in-memory Store.
type Memory struct {
	mu      sync.RWMutex
	widgets map[string]Widget

	now func() time.Time
}

// NewMemory returns an empty in-memory store.
func NewMemory() *Memory {
	return &Memory{
		widgets: make(map[string]Widget),
		now:     time.Now,
	}
}

// Ping always succeeds: an in-memory store is reachable for the life of the
// process.
func (s *Memory) Ping(context.Context) error { return nil }

// ListWidgets returns widgets newest first, capped at limit when positive.
func (s *Memory) ListWidgets(_ context.Context, limit int) ([]Widget, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	widgets := make([]Widget, 0, len(s.widgets))
	for _, w := range s.widgets {
		widgets = append(widgets, w)
	}
	sort.Slice(widgets, func(i, j int) bool {
		return widgets[i].CreatedAt.After(widgets[j].CreatedAt)
	})
	if limit > 0 && len(widgets) > limit {
		widgets = widgets[:limit]
	}
	return widgets, nil
}

// CreateWidget adds a widget.
func (s *Memory) CreateWidget(_ context.Context, name string) (Widget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now().UTC()
	w := Widget{
		ID:        newID(),
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.widgets[w.ID] = w
	return w, nil
}

// WidgetByID returns the widget with the given ID.
func (s *Memory) WidgetByID(_ context.Context, id string) (Widget, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	w, ok := s.widgets[id]
	if !ok {
		return Widget{}, ErrNotFound
	}
	return w, nil
}

// UpdateWidget renames the widget.
func (s *Memory) UpdateWidget(_ context.Context, id, name string) (Widget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w, ok := s.widgets[id]
	if !ok {
		return Widget{}, ErrNotFound
	}
	w.Name = name
	w.UpdatedAt = s.now().UTC()
	s.widgets[id] = w
	return w, nil
}

// DeleteWidget removes the widget.
func (s *Memory) DeleteWidget(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.widgets[id]; !ok {
		return ErrNotFound
	}
	delete(s.widgets, id)
	return nil
}

func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic("store: crypto/rand unavailable: " + err.Error())
	}
	return "wgt_" + hex.EncodeToString(b)
}
