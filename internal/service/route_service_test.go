package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/usuario/apishub/internal/domain"
	"github.com/usuario/apishub/internal/repository"
)

func TestAtualizarURLValidaDestinoEPreservaSlug(t *testing.T) {
	audit := repository.NewInMemoryAuditRepository()
	service := NewRouteService(repository.NewMemoryRouteRepository(), audit)
	rota := &domain.APIRoute{ID: "1", Nome: "Pagamento Pix", Slug: "pagamento/pix", URLOriginal: "https://antiga.example"}
	if err := service.Cadastrar(context.Background(), rota, "operador"); err != nil {
		t.Fatal(err)
	}

	if _, err := service.AtualizarURL(context.Background(), rota.Slug, "ftp://nova.example", "operador"); !errors.Is(err, domain.ErrURLInvalida) {
		t.Fatalf("erro esperado para URL inválida, recebido %v", err)
	}
	atualizada, err := service.AtualizarURL(context.Background(), rota.Slug, "https://nova.example/v2", "operador")
	if err != nil {
		t.Fatal(err)
	}
	if atualizada.Slug != rota.Slug || atualizada.URLOriginal != "https://nova.example/v2" {
		t.Fatalf("rota atualizada inesperada: %+v", atualizada)
	}
	if _, err := service.AtualizarURL(context.Background(), "inexistente", "https://nova.example", "operador"); !errors.Is(err, domain.ErrRotaNaoEncontrada) {
		t.Fatalf("erro esperado para rota inexistente, recebido %v", err)
	}

	historico, err := service.ListarHistorico(context.Background(), rota.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 2 || historico[0].Operacao != domain.OperacaoEdicao ||
		historico[0].Detalhes != "https://antiga.example -> https://nova.example/v2" || historico[1].Operacao != domain.OperacaoCriacao {
		t.Fatalf("histórico inesperado após operações válidas e inválidas: %+v", historico)
	}
}

func TestAuditoriaDasOperacoesBemSucedidasEOperadorPadrao(t *testing.T) {
	service := NewRouteService(repository.NewMemoryRouteRepository(), repository.NewInMemoryAuditRepository())
	ctx := context.Background()
	const slug = "pagamento/pix"
	rota := &domain.APIRoute{ID: "id-1", Nome: "Pagamento Pix", Slug: slug, URLOriginal: "https://antiga.example"}
	if err := service.Cadastrar(ctx, rota, " "); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AtualizarURL(ctx, slug, "https://nova.example", "ana"); err != nil {
		t.Fatal(err)
	}
	if err := service.Remover(ctx, slug, "ana"); err != nil {
		t.Fatal(err)
	}

	historico, err := service.ListarHistorico(ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 3 {
		t.Fatalf("esperados 3 registros, recebidos %d", len(historico))
	}
	if historico[2].Operacao != domain.OperacaoCriacao || historico[2].Quem != "sistema" ||
		historico[2].Quando.Location() != time.UTC || !strings.Contains(historico[2].Detalhes, "url_original: https://antiga.example") {
		t.Fatalf("registro de criação inesperado: %+v", historico[2])
	}
	if historico[1].Operacao != domain.OperacaoEdicao || historico[1].Quem != "ana" ||
		historico[1].Detalhes != "https://antiga.example -> https://nova.example" {
		t.Fatalf("registro de edição inesperado: %+v", historico[1])
	}
	if historico[0].Operacao != domain.OperacaoExclusao || historico[0].Slug != slug || historico[0].Quem != "ana" {
		t.Fatalf("registro de exclusão inesperado: %+v", historico[0])
	}
}
