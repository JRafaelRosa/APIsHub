package repository

import (
	"context"
	"sort"
	"sync"

	"github.com/usuario/apishub/internal/domain"
)

// RouteRepository define as operações de persistência de rotas.
type RouteRepository interface {
	Criar(ctx context.Context, rota *domain.APIRoute) error
	Listar(ctx context.Context) ([]*domain.APIRoute, error)
	ObterPorID(ctx context.Context, id string) (*domain.APIRoute, error)
	ObterPorSlug(ctx context.Context, slug string) (*domain.APIRoute, error)
	AtualizarURL(ctx context.Context, slug string, novaURL string) (*domain.APIRoute, error)
	Remover(ctx context.Context, slug string) error
}

// MemoryRouteRepository mantém rotas em memória com acesso protegido por mutex.
type MemoryRouteRepository struct {
	mu     sync.RWMutex
	routes map[string]*domain.APIRoute
}

func NewMemoryRouteRepository() *MemoryRouteRepository {
	return &MemoryRouteRepository{routes: make(map[string]*domain.APIRoute)}
}

func (r *MemoryRouteRepository) Criar(ctx context.Context, rota *domain.APIRoute) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existente := range r.routes {
		if existente.Slug == rota.Slug {
			return domain.ErrSlugDuplicado
		}
	}

	copia := *rota
	r.routes[rota.ID] = &copia
	return nil
}

func (r *MemoryRouteRepository) Listar(ctx context.Context) ([]*domain.APIRoute, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	rotas := make([]*domain.APIRoute, 0, len(r.routes))
	for _, rota := range r.routes {
		copia := *rota
		rotas = append(rotas, &copia)
	}
	sort.Slice(rotas, func(i, j int) bool {
		return rotas[i].Slug < rotas[j].Slug
	})
	return rotas, nil
}

func (r *MemoryRouteRepository) ObterPorID(ctx context.Context, id string) (*domain.APIRoute, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	rota, existe := r.routes[id]
	if !existe {
		return nil, domain.ErrRotaNaoEncontrada
	}
	copia := *rota
	return &copia, nil
}

func (r *MemoryRouteRepository) ObterPorSlug(ctx context.Context, slug string) (*domain.APIRoute, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, rota := range r.routes {
		if rota.Slug == slug {
			copia := *rota
			return &copia, nil
		}
	}
	return nil, domain.ErrRotaNaoEncontrada
}

func (r *MemoryRouteRepository) AtualizarURL(ctx context.Context, slug string, novaURL string) (*domain.APIRoute, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for id, rota := range r.routes {
		if rota.Slug == slug {
			atualizada := *rota
			atualizada.URLOriginal = novaURL
			r.routes[id] = &atualizada
			return &atualizada, nil
		}
	}
	return nil, domain.ErrRotaNaoEncontrada
}

func (r *MemoryRouteRepository) Remover(ctx context.Context, slug string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for id, rota := range r.routes {
		if rota.Slug == slug {
			delete(r.routes, id)
			return nil
		}
	}
	return domain.ErrRotaNaoEncontrada
}
