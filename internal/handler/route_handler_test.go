package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/usuario/apishub/internal/domain"
	"github.com/usuario/apishub/internal/proxy"
	"github.com/usuario/apishub/internal/repository"
	"github.com/usuario/apishub/internal/service"
)

func TestCatalogoCriaListaERetornaConflitoParaSlugDuplicado(t *testing.T) {
	routeService := service.NewRouteService(repository.NewMemoryRouteRepository(), repository.NewInMemoryAuditRepository())
	mux := http.NewServeMux()
	RegisterRouteHandlers(mux, routeService)

	vazio := httptest.NewRecorder()
	mux.ServeHTTP(vazio, httptest.NewRequest(http.MethodGet, "/api/catalogo", nil))
	if vazio.Code != http.StatusOK || strings.TrimSpace(vazio.Body.String()) != "[]" {
		t.Fatalf("catálogo vazio inesperado: status=%d body=%q", vazio.Code, vazio.Body.String())
	}

	payload := `{"nome":"Clima regional","descricao":"Previsão por região","slug":"clima/regiao","url_original":"https://api.example.com/v1"}`
	criar := func() *httptest.ResponseRecorder {
		resposta := httptest.NewRecorder()
		requisicao := httptest.NewRequest(http.MethodPost, "/api/rotas", strings.NewReader(payload))
		requisicao.Header.Set("X-Operador", "teste")
		mux.ServeHTTP(resposta, requisicao)
		return resposta
	}

	resposta := criar()
	if resposta.Code != http.StatusCreated {
		t.Fatalf("status POST esperado %d, recebido %d: %s", http.StatusCreated, resposta.Code, resposta.Body)
	}
	var criada struct {
		ID           string `json:"id"`
		Nome         string `json:"nome"`
		Descricao    string `json:"descricao"`
		Slug         string `json:"slug"`
		URLMascarada string `json:"url_mascarada"`
		URLOriginal  string `json:"url_original"`
	}
	if err := json.Unmarshal(resposta.Body.Bytes(), &criada); err != nil {
		t.Fatal(err)
	}
	if criada.ID == "" || criada.Nome != "Clima regional" || criada.Descricao != "Previsão por região" ||
		criada.Slug != "clima/regiao" || criada.URLOriginal != "https://api.example.com/v1" ||
		criada.URLMascarada != "http://example.com/apihub/clima/regiao" {
		t.Fatalf("resposta de cadastro inesperada: %+v", criada)
	}
	if duplicada := criar(); duplicada.Code != http.StatusConflict {
		t.Fatalf("status para slug duplicado esperado %d, recebido %d", http.StatusConflict, duplicada.Code)
	}
	historico, err := routeService.ListarHistorico(context.Background(), "clima/regiao")
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 1 {
		t.Fatalf("conflito 409 não deve gerar registro adicional: %+v", historico)
	}

	listar := httptest.NewRecorder()
	mux.ServeHTTP(listar, httptest.NewRequest(http.MethodGet, "/api/catalogo", nil))
	if listar.Code != http.StatusOK {
		t.Fatalf("status GET esperado %d, recebido %d", http.StatusOK, listar.Code)
	}
	var catalogo []struct {
		ID           string `json:"id"`
		Nome         string `json:"nome"`
		Descricao    string `json:"descricao"`
		Slug         string `json:"slug"`
		URLMascarada string `json:"url_mascarada"`
		URLOriginal  string `json:"url_original"`
	}
	if err := json.Unmarshal(listar.Body.Bytes(), &catalogo); err != nil {
		t.Fatal(err)
	}
	if len(catalogo) != 1 {
		t.Fatalf("catálogo inesperado: %+v", catalogo)
	}
	item := catalogo[0]
	if item.ID != criada.ID || item.Nome != "Clima regional" || item.Descricao != "Previsão por região" ||
		item.Slug != "clima/regiao" || item.URLMascarada != "http://example.com/apihub/clima/regiao" ||
		item.URLOriginal != "https://api.example.com/v1" {
		t.Fatalf("campos do item no catálogo inesperados: %+v", item)
	}
}

