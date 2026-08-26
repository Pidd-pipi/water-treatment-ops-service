package main

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

type OpsStore struct {
	mu    sync.RWMutex
	items map[string]OpsRecord
}

func newOpsStore(seed []OpsRecord) *OpsStore {
	s := &OpsStore{items: map[string]OpsRecord{}}
	for _, item := range seed {
		item = normalizeOpsRecord(item)
		s.items[item.ID] = item
	}
	return s
}
func (s *OpsStore) Get(ctx context.Context, id string) (OpsRecord, error) {
	select {
	case <-ctx.Done():
		return OpsRecord{}, ctx.Err()
	default:
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	if !ok {
		message := fmt.Sprintf("operations record %s not found in registry", id)
		return OpsRecord{}, fmt.Errorf("%s: %w", message, ErrOpsNotFound)
	}
	return item.Clone(), nil
}
func (s *OpsStore) List(ctx context.Context) ([]OpsRecord, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]OpsRecord, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
func (s *OpsStore) Put(ctx context.Context, item OpsRecord) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[item.ID]; ok {
		message := fmt.Sprintf("operations record %s already exists", item.ID)
		return fmt.Errorf("%s: %w", message, ErrOpsConflict)
	}
	s.items[item.ID] = normalizeOpsRecord(item)
	return nil
}
func (s *OpsStore) Update(ctx context.Context, item OpsRecord, expected int) (OpsRecord, error) {
	select {
	case <-ctx.Done():
		return OpsRecord{}, ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.items[item.ID]
	if !ok {
		message := fmt.Sprintf("operations record %s missing during update", item.ID)
		return OpsRecord{}, fmt.Errorf("%s: %w", message, ErrOpsNotFound)
	}
	if expected > 0 && current.Revision != expected {
		message := fmt.Sprintf("operations record %s revision %d does not match expected %d", item.ID, current.Revision, expected)
		return OpsRecord{}, fmt.Errorf("%s: %w", message, ErrOpsConflict)
	}
	item.Revision = current.Revision + 1
	item.UpdatedAt = timeNowOps()
	item = item.Clone()
	s.items[item.ID] = item
	return item, nil
}
func (s *OpsStore) Delete(ctx context.Context, id string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		message := fmt.Sprintf("operations record %s missing during delete", id)
		return fmt.Errorf("%s: %w", message, ErrOpsNotFound)
	}
	delete(s.items, id)
	return nil
}
func (s *OpsStore) Count() int { s.mu.RLock(); defer s.mu.RUnlock(); return len(s.items) }
