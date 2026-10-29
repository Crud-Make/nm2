package agente

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxResponder é o x-limites corpo-max do POST /v1/consultas/{id}/responder.
const corpoMaxResponder = 8192

// RotasConsultaEquipe são as rotas da equipe na consulta (spec 021): ver as consultas da conversa e responder.
// Atendente e admin; a fila enfileira o turno da resposta na transação da resposta.
func (m *Modulo) RotasConsultaEquipe(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/consultas", Handler: proteger(240, m.listarConsultasHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/consultas/{id}/responder",
			Handler: limitarCorpo(corpoMaxResponder, proteger(60, m.responderConsultaHTTP(fila)))},
	}
}

func (m *Modulo) listarConsultasHTTP(w http.ResponseWriter, r *http.Request) {
	var conv pgtype.UUID
	if err := conv.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	cs, err := ListarConsultas(r.Context(), m.pool, quem.TenantID, conv)
	if errors.Is(err, ErrConversaNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "listar consultas", err)
		return
	}
	var ids []pgtype.UUID
	for _, c := range cs {
		ids = append(ids, c.Usuarios()...)
	}
	nomes, err := m.nomes(r.Context(), quem.TenantID, ids)
	if err != nil {
		falhar(w, r, "nomes de quem respondeu", err)
		return
	}
	itens := make([]ConsultaJSON, len(cs))
	for i, c := range cs {
		itens[i] = c.JSON(nomes)
	}
	responder(w, http.StatusOK, map[string][]ConsultaJSON{"itens": itens})
}

// responderConsultaHTTP: a consulta de outro escritório dá 404 antes de ler o corpo.
func (m *Modulo) responderConsultaHTTP(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id pgtype.UUID
		if err := id.Scan(r.PathValue("id")); err != nil {
			sessao.Problema(w, http.StatusNotFound, "consulta nao encontrada")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := consultaDoTenant(r.Context(), m.pool, quem.TenantID, id); err != nil {
			m.responderConsulta(w, r, Consulta{}, err)
			return
		}
		var corpo struct {
			Acao  string `json:"acao"`
			Texto string `json:"texto"`
		}
		if !lerCorpo(w, r, corpoMaxResponder, &corpo) {
			return
		}
		c, err := ResponderConsulta(r.Context(), m.pool, fila, PedidoResposta{
			Tenant: quem.TenantID, Consulta: id, Usuario: quem.UsuarioID, Acao: corpo.Acao, Texto: corpo.Texto,
		})
		m.responderConsulta(w, r, c, err)
	}
}

// responderConsulta traduz os erros da resposta; a conversa já assumida por outro também é 409.
func (m *Modulo) responderConsulta(w http.ResponseWriter, r *http.Request, c Consulta, err error) {
	switch {
	case errors.Is(err, ErrConsultaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "consulta nao encontrada")
	case errors.Is(err, ErrConsultaForaDoEstado):
		sessao.Problema(w, http.StatusConflict, "a consulta nao esta esperando a equipe")
	case errors.As(err, new(*conversa.JaAssumidaError)):
		sessao.Problema(w, http.StatusConflict, "a conversa ja foi assumida por outro atendente")
	case err != nil:
		falhar(w, r, "responder consulta", err)
	default:
		quem, _ := sessao.Ler(r.Context())
		nomes, errNome := m.nomes(r.Context(), quem.TenantID, c.Usuarios())
		if errNome != nil {
			falhar(w, r, "nomes de quem respondeu", errNome)
			return
		}
		responder(w, http.StatusOK, c.JSON(nomes))
	}
}