func TestAtualizarRemoverERetornar404NoProxy(t *testing.T) {
	antigo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "destino antigo")
	}))
	defer antigo.Close()
	novo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = io.WriteString(w, "destino novo")
	}))
	defer novo.Close()

	repo := repository.NewMemoryRouteRepository()
	routeService := service.NewRouteService(repo, repository.NewInMemoryAuditRepository())
	if err := routeService.Cadastrar(context.Background(), &domain.APIRoute{
		ID: "1", Nome: "Pagamento Pix", Slug: "pagamento/pix", URLOriginal: antigo.URL, Ativa: true,
	}, "setup"); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	RegisterRouteHandlers(mux, routeService)
	mux.Handle("/apihub/", proxy.NewReverseProxyAdapter(routeService, 0))

	put := httptest.NewRequest(http.MethodPut, "/api/rotas/pagamento/pix", strings.NewReader(`{"url_original":"`+novo.URL+`"}`))
	put.Header.Set("Content-Type", "application/json")
	putResponse := httptest.NewRecorder()
	mux.ServeHTTP(putResponse, put)
	if putResponse.Code != http.StatusOK {
		t.Fatalf("status PUT esperado %d, recebido %d: %s", http.StatusOK, putResponse.Code, putResponse.Body)
	}
	if !strings.Contains(putResponse.Body.String(), `"slug":"pagamento/pix"`) ||
		!strings.Contains(putResponse.Body.String(), `"url_original":"`+novo.URL+`"`) {
		t.Fatalf("resposta PUT inesperada: %s", putResponse.Body)
	}

	proxied := httptest.NewRecorder()
	mux.ServeHTTP(proxied, httptest.NewRequest(http.MethodGet, "/apihub/pagamento/pix", nil))
	if proxied.Code != http.StatusAccepted || proxied.Body.String() != "destino novo" {
		t.Fatalf("proxy não encaminhou ao destino atualizado: status=%d body=%q", proxied.Code, proxied.Body.String())
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/api/rotas/pagamento/pix", nil)
	deleteResponse := httptest.NewRecorder()
	mux.ServeHTTP(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNoContent || deleteResponse.Body.Len() != 0 {
		t.Fatalf("resposta DELETE inesperada: status=%d body=%q", deleteResponse.Code, deleteResponse.Body.String())
	}

	proxied = httptest.NewRecorder()
	mux.ServeHTTP(proxied, httptest.NewRequest(http.MethodGet, "/apihub/pagamento/pix", nil))
	if proxied.Code != http.StatusNotFound {
		t.Fatalf("proxy após remoção esperado %d, recebido %d", http.StatusNotFound, proxied.Code)
	}
}

func TestEndpointsDeRotaRetornamErrosDeValidacaoENaoEncontrada(t *testing.T) {
	audit := repository.NewInMemoryAuditRepository()
	routeService := service.NewRouteService(repository.NewMemoryRouteRepository(), audit)
	mux := http.NewServeMux()
	RegisterRouteHandlers(mux, routeService)

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "URL inválida", method: http.MethodPut, path: "/api/rotas/inexistente", body: `{"url_original":"ftp://destino.example"}`, status: http.StatusBadRequest},
		{name: "payload inválido", method: http.MethodPut, path: "/api/rotas/inexistente", body: `{`, status: http.StatusBadRequest},
		{name: "rota inexistente no PUT", method: http.MethodPut, path: "/api/rotas/inexistente", body: `{"url_original":"https://destino.example"}`, status: http.StatusNotFound},
		{name: "rota inexistente no DELETE", method: http.MethodDelete, path: "/api/rotas/inexistente", status: http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			mux.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("status esperado %d, recebido %d: %s", test.status, response.Code, response.Body)
			}
		})
	}
	historico, err := audit.Listar(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 0 {
		t.Fatalf("erros 400/404 não devem gerar histórico: %+v", historico)
	}
}

