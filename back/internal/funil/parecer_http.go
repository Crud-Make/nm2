package funil

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// pareceresPorMinuto é o x-limites do parecer: cada um pode custar IA.
const pareceresPorMinuto = 10

// RotasParecer entrega o parecer do contato (spec 036-C). O envio da mensagem sugerida é a rota de envio da conversa.
func RotasParecer(v sessao.Validador, p *Parecerista) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(pareceresPorMinuto, time.Minute), p.parecerHTTP)
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/parecer", Handler: h}}
}

func (p *Parecerista) parecerHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		sessao.Problema(w, http.StatusNotFound, tituloContato)
		return
	}
	res, err := p.Parecer(r.Context(), tenant, id)
	if err != nil {
		falhar(w, r, "parecer do contato", err)
		return
	}
	responder(w, http.StatusOK, res)
}
