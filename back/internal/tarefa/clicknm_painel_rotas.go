package tarefa

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// RotasClickNMCards entrega a consulta de um card do painel (spec 055-I; decisão 025).
func RotasClickNMCards(v sessao.Validador, b Transacional) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/clicknm/consulta-card", Handler: limitarCorpo(corpoMaxConsulta,
		sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), consultarCardHTTP(b)))}}
}

func consultarCardHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p PedidoCard
		if err := lerCorpo(r, &p); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		res, err := ConsultarCardPainel(r.Context(), b, quem, p)
		if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "57014" {
			sessao.Problema(w, http.StatusServiceUnavailable, "A consulta do card demorou demais; tente um filtro menor")
			return
		}
		if err != nil {
			falharClickNM(w, r, "consultar card", err)
			return
		}
		responder(w, http.StatusOK, res)
	}
}
