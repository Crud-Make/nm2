package agente

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato nas rotas da consulta que são ferramentas do agente (spec 021).
const (
	corpoMaxConsulta = 8192
	corpoMaxFechar   = 2048
)

// RotasConsultaAgente são as rotas das ferramentas consultar_equipe, atualizar_consulta e fechar_consulta: equipe e
// agente pelo mesmo caso de uso (decisão 007); atendente e admin.
func (m *Modulo) RotasConsultaAgente(v sessao.Validador) []rota.Rota {
	proteger := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/consultas",
			Handler: limitarCorpo(corpoMaxConsulta, proteger(m.abrirConsultaHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/consultas/{id}/atualizar",
			Handler: limitarCorpo(corpoMaxConsulta, proteger(m.atualizarConsultaHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/consultas/{id}/fechar",
			Handler: limitarCorpo(corpoMaxFechar, proteger(m.fecharConsultaHTTP))},
	}
}

func (m *Modulo) abrirConsultaHTTP(w http.ResponseWriter, r *http.Request) {
	conv, ok := m.conversaDaRota(w, r)
	if !ok {
		return
	}
	var nova NovaConsulta
	if !lerCorpo(w, r, corpoMaxConsulta, &nova) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c, err := AbrirConsulta(r.Context(), m.pool, PedidoConsulta{
		Tenant: quem.TenantID, Conversa: conv, Usuario: quem.UsuarioID, Origem: OrigemAgente, Nova: nova,
	})
	m.responderConsulta(w, r, http.StatusCreated, c, err)
}

func (m *Modulo) atualizarConsultaHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Texto string `json:"texto"`
	}
	m.mudarConsultaHTTP(w, r, corpoMaxConsulta, &corpo, func() string { return corpo.Texto }, AtualizarConsulta)
}

func (m *Modulo) fecharConsultaHTTP(w http.ResponseWriter, r *http.Request) {
	var corpo struct {
		Motivo string `json:"motivo"`
	}
	m.mudarConsultaHTTP(w, r, corpoMaxFechar, &corpo, func() string { return corpo.Motivo }, FecharConsulta)
}

// mudarConsultaHTTP confere a consulta antes do corpo: id inválido ou de outro escritório é 404 sem olhar nada.
func (m *Modulo) mudarConsultaHTTP(w http.ResponseWriter, r *http.Request, maximo int64, corpo any, texto func() string, mudar mudarConsulta) {
	var id pgtype.UUID
	if err := id.Scan(r.PathValue("id")); err != nil {
		sessao.Problema(w, http.StatusNotFound, "consulta nao encontrada")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := consultaDoTenant(r.Context(), m.pool, quem.TenantID, id); err != nil {
		m.responderConsulta(w, r, 0, Consulta{}, err)
		return
	}
	if !lerCorpo(w, r, maximo, corpo) {
		return
	}
	c, err := mudar(r.Context(), m.pool, PedidoMudanca{Tenant: quem.TenantID, Consulta: id, Usuario: quem.UsuarioID, Texto: texto()})
	m.responderConsulta(w, r, http.StatusOK, c, err)
}

// responderConsulta traduz os erros da consulta; o resto vai para falhar (400 de campo, 500 sem detalhe).
func (m *Modulo) responderConsulta(w http.ResponseWriter, r *http.Request, status int, c Consulta, err error) {
	switch {
	case errors.Is(err, ErrConversaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case errors.Is(err, ErrConsultaNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "consulta nao encontrada")
	case errors.Is(err, ErrJaTemConsulta):
		sessao.Problema(w, http.StatusConflict, "Já existe consulta aberta nesta conversa")
	case errors.Is(err, ErrConsultaForaDoEstado):
		sessao.Problema(w, http.StatusConflict, "A consulta não está esperando isso")
	case err != nil:
		falhar(w, r, "consulta", err)
	default:
		quem, _ := sessao.Ler(r.Context())
		nomes, errNome := m.nomes(r.Context(), quem.TenantID, c.Usuarios())
		if errNome != nil {
			falhar(w, r, "nomes da consulta", errNome)
			return
		}
		responder(w, status, c.JSON(nomes))
	}
}
