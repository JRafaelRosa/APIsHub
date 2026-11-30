package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/usuario/apishub/internal/domain"
	"github.com/usuario/apishub/internal/repository"
)

// RouteReader define as consultas necessárias para catálogo e proxy.
type RouteReader interface {
	Listar(ctx context.Context) ([]*domain.APIRoute, error)
	ObterPorID(ctx context.Context, id string) (*domain.APIRoute, error)
	ObterPorSlug(ctx context.Context, slug string) (*domain.APIRoute, error)
}

// RouteService coordena as operações de rotas e o registro centralizado de auditoria.
type RouteService interface {
	RouteReader
	Cadastrar(ctx context.Context, rota *domain.APIRoute, quem string) error
	AtualizarURL(ctx context.Context, slug string, novaURL string, quem string) (*domain.APIRoute, error)
	Remover(ctx context.Context, slug string, quem string) error
	ListarHistorico(ctx context.Context, slugFilter string) ([]domain.AuditLog, error)
}

// routeService é a implementação injetável do RouteService.
type routeService struct {
	repository repository.RouteRepository
	audit      repository.AuditRepository
	writeMu    sync.Mutex
}

func NewRouteService(repo repository.RouteRepository, audit repository.AuditRepository) RouteService {
	return &routeService{repository: repo, audit: audit}
}

func (s *routeService) Cadastrar(ctx context.Context, rota *domain.APIRoute, quem string) error {
	if err := rota.Validar(); err != nil {
		return err
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	entry, err := novoRegistroAuditoria(rota.Slug, domain.OperacaoCriacao, quem,
		fmt.Sprintf("nome: %s, slug: %s, url_original: %s", rota.Nome, rota.Slug, rota.URLOriginal))
	if err != nil {
		return err
	}
	if err := s.repository.Criar(ctx, rota); err != nil {
		return err
	}
	entry.Quando = time.Now().UTC()
	if err := s.audit.Registrar(ctx, entry); err != nil {
		rollbackErr := s.repository.Remover(context.WithoutCancel(ctx), rota.Slug)
		return erroAuditoriaComRollback("criação", err, rollbackErr)
	}
	return nil
}

func (s *routeService) Listar(ctx context.Context) ([]*domain.APIRoute, error) {
	return s.repository.Listar(ctx)
}

func (s *routeService) ObterPorID(ctx context.Context, id string) (*domain.APIRoute, error) {
	return s.repository.ObterPorID(ctx, id)
}

func (s *routeService) ObterPorSlug(ctx context.Context, slug string) (*domain.APIRoute, error) {
	return s.repository.ObterPorSlug(ctx, slug)
}

func (s *routeService) AtualizarURL(ctx context.Context, slug string, novaURL string, quem string) (*domain.APIRoute, error) {
	if !domain.URLValida(novaURL) {
		return nil, domain.ErrURLInvalida
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	anterior, err := s.repository.ObterPorSlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	entry, err := novoRegistroAuditoria(slug, domain.OperacaoEdicao, quem,
		fmt.Sprintf("%s -> %s", anterior.URLOriginal, novaURL))
	if err != nil {
		return nil, err
	}
	atualizada, err := s.repository.AtualizarURL(ctx, slug, novaURL)
	if err != nil {
		return nil, err
	}
	entry.Quando = time.Now().UTC()
	if err := s.audit.Registrar(ctx, entry); err != nil {
		_, rollbackErr := s.repository.AtualizarURL(context.WithoutCancel(ctx), slug, anterior.URLOriginal)
		return nil, erroAuditoriaComRollback("edição", err, rollbackErr)
	}
	return atualizada, nil
}

func (s *routeService) Remover(ctx context.Context, slug string, quem string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	anterior, err := s.repository.ObterPorSlug(ctx, slug)
	if err != nil {
		return err
	}
	entry, err := novoRegistroAuditoria(slug, domain.OperacaoExclusao, quem, "slug removido: "+slug)
	if err != nil {
		return err
	}
	if err := s.repository.Remover(ctx, slug); err != nil {
		return err
	}
	entry.Quando = time.Now().UTC()
	if err := s.audit.Registrar(ctx, entry); err != nil {
		rollbackErr := s.repository.Criar(context.WithoutCancel(ctx), anterior)
		return erroAuditoriaComRollback("exclusão", err, rollbackErr)
	}
	return nil
}

func erroAuditoriaComRollback(operacao string, auditErr, rollbackErr error) error {
	auditFailure := fmt.Errorf("falha ao registrar auditoria da %s: %w", operacao, auditErr)
	if rollbackErr != nil {
		return errors.Join(auditFailure, fmt.Errorf("falha ao reverter %s: %w", operacao, rollbackErr))
	}
	return auditFailure
}

func (s *routeService) ListarHistorico(ctx context.Context, slugFilter string) ([]domain.AuditLog, error) {
	return s.audit.Listar(ctx, slugFilter)
}

func novoRegistroAuditoria(slug string, operacao domain.OperacaoAuditoria, quem, detalhes string) (domain.AuditLog, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return domain.AuditLog{}, err
	}
	if strings.TrimSpace(quem) == "" {
		quem = "sistema"
	}
	return domain.AuditLog{
		ID:       hex.EncodeToString(id[:]),
		Slug:     slug,
		Operacao: operacao,
		Quem:     quem,
		Quando:   time.Now().UTC(),
		Detalhes: detalhes,
	}, nil
}
