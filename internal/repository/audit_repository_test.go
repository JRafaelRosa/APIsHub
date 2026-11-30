package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/usuario/apishub/internal/domain"
)

func TestInMemoryAuditRepositoryConcorrenciaFiltroEOrdenacao(t *testing.T) {
	repo := NewInMemoryAuditRepository()
	const workers = 8
	const registrosPorWorker = 125
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < registrosPorWorker; i++ {
				entry := domain.AuditLog{
					ID:       fmt.Sprintf("%d-%d", worker, i),
					Slug:     fmt.Sprintf("rota-%d", worker%2),
					Operacao: domain.OperacaoCriacao,
					Quando:   time.Unix(int64(worker*registrosPorWorker+i), 0).UTC(),
				}
				if err := repo.Registrar(context.Background(), entry); err != nil {
					t.Errorf("Registrar: %v", err)
					return
				}
				if i%10 == 0 {
					if _, err := repo.Listar(context.Background(), ""); err != nil {
						t.Errorf("Listar concorrente: %v", err)
						return
					}
				}
			}
		}()
	}
	wg.Wait()

	todos, err := repo.Listar(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != workers*registrosPorWorker {
		t.Fatalf("esperados %d registros, recebidos %d", workers*registrosPorWorker, len(todos))
	}
	if todos[0].Quando.Before(todos[len(todos)-1].Quando) {
		t.Fatalf("registros não estão em ordem decrescente de data: primeiro=%v último=%v", todos[0].Quando, todos[len(todos)-1].Quando)
	}

	filtrados, err := repo.Listar(context.Background(), "rota-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(filtrados) != workers/2*registrosPorWorker {
		t.Fatalf("filtro deveria retornar %d registros, recebeu %d", workers/2*registrosPorWorker, len(filtrados))
	}
	for _, entry := range filtrados {
		if entry.Slug != "rota-1" {
			t.Fatalf("filtro retornou slug inesperado %q", entry.Slug)
		}
	}

	semRegistros, err := NewInMemoryAuditRepository().Listar(context.Background(), "inexistente")
	if err != nil {
		t.Fatal(err)
	}
	if semRegistros == nil || len(semRegistros) != 0 {
		t.Fatalf("lista vazia deve ser não-nil: %#v", semRegistros)
	}
}

func TestInMemoryAuditRepositoryConsultaMilRegistrosAbaixoDe200ms(t *testing.T) {
	repo := NewInMemoryAuditRepository()
	ctx := context.Background()
	base := time.Now().UTC()
	for i := 0; i < 1000; i++ {
		if err := repo.Registrar(ctx, domain.AuditLog{
			ID:     fmt.Sprintf("id-%d", i),
			Slug:   fmt.Sprintf("rota-%d", i%10),
			Quando: base.Add(time.Duration(i) * time.Nanosecond),
		}); err != nil {
			t.Fatal(err)
		}
	}
	inicio := time.Now()
	registros, err := repo.Listar(ctx, "")
	duracao := time.Since(inicio)
	if err != nil {
		t.Fatal(err)
	}
	if len(registros) != 1000 {
		t.Fatalf("esperados 1000 registros, recebidos %d", len(registros))
	}
	if duracao >= 200*time.Millisecond {
		t.Fatalf("consulta de 1000 registros excedeu 200ms: %s", duracao)
	}
}
