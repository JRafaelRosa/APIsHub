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

type failingAuditRepository struct {
	delegate repository.AuditRepository
	failure  error
}

func (r *failingAuditRepository) Registrar(ctx context.Context, entry domain.AuditLog) error {
	if r.failure != nil {
		return r.failure
	}
	return r.delegate.Registrar(ctx, entry)
}

func (r *failingAuditRepository) Listar(ctx context.Context, slug string) ([]domain.AuditLog, error) {
	return r.delegate.Listar(ctx, slug)
}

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

func TestFalhaNoAuditRepositoryReverteMutacoesDeRota(t *testing.T) {
	ctx := context.Background()
	rotas := repository.NewMemoryRouteRepository()
	auditoria := &failingAuditRepository{delegate: repository.NewInMemoryAuditRepository()}
	service := NewRouteService(rotas, auditoria)

	criada := &domain.APIRoute{
		ID: "id-nova", Nome: "Nova rota", Slug: "nova-rota", URLOriginal: "https://nova.example", Ativa: true,
	}
	auditoria.failure = errors.New("auditoria indisponível")
	if err := service.Cadastrar(ctx, criada, "operador"); !errors.Is(err, auditoria.failure) {
		t.Fatalf("esperava erro de auditoria no cadastro, recebido %v", err)
	}
	if _, err := rotas.ObterPorSlug(ctx, criada.Slug); !errors.Is(err, domain.ErrRotaNaoEncontrada) {
		t.Fatalf("cadastro deveria ser revertido após falha de auditoria, recebido %v", err)
	}

	existente := &domain.APIRoute{
		ID: "id-existente", Nome: "Rota existente", Slug: "rota-existente", URLOriginal: "https://antiga.example", Ativa: true,
	}
	if err := rotas.Criar(ctx, existente); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AtualizarURL(ctx, existente.Slug, "https://nova.example", "operador"); !errors.Is(err, auditoria.failure) {
		t.Fatalf("esperava erro de auditoria na edição, recebido %v", err)
	}
	aposEdicao, err := rotas.ObterPorSlug(ctx, existente.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if aposEdicao.URLOriginal != existente.URLOriginal {
		t.Fatalf("edição deveria ser revertida: URLOriginal=%q", aposEdicao.URLOriginal)
	}

	if err := service.Remover(ctx, existente.Slug, "operador"); !errors.Is(err, auditoria.failure) {
		t.Fatalf("esperava erro de auditoria na exclusão, recebido %v", err)
	}
	if _, err := rotas.ObterPorSlug(ctx, existente.Slug); err != nil {
		t.Fatalf("exclusão deveria ser revertida após falha de auditoria: %v", err)
	}
	historico, err := service.ListarHistorico(ctx, existente.Slug)
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 0 {
		t.Fatalf("falhas de auditoria não devem produzir histórico, recebido %+v", historico)
	}
}
