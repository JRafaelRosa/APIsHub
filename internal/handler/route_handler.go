package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/usuario/apishub/internal/domain"
	"github.com/usuario/apishub/internal/service"
)

func RegisterRouteHandlers(mux *http.ServeMux, routeService service.RouteService) {
	mux.HandleFunc("GET /api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		rotas, err := routeService.Listar(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "erro interno")
			return
		}

		resposta := make([]catalogRouteResponse, 0, len(rotas))
		for _, rota := range rotas {
			resposta = append(resposta, novaRespostaCatalogo(r, rota))
		}
		writeJSON(w, http.StatusOK, resposta)
	})

	mux.HandleFunc("POST /api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Nome        string `json:"nome"`
			Descricao   string `json:"descricao"`
			Slug        string `json:"slug"`
			URLOriginal string `json:"url_original"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&payload); err != nil {
			writeError(w, http.StatusBadRequest, "payload inválido")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "payload inválido")
			return
		}

		id, err := gerarID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "erro interno")
			return
		}
		rota := &domain.APIRoute{
			ID:          id,
			Nome:        payload.Nome,
			Descricao:   payload.Descricao,
			Slug:        payload.Slug,
			URLOriginal: payload.URLOriginal,
			Ativa:       true,
			CriadaEm:    time.Now(),
		}
		switch err := routeService.Criar(r.Context(), rota); {
		case errors.Is(err, domain.ErrSlugDuplicado):
			writeError(w, http.StatusConflict, err.Error())
		case errors.Is(err, domain.ErrNomeInvalido),
			errors.Is(err, domain.ErrSlugInvalido),
			errors.Is(err, domain.ErrURLInvalida):
			writeError(w, http.StatusBadRequest, err.Error())
		case err != nil:
			writeError(w, http.StatusInternalServerError, "erro interno")
		default:
			w.Header().Set("Location", "/api/rotas/"+rota.Slug)
			writeJSON(w, http.StatusCreated, novaRespostaCatalogo(r, rota))
		}
	})

	mux.HandleFunc("PUT /api/rotas/{slug...}", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			URLOriginal string `json:"url_original"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&payload); err != nil {
			writeError(w, http.StatusBadRequest, "payload inválido")
			return
		}
		if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "payload inválido")
			return
		}

		rota, err := routeService.AtualizarURL(r.Context(), r.PathValue("slug"), payload.URLOriginal)
		switch {
		case errors.Is(err, domain.ErrURLInvalida):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrRotaNaoEncontrada):
			writeError(w, http.StatusNotFound, err.Error())
		case err != nil:
			writeError(w, http.StatusInternalServerError, "erro interno")
		default:
			writeJSON(w, http.StatusOK, rota)
		}
	})

	mux.HandleFunc("DELETE /api/rotas/{slug...}", func(w http.ResponseWriter, r *http.Request) {
		err := routeService.Remover(r.Context(), r.PathValue("slug"))
		switch {
		case errors.Is(err, domain.ErrRotaNaoEncontrada):
			writeError(w, http.StatusNotFound, err.Error())
		case err != nil:
			writeError(w, http.StatusInternalServerError, "erro interno")
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	})
}

type catalogRouteResponse struct {
	*domain.APIRoute
	URLMascarada string `json:"url_mascarada"`
}

func novaRespostaCatalogo(r *http.Request, rota *domain.APIRoute) catalogRouteResponse {
	esquema := "http"
	if r.TLS != nil {
		esquema = "https"
	}
	return catalogRouteResponse{
		APIRoute:     rota,
		URLMascarada: esquema + "://" + r.Host + "/apihub/" + rota.Slug,
	}
}

func gerarID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}
