package conversa

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Limites de corpo do x-limites de enviarTexto e enviarMidia.
const (
	corpoMaxTexto = 16384
	corpoMaxMidia = 104857600
)

// RotasEnvio devolve as rotas de envio (spec 005); enviadores tem um por canal, a fronteira com a Meta.
func (m *Modulo) RotasEnvio(v sessao.Validador, enviadores map[string]Enviador) []rota.Rota {
	m.enviadores = enviadores
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/mensagens", Handler: limitarCorpo(corpoMaxTexto, proteger(60, m.enviarTexto))},
		{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/mensagens/midia", Handler: limitarCorpo(corpoMaxMidia, proteger(30, m.enviarMidia))},
	}
}

// enviarTexto é o POST /v1/conversas/{id}/mensagens.
func (m *Modulo) enviarTexto(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo struct {
		Texto              string      `json:"texto"`
		ChaveIdempotencia  pgtype.UUID `json:"chaveIdempotencia"`
		ConfirmarBloqueado bool        `json:"confirmarBloqueado"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxTexto)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || corpo.Texto == "" || !corpo.ChaveIdempotencia.Valid {
		sessao.Problema(w, http.StatusBadRequest, "texto e chaveIdempotencia obrigatorios")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p := Pedido{TenantID: quem.TenantID, ConversaID: id, UsuarioID: quem.UsuarioID, Chave: corpo.ChaveIdempotencia, Texto: corpo.Texto,
		ConfirmarBloqueado: corpo.ConfirmarBloqueado}
	m.responderEnvio(w, r, p)
}

// responderEnvio traduz o resultado do envio no contrato: 201 também quando a Meta recusou ("falhou").
func (m *Modulo) responderEnvio(w http.ResponseWriter, r *http.Request, p Pedido) {
	item, err := m.Enviar(r.Context(), p)
	if longo, ok := errors.AsType[*TextoLongoError](err); ok {
		recusar(w, "Texto longo demais", longo.Limite)
		return
	}
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case errors.Is(err, ErrNaoAssumiu):
		escrever(w, http.StatusConflict, "application/problem+json",
			map[string]any{"status": http.StatusConflict, "title": "Assuma a conversa para responder"})
	case errors.Is(err, contato.ErrBloqueado):
		escrever(w, http.StatusConflict, "application/problem+json",
			map[string]any{"status": http.StatusConflict, "title": "Cliente pediu para não receber mensagens"})
	case errors.Is(err, ErrJanelaFechada):
		escrever(w, http.StatusConflict, "application/problem+json", map[string]any{"status": http.StatusConflict,
			"title": "Janela de 24 h fechada: o cliente precisa escrever, ou use um template"})
	case err != nil:
		falhar(w, r, "enviar", err)
	default:
		m.responderItem(w, r, p.TenantID, item)
	}
}

// responderItem devolve a mensagem como o histórico a mostra, com o nome de quem enviou e a mídia.
func (m *Modulo) responderItem(w http.ResponseWriter, r *http.Request, tenant pgtype.UUID, item Item) {
	nomes, err := m.nomesDe(r.Context(), tenant, item.EnviadaPor)
	if err != nil {
		falhar(w, r, "nome de quem enviou", err)
		return
	}
	midias, err := m.midias.DasMensagens(r.Context(), tenant, []pgtype.UUID{item.ID})
	if err != nil {
		falhar(w, r, "mídia da mensagem", err)
		return
	}
	responder(w, http.StatusCreated, item.paraJSON(nomes, midias))
}
