package painel

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const corpoMaxPrioridades = 8192

// Rotas são as quatro rotas do Bom dia (spec 093), só admin.
func (c *Caco) Rotas(v sessao.Validador) []rota.Rota {
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/painel/bom-dia",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(60, time.Minute), c.httpVer)},
		{Metodo: http.MethodPost, Caminho: "/v1/painel/bom-dia/refazer",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(6, time.Minute), c.httpRefazer)},
		{Metodo: http.MethodGet, Caminho: "/v1/painel/bom-dia/situacoes/{tipo}",
			Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(60, time.Minute), c.httpRegistros)},
		{Metodo: http.MethodPut, Caminho: "/v1/painel/bom-dia/prioridades",
			Handler: sessao.LimitarCorpo(corpoMaxPrioridades, sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), c.httpAprovar))},
	}
}

func (c *Caco) httpVer(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	b, err := c.Ver(r.Context(), quem, time.Now())
	escreverJSON(w, r, b, err)
}

func (c *Caco) httpRefazer(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	b, err := c.Refazer(r.Context(), quem, time.Now())
	escreverJSON(w, r, b, err)
}

func (c *Caco) httpRegistros(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	itens, err := c.Registros(r.Context(), quem, r.PathValue("tipo"), time.Now())
	if errors.Is(err, ErrTipoSituacao) {
		sessao.Problema(w, http.StatusNotFound, "Situação desconhecida")
		return
	}
	escreverJSON(w, r, struct {
		Itens []RegistroSituacao `json:"itens"`
	}{itens}, err)
}

func (c *Caco) httpAprovar(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	var corpo struct {
		Prioridades []PrioridadeBomDia `json:"prioridades"`
	}
	if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "Corpo grande demais")
			return
		}
		sessao.Problema(w, http.StatusUnprocessableEntity, "Prioridades inválidas")
		return
	}
	for i := range corpo.Prioridades {
		corpo.Prioridades[i].Situacao = ""
	}
	b, err := c.Aprovar(r.Context(), quem, time.Now(), corpo.Prioridades)
	if errors.Is(err, ErrPrioridades) {
		sessao.Problema(w, http.StatusUnprocessableEntity, "Até 5 prioridades, cada uma com texto de até 300 caracteres e ordem de 1 a 5")
		return
	}
	escreverJSON(w, r, b, err)
}

func escreverJSON(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err != nil {
		slog.ErrorContext(r.Context(), "painel: bom dia", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "Não foi possível ler o Bom dia agora")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.WarnContext(r.Context(), "painel: escrever resposta", "erro", err)
	}
}
