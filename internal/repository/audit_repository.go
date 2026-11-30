package repository

import (
	"context"
	"sort"
	"sync"

	"github.com/usuario/apishub/internal/domain"
)

// AuditRepository define as operações de persistência do histórico de auditoria.
type AuditRepository interface {
	Registrar(ctx context.Context, entry domain.AuditLog) error
	Listar(ctx context.Context, slugFilter string) ([]domain.AuditLog, error)
}

// InMemoryAuditRepository mantém registros de auditoria em memória de forma concorrente-segura.
type InMemoryAuditRepository struct {
	mu      sync.RWMutex
	entries []domain.AuditLog
}

func NewInMemoryAuditRepository() *InMemoryAuditRepository {
	return &InMemoryAuditRepository{entries: make([]domain.AuditLog, 0)}
}

func (r *InMemoryAuditRepository) Registrar(ctx context.Context, entry domain.AuditLog) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, entry)
	return nil
}

func (r *InMemoryAuditRepository) Listar(ctx context.Context, slugFilter string) ([]domain.AuditLog, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	type indexedEntry struct {
		entry    domain.AuditLog
		sequence int
	}
	entries := make([]indexedEntry, 0, len(r.entries))
	for sequence, entry := range r.entries {
		if slugFilter == "" || entry.Slug == slugFilter {
			entries = append(entries, indexedEntry{entry: entry, sequence: sequence})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].entry.Quando.Equal(entries[j].entry.Quando) {
			return entries[i].sequence > entries[j].sequence
		}
		return entries[i].entry.Quando.After(entries[j].entry.Quando)
	})
	result := make([]domain.AuditLog, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry.entry)
	}
	return result, nil
}
