package contato

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Página da lista, iguais ao contrato.
const (
	listaPadrao = 50
	listaMaxima = 100
)

type linhaJSON struct {
	ID              string    `json:"id"`
	Nome            string    `json:"nome"`
	Canal           string    `json:"canal"`
	Telefone        string    `json:"telefone,omitempty"`
	Etiquetas       []string  `json:"etiquetas"`
	Etapa           string    `json:"etapa,omitempty"`
	UltimaAtividade time.Time `json:"ultimaAtividade"`
	ConversaID      string    `json:"conversaId,omitempty"`
	Bloqueado       bool      `json:"bloqueado"`
}

type paginaJSON struct {
	Itens   []linhaJSON `json:"itens"`
	Proximo string      `json:"proximo,omitempty"`
}

func rotaLista(v sessao.Validador, pool *pgxpool.Pool) rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), func(w http.ResponseWriter, r *http.Request) {
		listaHTTP(w, r, pool)
	})
	return rota.Rota{Metodo: http.MethodGet, Caminho: "/v1/contatos/lista", Handler: h}
}

func listaHTTP(w http.ResponseWriter, r *http.Request, pool Banco) {
	q := r.URL.Query()
	termo, apos, lim, titulo := lerLista(q.Get("busca"), q.Get("cursor"), q.Get("limite"))
	if titulo != "" {
		sessao.Problema(w, http.StatusBadRequest, titulo)
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	pg, err := Listar(r.Context(), pool, tenant, termo, apos, lim)
	if err != nil {
		slog.ErrorContext(r.Context(), "contatos: lista", "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
		return
	}
	if q.Get("busca") != "" { // sem o termo nem dado pessoal: só o tamanho, se é telefone e quantos vieram
		slog.InfoContext(r.Context(), "contato.lista_buscada.v1", "tenant_id", tenant.String(),
			"tamanho", len([]rune(q.Get("busca"))), "so_digitos", termo.Digitos != nil, "achados", len(pg.Linhas))
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(paginaParaJSON(pg)); err != nil {
		slog.Warn("contatos: escrever lista", "erro", err) // cliente que já foi embora
	}
}

// lerLista valida a query; o título não vazio é o 400, sem detalhe interno.
func lerLista(busca, cursor, limite string) (Termo, *Cursor, int32, string) {
	var termo Termo
	if busca != "" {
		var err error
		if termo, err = NormalizarBusca(busca); err != nil {
			return Termo{}, nil, 0, "busca invalida"
		}
	}
	lim := int32(listaPadrao)
	if limite != "" {
		n, err := strconv.ParseInt(limite, 10, 32)
		if err != nil || n < 1 || n > listaMaxima {
			return Termo{}, nil, 0, "limite invalido"
		}
		lim = int32(n)
	}
	if cursor == "" {
		return termo, nil, lim, ""
	}
	c, err := decodificarCursor(cursor)
	if err != nil {
		return Termo{}, nil, 0, "cursor invalido"
	}
	return termo, &c, lim, ""
}

func paginaParaJSON(pg Pagina) paginaJSON {
	out := paginaJSON{Itens: make([]linhaJSON, len(pg.Linhas))}
	if pg.Proximo != nil {
		out.Proximo = pg.Proximo.codificar()
	}
	for i, l := range pg.Linhas {
		j := linhaJSON{ID: l.ID.String(), Nome: l.Nome, Canal: l.Canal, Etiquetas: l.Etiquetas,
			Etapa: l.Etapa.String, UltimaAtividade: l.UltimaAtividade, Bloqueado: l.Bloqueado}
		if j.Etiquetas == nil {
			j.Etiquetas = []string{}
		}
		if l.Canal == "whatsapp" {
			j.Telefone = l.IDExterno
		}
		if l.ConversaID.Valid {
			j.ConversaID = l.ConversaID.String()
		}
		out.Itens[i] = j
	}
	return out
}