func TestHistoricoHTTPRegistraMutacoesFiltraSlugEIgnoraFalhas(t *testing.T) {
	audit := repository.NewInMemoryAuditRepository()
	routeService := service.NewRouteService(repository.NewMemoryRouteRepository(), audit)
	mux := http.NewServeMux()
	RegisterRouteHandlers(mux, routeService)
	chamar := func(method, path, body, operador string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if operador != "" {
			request.Header.Set("X-Operador", operador)
		}
		mux.ServeHTTP(response, request)
		return response
	}

	criada := chamar(http.MethodPost, "/api/rotas", `{"nome":"Clima","slug":"clima/regiao","url_original":"https://antiga.example"}`, "bia")
	if criada.Code != http.StatusCreated {
		t.Fatalf("POST esperado %d, recebido %d: %s", http.StatusCreated, criada.Code, criada.Body)
	}
	editada := chamar(http.MethodPut, "/api/rotas/clima/regiao", `{"url_original":"https://nova.example"}`, "bia")
	if editada.Code != http.StatusOK {
		t.Fatalf("PUT esperado %d, recebido %d: %s", http.StatusOK, editada.Code, editada.Body)
	}
	excluida := chamar(http.MethodDelete, "/api/rotas/clima/regiao", "", "bia")
	if excluida.Code != http.StatusNoContent {
		t.Fatalf("DELETE esperado %d, recebido %d", http.StatusNoContent, excluida.Code)
	}

	if response := chamar(http.MethodPost, "/api/rotas", `{"nome":"","slug":"ruim","url_original":"https://destino.example"}`, "bia"); response.Code != http.StatusBadRequest {
		t.Fatalf("POST inválido esperado 400, recebido %d", response.Code)
	}
	if response := chamar(http.MethodPut, "/api/rotas/ausente", `{"url_original":"https://destino.example"}`, "bia"); response.Code != http.StatusNotFound {
		t.Fatalf("PUT inexistente esperado 404, recebido %d", response.Code)
	}
	if response := chamar(http.MethodDelete, "/api/rotas/ausente", "", "bia"); response.Code != http.StatusNotFound {
		t.Fatalf("DELETE inexistente esperado 404, recebido %d", response.Code)
	}

	resposta := chamar(http.MethodGet, "/api/historico?slug=clima%2Fregiao", "", "")
	if resposta.Code != http.StatusOK || !strings.Contains(resposta.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("GET histórico inesperado: status=%d content-type=%q body=%s", resposta.Code, resposta.Header().Get("Content-Type"), resposta.Body)
	}
	var historico []domain.AuditLog
	if err := json.Unmarshal(resposta.Body.Bytes(), &historico); err != nil {
		t.Fatal(err)
	}
	if len(historico) != 3 || historico[0].Operacao != domain.OperacaoExclusao ||
		historico[1].Detalhes != "https://antiga.example -> https://nova.example" ||
		historico[2].Operacao != domain.OperacaoCriacao || historico[0].Quem != "bia" {
		t.Fatalf("histórico filtrado inesperado: %+v", historico)
	}

	semCorrespondencias := chamar(http.MethodGet, "/api/historico?slug=inexistente", "", "")
	if semCorrespondencias.Code != http.StatusOK || strings.TrimSpace(semCorrespondencias.Body.String()) != "[]" {
		t.Fatalf("histórico sem resultados deve retornar []: status=%d body=%q", semCorrespondencias.Code, semCorrespondencias.Body.String())
	}
	todos := chamar(http.MethodGet, "/api/historico", "", "")
	if err := json.Unmarshal(todos.Body.Bytes(), &historico); err != nil {
		t.Fatal(err)
	}
	if len(historico) != 3 {
		t.Fatalf("falhas 400/404 não devem gerar histórico; recebido %+v", historico)
	}
}

func TestHistoricoHTTPMilRegistrosAbaixoDe200ms(t *testing.T) {
	audit := repository.NewInMemoryAuditRepository()
	ctx := context.Background()
	base := time.Now().UTC()
	for i := 0; i < 1000; i++ {
		if err := audit.Registrar(ctx, domain.AuditLog{
			ID:       fmt.Sprintf("id-%d", i),
			Slug:     fmt.Sprintf("rota-%d", i%10),
			Operacao: domain.OperacaoCriacao,
			Quem:     "teste",
			Quando:   base.Add(time.Duration(i) * time.Nanosecond),
			Detalhes: fmt.Sprintf("alteração %d", i),
		}); err != nil {
			t.Fatal(err)
		}
	}

	routeService := service.NewRouteService(repository.NewMemoryRouteRepository(), audit)
	mux := http.NewServeMux()
	RegisterRouteHandlers(mux, routeService)
	server := httptest.NewServer(mux)
	defer server.Close()

	inicio := time.Now()
	response, err := http.Get(server.URL + "/api/historico")
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(response.Body)
	closeErr := response.Body.Close()
	duracao := time.Since(inicio)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status esperado %d, recebido %d: %s", http.StatusOK, response.StatusCode, body)
	}
	var registros []domain.AuditLog
	if err := json.Unmarshal(body, &registros); err != nil {
		t.Fatal(err)
	}
	if len(registros) != 1000 {
		t.Fatalf("esperados 1000 registros na resposta HTTP, recebidos %d", len(registros))
	}
	if duracao >= 200*time.Millisecond {
		t.Fatalf("GET /api/historico com 1000 registros excedeu 200ms: %s", duracao)
	}
	t.Logf("GET /api/historico com 1000 registros respondeu em %s", duracao)
}
