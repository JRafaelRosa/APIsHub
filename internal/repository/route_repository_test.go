package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/usuario/apishub/internal/domain"
)

func TestAtualizarURLEPreservaSlug(t *testing.T) {
	repo := NewMemoryRouteRepository()
	rota := &domain.APIRoute{ID: "1", Slug: "pagamento/pix", URLOriginal: "https://antiga.example"}
	if err := repo.Criar(context.Background(), rota); err != nil {
		t.Fatal(err)
	}

	anterior, err := repo.ObterPorSlug(context.Background(), rota.Slug)
	if err != nil {
		t.Fatal(err)
	}
	atualizada, err := repo.AtualizarURL(context.Background(), rota.Slug, "https://nova.example")
	if err != nil {
		t.Fatal(err)
	}
	if atualizada.Slug != rota.Slug || atualizada.URLOriginal != "https://nova.example" {
		t.Fatalf("rota atualizada inesperada: %+v", atualizada)
	}
	if anterior.URLOriginal != "https://antiga.example" {
		t.Fatalf("rota previamente lida foi modificada: %+v", anterior)
	}
}

func TestRemoverEOperacoesComRotaInexistente(t *testing.T) {
	repo := NewMemoryRouteRepository()
	rota := &domain.APIRoute{ID: "1", Slug: "pagamento/pix"}
	if err := repo.Criar(context.Background(), rota); err != nil {
		t.Fatal(err)
	}
	if err := repo.Remover(context.Background(), rota.Slug); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ObterPorSlug(context.Background(), rota.Slug); !errors.Is(err, domain.ErrRotaNaoEncontrada) {
		t.Fatalf("erro esperado para rota removida, recebido %v", err)
	}
	if _, err := repo.AtualizarURL(context.Background(), rota.Slug, "https://nova.example"); !errors.Is(err, domain.ErrRotaNaoEncontrada) {
		t.Fatalf("erro esperado ao atualizar rota inexistente, recebido %v", err)
	}
	if err := repo.Remover(context.Background(), rota.Slug); !errors.Is(err, domain.ErrRotaNaoEncontrada) {
		t.Fatalf("erro esperado ao remover rota inexistente, recebido %v", err)
	}
}

func TestCRUDERotaDuplicada(t *testing.T) {
	repo := NewMemoryRouteRepository()
	ctx := context.Background()
	rota := &domain.APIRoute{ID: "1", Nome: "Clima", Slug: "clima", URLOriginal: "https://api.example.com"}
	if err := repo.Criar(ctx, rota); err != nil {
		t.Fatal(err)
	}
	if err := repo.Criar(ctx, &domain.APIRoute{ID: "2", Slug: "clima"}); !errors.Is(err, domain.ErrSlugDuplicado) {
		t.Fatalf("erro esperado para slug duplicado, recebido %v", err)
	}

	porID, err := repo.ObterPorID(ctx, rota.ID)
	if err != nil || porID.Slug != rota.Slug {
		t.Fatalf("consulta por ID falhou: rota=%+v erro=%v", porID, err)
	}
	rotas, err := repo.Listar(ctx)
	if err != nil || len(rotas) != 1 || rotas[0].ID != rota.ID {
		t.Fatalf("listagem inesperada: rotas=%+v erro=%v", rotas, err)
	}
	if _, err := repo.Listar(cancelledContext()); !errors.Is(err, context.Canceled) {
		t.Fatalf("listagem deveria respeitar contexto cancelado, recebido %v", err)
	}
}

func TestMemoryRouteRepositoryConcorrencia(t *testing.T) {
	repo := NewMemoryRouteRepository()
	const trabalhadores = 12
	const operacoes = 30

	var grupo sync.WaitGroup
	for trabalhador := 0; trabalhador < trabalhadores; trabalhador++ {
		grupo.Add(1)
		go func(trabalhador int) {
			defer grupo.Done()
			ctx := context.Background()
			for operacao := 0; operacao < operacoes; operacao++ {
				id := fmt.Sprintf("%d-%d", trabalhador, operacao)
				rota := &domain.APIRoute{ID: id, Slug: id, URLOriginal: "https://api.example.com"}
				if err := repo.Criar(ctx, rota); err != nil {
					t.Errorf("Criar(%s): %v", id, err)
					return
				}
				if _, err := repo.ObterPorID(ctx, id); err != nil {
					t.Errorf("ObterPorID(%s): %v", id, err)
					return
				}
				if _, err := repo.ObterPorSlug(ctx, id); err != nil {
					t.Errorf("ObterPorSlug(%s): %v", id, err)
					return
				}
				if _, err := repo.Listar(ctx); err != nil {
					t.Errorf("Listar: %v", err)
					return
				}
				if _, err := repo.AtualizarURL(ctx, id, "https://novo.example.com"); err != nil {
					t.Errorf("AtualizarURL(%s): %v", id, err)
					return
				}
				if err := repo.Remover(ctx, id); err != nil {
					t.Errorf("Remover(%s): %v", id, err)
					return
				}
			}
		}(trabalhador)
	}
	grupo.Wait()

	rotas, err := repo.Listar(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(rotas) != 0 {
		t.Fatalf("esperava repositório vazio após concorrência, encontrou %d rotas", len(rotas))
	}
}

func cancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}
