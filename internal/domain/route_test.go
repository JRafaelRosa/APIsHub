package domain

import (
	"errors"
	"testing"
)

func TestAPIRouteValidar(t *testing.T) {
	testes := []struct {
		nome string
		rota *APIRoute
		erro error
	}{
		{
			nome: "rota válida",
			rota: &APIRoute{Nome: "Clima regional", Slug: "clima/regiao", URLOriginal: "https://api.example.com/v1"},
		},
		{
			nome: "nome vazio",
			rota: &APIRoute{Slug: "clima", URLOriginal: "https://api.example.com"},
			erro: ErrNomeInvalido,
		},
		{
			nome: "slug inválido",
			rota: &APIRoute{Nome: "Clima", Slug: "/clima/", URLOriginal: "https://api.example.com"},
			erro: ErrSlugInvalido,
		},
		{
			nome: "URL inválida",
			rota: &APIRoute{Nome: "Clima", Slug: "clima", URLOriginal: "ftp://api.example.com"},
			erro: ErrURLInvalida,
		},
		{
			nome: "rota nula",
			erro: ErrNomeInvalido,
		},
	}

	for _, teste := range testes {
		t.Run(teste.nome, func(t *testing.T) {
			err := teste.rota.Validar()
			if !errors.Is(err, teste.erro) {
				t.Fatalf("erro esperado %v, recebido %v", teste.erro, err)
			}
		})
	}
}
