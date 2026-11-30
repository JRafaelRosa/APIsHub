package domain

import "time"

// OperacaoAuditoria identifica o tipo de alteração registrado no histórico.
type OperacaoAuditoria string

const (
	OperacaoCriacao  OperacaoAuditoria = "CRIACAO"
	OperacaoEdicao   OperacaoAuditoria = "EDICAO"
	OperacaoExclusao OperacaoAuditoria = "EXCLUSAO"
)

// AuditLog representa um evento imutável do histórico de alterações.
type AuditLog struct {
	ID       string            `json:"id"`
	Slug     string            `json:"slug"`
	Operacao OperacaoAuditoria `json:"operacao"`
	Quem     string            `json:"quem"`
	Quando   time.Time         `json:"quando"`
	Detalhes string            `json:"detalhes"`
}
