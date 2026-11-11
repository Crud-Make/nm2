package agente

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxEditarRascunho é o corpo-max do contrato no PATCH do rascunho do agente.
const corpoMaxEditarRascunho = 4096

// RotasRespostaPendente são as rotas do rascunho do modo assistido (spec 053); atendente e admin.
func (m *Modulo) RotasRespostaPendente(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	const caminho = "/v1/conversas/{id}/rascunho-do-agente"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: caminho, Handler: proteger(240, m.verRespostaPendenteHTTP)},
		{Metodo: http.MethodPatch, Caminho: caminho,
			Handler: limitarCorpo(corpoMaxEditarRascunho, proteger(30, m.editarRespostaPendenteHTTP))},
		{Metodo: http.MethodDelete, Caminho: caminho, Handler: proteger(30, m.descartarRespostaPendenteHTTP)},
		{Metodo: http.MethodPost, Caminho: caminho + "/enviar", Handler: proteger(30, m.enviarRespostaPendenteHTTP(fila))},
	}
}

func (m *Modulo) verRespostaPendenteHTTP(w http.ResponseWriter, r *http.Request) {
	conv, ok := m.conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := VerRespostaPendente(r.Context(), m.pool, quem.TenantID, conv)
	if errors.Is(err, ErrSemRespostaPendente) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	m.responderPendente(w, r, p, err)
}

func (m *Modulo) editarRespostaPendenteHTTP(w http.ResponseWriter, r *http.Request) {
	conv, ok := m.conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Texto string `json:"texto"`
	}
	if !lerCorpo(w, r, corpoMaxEditarRascunho, &corpo) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := EditarRespostaPendente(r.Context(), m.pool, quem.TenantID, conv, corpo.Texto)
	m.responderPendente(w, r, p, err)
}

func (m *Modulo) descartarRespostaPendenteHTTP(w http.ResponseWriter, r *http.Request) {
	conv, ok := m.conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p, err := DescartarRespostaPendente(r.Context(), m.pool, quem.TenantID, conv, quem.UsuarioID)
	m.responderPendente(w, r, p, err)
}

func (m *Modulo) enviarRespostaPendenteHTTP(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conv, ok := m.conversaDaRota(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := m.EnviarRespostaPendente(r.Context(), fila, quem.TenantID, conv, quem.UsuarioID)
		m.responderPendente(w, r, p, err)
	}
}

// responderPendente traduz os erros; o 409 do enviar leva no title qual foi o impedimento.
func (m *Modulo) responderPendente(w http.ResponseWriter, r *http.Request, p RespostaPendente, err error) {
	var longo *conversa.TextoLongoError
	switch {
	case errors.Is(err, ErrSemRespostaPendente):
		sessao.Problema(w, http.StatusNotFound, "rascunho nao encontrado")
	case errors.Is(err, ErrTextoDoRascunho):
		sessao.Problema(w, http.StatusBadRequest, "dados invalidos")
	case errors.Is(err, ErrRespostaDecidida):
		sessao.Problema(w, http.StatusConflict, "Rascunho já decidido")
	case errors.Is(err, conversa.ErrJanelaFechada):
		sessao.Problema(w, http.StatusConflict, "Janela de 24h fechada")
	case errors.Is(err, conversa.ErrNaoEstaComIA) || errors.Is(err, contato.ErrBloqueado):
		sessao.Problema(w, http.StatusConflict, "Conversa fora do atendimento automático")
	case errors.As(err, &longo):
		sessao.Problema(w, http.StatusConflict, "Mensagem longa demais para o canal")
	case err != nil:
		falhar(w, r, "rascunho do agente", err)
	default:
		corpo, errNome := m.pendenteJSON(r, p)
		if errNome != nil {
			falhar(w, r, "nome de quem decidiu", errNome)
			return
		}
		responder(w, http.StatusOK, corpo)
	}
}

// pendenteJSON é o schema RascunhoDoAgente do contrato.
type pendenteJSON struct {
	ID            string           `json:"id"`
	ConversaID    string           `json:"conversaId"`
	TurnoID       string           `json:"turnoId"`
	TextoOriginal string           `json:"textoOriginal"`
	TextoEditado  string           `json:"textoEditado,omitempty"`
	Estado        string           `json:"estado"`
	DecididoPor   *responsavelJSON `json:"decididoPor,omitempty"`
	DecididoEm    *time.Time       `json:"decididoEm,omitempty"`
	CriadoEm      time.Time        `json:"criadoEm"`
}

type responsavelJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

func (m *Modulo) pendenteJSON(r *http.Request, p RespostaPendente) (pendenteJSON, error) {
	j := pendenteJSON{ID: p.ID.String(), ConversaID: p.ConversaID.String(), TurnoID: p.TurnoID.String(),
		TextoOriginal: p.TextoOriginal, TextoEditado: p.TextoEditado, Estado: p.Estado, CriadoEm: p.CriadoEm}
	if !p.DecididoEm.IsZero() {
		j.DecididoEm = &p.DecididoEm
	}
	if p.DecididoPor.Valid {
		quem, _ := sessao.Ler(r.Context())
		nomes, err := m.nomes(r.Context(), quem.TenantID, []pgtype.UUID{p.DecididoPor})
		if err != nil {
			return pendenteJSON{}, err
		}
		j.DecididoPor = &responsavelJSON{ID: p.DecididoPor.String(), Nome: nomes[p.DecididoPor]}
	}
	return j, nil
}
