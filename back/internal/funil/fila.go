package funil

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// maxPagina é o maximum do parâmetro pagina no contrato (a página tem 50, o lista-max).
const maxPagina = 10000

// Pendente é o schema ContatoParaTriar (item 14): texto vazio = só arquivo ou áudio; palpite ausente = sem selo.
type Pendente struct {
	ContatoID  string    `json:"contatoId"`
	ConversaID string    `json:"conversaId"`
	Nome       string    `json:"nome"`
	Telefone   string    `json:"telefone"`
	Mensagens  int64     `json:"mensagens"`
	UltimaEm   time.Time `json:"ultimaEm"`
	Texto      string    `json:"texto"`
	Palpite    string    `json:"palpite,omitempty"`
}

// Fila devolve uma página da fila de triagem e o total que espera (itens 14, 15 e 19).
func Fila(ctx context.Context, b Banco, tenant pgtype.UUID, pagina int64) ([]Pendente, int64, error) {
	q := db.New(b)
	total, err := q.ContarFilaTriagem(ctx, tenant)
	if err != nil {
		return nil, 0, fmt.Errorf("contar fila de triagem: %w", err)
	}
	linhas, err := q.FilaTriagem(ctx, db.FilaTriagemParams{TenantID: tenant, Pagina: pagina})
	if err != nil {
		return nil, 0, fmt.Errorf("listar fila de triagem: %w", err)
	}
	out := make([]Pendente, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, Pendente{l.ContatoID.String(), l.ConversaID.String(), l.Nome, l.IDExterno, l.Mensagens,
			l.UltimaEm.Time, l.Texto, l.Palpite.String})
	}
	return out, total, nil
}

func filaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pagina := int64(1)
		if p := r.URL.Query().Get("pagina"); p != "" {
			n, err := strconv.ParseInt(p, 10, 64)
			if err != nil || n < 1 || n > maxPagina {
				sessao.Problema(w, http.StatusBadRequest, "Página inválida")
				return
			}
			pagina = n
		}
		tenant, _ := sessao.TenantID(r.Context())
		itens, total, err := Fila(r.Context(), b, tenant, pagina)
		if err != nil {
			falhar(w, r, "listar fila de triagem", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens, "total": total})
	}
}
