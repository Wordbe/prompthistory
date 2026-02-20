package provider

import (
	"context"
	"sort"

	"github.com/anthropics/prompthistory/internal/model"
)

// Provider is an alias for model.ProviderInterface for convenience
type Provider = model.ProviderInterface

// Registry holds all registered providers
type Registry struct {
	providers []Provider
}

// NewRegistry creates a new provider registry
func NewRegistry() *Registry {
	return &Registry{
		providers: make([]Provider, 0),
	}
}

// Register adds a provider to the registry
func (r *Registry) Register(p Provider) {
	r.providers = append(r.providers, p)
}

// Available returns all providers that have data on this system
func (r *Registry) Available() []Provider {
	available := make([]Provider, 0)
	for _, p := range r.providers {
		if p.Available() {
			available = append(available, p)
		}
	}
	return available
}

// All returns all registered providers
func (r *Registry) All() []Provider {
	return r.providers
}

// Get returns a provider by name (string version for convenience)
func (r *Registry) Get(name string) (Provider, bool) {
	for _, p := range r.providers {
		if string(p.Name()) == name || p.Name().String() == name {
			return p, true
		}
	}
	return nil, false
}

// GetByProvider returns a provider by model.Provider type
func (r *Registry) GetByProvider(name model.Provider) Provider {
	for _, p := range r.providers {
		if p.Name() == name {
			return p
		}
	}
	return nil
}

// ListAllSessions lists sessions from all available providers
func (r *Registry) ListAllSessions(ctx context.Context) ([]model.Session, error) {
	var allSessions []model.Session
	for _, p := range r.Available() {
		sessions, err := p.ListSessions(ctx)
		if err != nil {
			continue // Skip providers with errors
		}
		allSessions = append(allSessions, sessions...)
	}
	// Sort by updated time, most recent first
	sort.Slice(allSessions, func(i, j int) bool {
		return allSessions[i].UpdatedAt.After(allSessions[j].UpdatedAt)
	})
	return allSessions, nil
}

// GetSessionFromAny retrieves a session from any provider
func (r *Registry) GetSessionFromAny(ctx context.Context, sessionID string) (*model.SessionWithMessages, error) {
	for _, p := range r.Available() {
		session, err := p.GetSessionWithMessages(ctx, sessionID)
		if err == nil && session != nil {
			return session, nil
		}
	}
	return nil, nil
}

// SearchAll searches across all providers
func (r *Registry) SearchAll(ctx context.Context, query string) ([]model.SearchResult, error) {
	var allResults []model.SearchResult
	for _, p := range r.Available() {
		results, err := p.Search(ctx, query)
		if err != nil {
			continue
		}
		allResults = append(allResults, results...)
	}
	return allResults, nil
}
