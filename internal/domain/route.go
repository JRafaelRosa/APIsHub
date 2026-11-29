package domain

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

var (
	ErrRotaNaoEncontrada = errors.New("rota não encontrada")
	ErrSlugDuplicado     = errors.New("slug duplicado")
	ErrURLInvalida       = errors.New("URL inválida")
	ErrNomeInvalido      = errors.New("nome inválido")
	ErrSlugInvalido      = errors.New("slug inválido")
)

// APIRoute representa os metadados de uma API cadastrada no APIHub.
type APIRoute struct {
	ID          string    `json:"id"`
	Nome        string    `json:"nome"`
	Descricao   string    `json:"descricao"`
	Slug        string    `json:"slug"`
	URLOriginal string    `json:"url_original"`
	Ativa       bool      `json:"ativa"`
	CriadaEm    time.Time `json:"criada_em"`
}

func (r *APIRoute) Validar() error {
	if r == nil || strings.TrimSpace(r.Nome) == "" {
		return ErrNomeInvalido
	}
	if !slugValido(r.Slug) {
		return ErrSlugInvalido
	}
	if !URLValida(r.URLOriginal) {
		return ErrURLInvalida
	}
	return nil
}

func slugValido(slug string) bool {
	if slug == "" || strings.TrimSpace(slug) != slug || strings.HasPrefix(slug, "/") || strings.HasSuffix(slug, "/") {
		return false
	}
	for _, segmento := range strings.Split(slug, "/") {
		if segmento == "" {
			return false
		}
		for _, caractere := range segmento {
			if (caractere < 'a' || caractere > 'z') &&
				(caractere < '0' || caractere > '9') &&
				caractere != '-' && caractere != '_' {
				return false
			}
		}
	}
	return true
}

func URLValida(valor string) bool {
	if strings.TrimSpace(valor) != valor || valor == "" {
		return false
	}
	destino, err := url.Parse(valor)
	return err == nil &&
		(destino.Scheme == "http" || destino.Scheme == "https") &&
		destino.Hostname() != ""
}
