package tarefa

import (
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxConsulta é o corpo-max do POST consulta-tarefas no contrato.
const corpoMaxConsulta = 32768

// RotasClickNMConsulta entrega a consulta das tarefas das visualizações (spec 055-D, item 35; decisão 025).
func RotasClickNMConsulta(v sessao.Validador, b Transacional) []rota.Rota {
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/clicknm/consulta-tarefas", Handler: limitarCorpo(corpoMaxConsulta,
		sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), consultarTarefasHTTP(b)))}}
}

// corpoConsulta é o PedidoConsulta com a página opcional (padrão 1).
type corpoConsulta struct {
	PedidoConsulta
	Pagina *int `json:"pagina"`
}

func consultarTarefasHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c corpoConsulta
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		p := c.PedidoConsulta
		p.Pagina = 1
		if c.Pagina != nil {
			p.Pagina = *c.Pagina
		}
		// Sem grupo, só a primeira página (cada grupo traz as 50 primeiras); com grupo, até 1.000.000 de páginas.
		if p.Pagina < 1 || p.Pagina > 1_000_000 || (p.Grupo == nil && p.Pagina != 1) ||
			(p.Grupo != nil && utf8.RuneCountInString(*p.Grupo) > 100) {
			sessao.Problema(w, http.StatusBadRequest, "Página ou grupo inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		res, err := ConsultarTarefasClickNM(r.Context(), b, quem, p)
		if err != nil {
			falharClickNM(w, r, "consultar tarefas", err)
			return
		}
		responder(w, http.StatusOK, res)
	}
}
