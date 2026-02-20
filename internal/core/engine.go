// Package core provides the main engine that coordinates providers for prompthistory.
package core

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/anthropics/prompthistory/internal/model"
	"github.com/anthropics/prompthistory/internal/provider"
)

// Engine coordinates multiple providers and provides unified access to sessions.
type Engine struct {
	registry *provider.Registry
	mu       sync.RWMutex
}

// NewEngine creates a new Engine with the given provider registry.
func NewEngine(registry *provider.Registry) *Engine {
	return &Engine{
		registry: registry,
	}
}

// Registry returns the underlying provider registry.
func (e *Engine) Registry() *provider.Registry {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.registry
}

// ListSessions returns all sessions from all providers.
func (e *Engine) ListSessions(ctx context.Context) ([]model.Session, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var allSessions []model.Session
	var errs []error

	providers := e.registry.All()
	for _, p := range providers {
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			errs = append(errs, fmt.Errorf("provider %s: %w", p.Name(), err))
			continue
		}
		allSessions = append(allSessions, sessions...)
	}

	// Sort by updated time descending (newest first)
	sort.Slice(allSessions, func(i, j int) bool {
		return allSessions[i].UpdatedAt.After(allSessions[j].UpdatedAt)
	})

	if len(errs) > 0 && len(allSessions) == 0 {
		return nil, fmt.Errorf("failed to list sessions: %v", errs)
	}

	return allSessions, nil
}

// ListSessionsFromProvider returns all sessions from a specific provider.
func (e *Engine) ListSessionsFromProvider(ctx context.Context, providerName string) ([]model.Session, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	p, ok := e.registry.Get(providerName)
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerName)
	}

	sessions, err := p.ListSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions from %s: %w", providerName, err)
	}

	// Sort by updated time descending
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].UpdatedAt.After(sessions[j].UpdatedAt)
	})

	return sessions, nil
}

// GetSession retrieves a session by ID, searching across all providers.
func (e *Engine) GetSession(ctx context.Context, sessionID string) (*model.SessionWithMessages, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	providers := e.registry.All()
	for _, p := range providers {
		session, err := p.GetSessionWithMessages(ctx, sessionID)
		if err == nil && session != nil {
			return session, nil
		}
	}

	return nil, fmt.Errorf("session not found: %s", sessionID)
}

// SearchOptions configures search behavior.
type SearchOptions struct {
	Query          string
	ProviderFilter []string
	CaseSensitive  bool
	Limit          int
}

// Search searches for sessions matching the given query across all providers.
func (e *Engine) Search(ctx context.Context, opts SearchOptions) ([]model.SearchResult, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var results []model.SearchResult
	var providersToSearch []provider.Provider

	if len(opts.ProviderFilter) > 0 {
		for _, name := range opts.ProviderFilter {
			if p, ok := e.registry.Get(name); ok {
				providersToSearch = append(providersToSearch, p)
			}
		}
	} else {
		providersToSearch = e.registry.All()
	}

	query := opts.Query
	if !opts.CaseSensitive {
		query = strings.ToLower(query)
	}

	for _, p := range providersToSearch {
		providerResults, err := p.Search(ctx, query)
		if err != nil {
			continue
		}
		results = append(results, providerResults...)

		if opts.Limit > 0 && len(results) >= opts.Limit {
			results = results[:opts.Limit]
			break
		}
	}

	return results, nil
}

// GetRecentSessions returns the N most recent sessions across all providers.
func (e *Engine) GetRecentSessions(ctx context.Context, limit int) ([]model.Session, error) {
	sessions, err := e.ListSessions(ctx)
	if err != nil {
		return nil, err
	}

	if limit > 0 && len(sessions) > limit {
		sessions = sessions[:limit]
	}

	return sessions, nil
}

// GetProviderNames returns the names of all registered providers.
func (e *Engine) GetProviderNames() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()

	providers := e.registry.All()
	names := make([]string, len(providers))
	for i, p := range providers {
		names[i] = string(p.Name())
	}
	return names
}
