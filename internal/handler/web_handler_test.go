package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebHandlerServePaginaHTML(t *testing.T) {
	mux := http.NewServeMux()
	RegisterWebHandler(mux)
	mux.Handle("/apihub/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	resposta := httptest.NewRecorder()
	mux.ServeHTTP(resposta, httptest.NewRequest(http.MethodGet, "/", nil))

	if resposta.Code != http.StatusOK {
		t.Fatalf("status esperado %d, recebido %d", http.StatusOK, resposta.Code)
	}
	if tipo := resposta.Header().Get("Content-Type"); !strings.HasPrefix(tipo, "text/html") {
		t.Fatalf("Content-Type esperado text/html, recebido %q", tipo)
	}
	if !strings.Contains(resposta.Body.String(), "APIHub") {
		t.Fatalf("página HTML esperada no corpo: %q", resposta.Body.String())
	}

	proxyResponse := httptest.NewRecorder()
	mux.ServeHTTP(proxyResponse, httptest.NewRequest(http.MethodGet, "/apihub/rota", nil))
	if proxyResponse.Code != http.StatusNoContent {
		t.Fatalf("status da rota /apihub/ esperado %d, recebido %d", http.StatusNoContent, proxyResponse.Code)
	}
}
