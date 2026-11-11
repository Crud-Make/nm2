package agente

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato nas rotas do retorno (spec 028).
const (
	corpoMaxRetorno  = 4096
	corpoMaxCancelar = 1024
)

// RotasRetorno são as rotas do retorno (spec 028): equipe e agente pelo mesmo caso de uso (decisão 007); atendente e
// admin. A fila agenda o disparo na transação do retorno.
func (m *Modulo) RotasRetorno(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/conversas/{id}/retorno", Handler: proteger(240, m.verRetornoHTTP)},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/retorno",
			Handler: limitarCorpo(corpoMaxRetorno, proteger(30, m.gravarRetornoHTTP(fila, AgendarRetorno, http.StatusCreated)))},
		{Metodo: http.MethodPatch, Caminho: "/v1/conversas/{id}/retorno",
			Handler: limitarCorpo(corpoMaxRetorno, proteger(30, m.gravarRetornoHTTP(fila, RemarcarRetorno, http.StatusOK)))},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/retorno/cancelar",
			Handler: limitarCorpo(corpoMaxCancelar, proteger(30, m.cancelarRetornoHTTP))},
	}
}

func (m *Modulo) verRetornoHTTP(w http.ResponseWriter, r *http.Request) {
	conv, ok := m.conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	ret, err := VerRetorno(r.Context(), m.pool, quem.TenantID, conv)
	if errors.Is(err, ErrSemRetorno) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	m.responderRetorno(w, r, http.StatusOK, ret, err)
}

// gravarRetorno é AgendarRetorno ou RemarcarRetorno.
type gravarRetorno func(ctx context.Context, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], p PedidoRetorno, agora time.Time) (Retorno, error)

// gravarRetornoHTTP é o POST (agendar) e o PATCH (remarcar): o mesmo corpo RetornoNovo.
func (m *Modulo) gravarRetornoHTTP(fila *river.Client[pgx.Tx], gravar gravarRetorno, status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conv, ok := m.conversaDaRota(w, r)
		if !ok {
			return
		}
		var corpo struct {
			Motivo     string    `json:"motivo"`
			ParaQuando time.Time `json:"paraQuando"`
			Prometido  string    `json:"prometido"`
		}
		if !lerCorpo(w, r, corpoMaxRetorno, &corpo) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		ret, err := gravar(r.Context(), m.pool, fila, PedidoRetorno{
			Tenant: quem.TenantID, Conversa: conv, Usuario: quem.UsuarioID,
			Novo: NovoRetorno{Motivo: corpo.Motivo, Prometido: corpo.Prometido, ParaQuando: corpo.ParaQuando},
		}, m.agora())
		m.responderRetorno(w, r, status, ret, err)
	}
}

func (m *Modulo) cancelarRetornoHTTP(w http.ResponseWriter, r *http.Request) {
	conv, ok := m.conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Motivo string `json:"motivo"`
	}
	if !lerCorpo(w, r, corpoMaxCancelar, &corpo) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	ret, err := CancelarRetorno(r.Context(), m.pool, quem.TenantID, conv, quem.UsuarioID, corpo.Motivo)
	m.responderRetorno(w, r, http.StatusOK, ret, err)
}

// responderRetorno traduz os erros do retorno; 409 e 422 levam o detail que ensina (cenários 2 e 3).
func (m *Modulo) responderRetorno(w http.ResponseWriter, r *http.Request, status int, ret Retorno, err error) {
	var ja *JaTemRetornoError
	var fora *ForaDaFaixaError
	switch {
	case errors.As(err, &ja):
		problemaComDetalhe(w, http.StatusConflict, "Já há retorno agendado", ja.Error())
	case errors.As(err, &fora):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "Data fora da faixa", fora.Error())
	case errors.Is(err, ErrConversaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case errors.Is(err, ErrSemRetorno):
		sessao.Problema(w, http.StatusNotFound, "retorno nao encontrado")
	case err != nil:
		falhar(w, r, "retorno", err)
	default:
		corpo, errNome := m.retornoJSON(r, ret)
		if errNome != nil {
			falhar(w, r, "nome de quem agendou", errNome)
			return
		}
		responder(w, status, corpo)
	}
}

// conversaDaRota lê o id e confere a conversa no escritório antes do corpo: a de outro dá 404 sem olhar nada.
func (m *Modulo) conversaDaRota(w http.ResponseWriter, r *http.Request) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return id, false
	}
	quem, _ := sessao.Ler(r.Context())
	if err := conversaDoTenant(r.Context(), m.pool, quem.TenantID, id); err != nil {
		m.responderRetorno(w, r, 0, Retorno{}, err)
		return id, false
	}
	return id, true
}

func problemaComDetalhe(w http.ResponseWriter, status int, titulo, detalhe string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "title": titulo, "detail": detalhe}) // cliente que já foi embora não é erro
}

// retornoJSON é o schema Retorno do contrato; agendadoPor é "agente" ou o nome de quem da equipe agendou.
type retornoJSON struct {
	ID                 string     `json:"id"`
	ConversaID         string     `json:"conversaId"`
	Motivo             string     `json:"motivo"`
	Prometido          string     `json:"prometido"`
	ParaQuando         time.Time  `json:"paraQuando"`
	AgendadoPor        string     `json:"agendadoPor"`
	CriadoEm           time.Time  `json:"criadoEm"`
	CanceladoEm        *time.Time `json:"canceladoEm,omitempty"`
	MotivoCancelamento string     `json:"motivoCancelamento,omitempty"`
}

func (m *Modulo) retornoJSON(r *http.Request, ret Retorno) (retornoJSON, error) {
	j := retornoJSON{
		ID: ret.ID.String(), ConversaID: ret.ConversaID.String(), Motivo: ret.Motivo, Prometido: ret.Prometido,
		ParaQuando: ret.ParaQuando, AgendadoPor: "agente", CriadoEm: ret.CriadoEm, MotivoCancelamento: ret.MotivoCancelamento,
	}
	if !ret.CanceladoEm.IsZero() {
		j.CanceladoEm = &ret.CanceladoEm
	}
	if ret.AgendadoPor.Valid {
		quem, _ := sessao.Ler(r.Context())
		nomes, err := m.nomes(r.Context(), quem.TenantID, []pgtype.UUID{ret.AgendadoPor})
		if err != nil {
			return retornoJSON{}, err
		}
		j.AgendadoPor = nomes[ret.AgendadoPor]
	}
	return j, nil
}
