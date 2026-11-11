package conversa

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const corpoMaxTemplate = 8192

var marcador = regexp.MustCompile(`\{\{(\w+)\}\}`)

func trim(s string) string { return strings.TrimSpace(s) }

// RotasEnvioTemplate devolve a rota de enviar template (spec 009); depois de RotasEnvio, que traz os enviadores.
func (m *Modulo) RotasEnvioTemplate(v sessao.Validador, modelos Modelos) []rota.Rota {
	m.modelos = modelos
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), m.enviarTemplate)
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/conversas/{id}/mensagens/template", Handler: limitarCorpo(corpoMaxTemplate, h)}}
}

type corpoTemplate struct {
	TemplateID         pgtype.UUID       `json:"templateId"`
	Variaveis          map[string]string `json:"variaveis"`
	ChaveIdempotencia  pgtype.UUID       `json:"chaveIdempotencia"`
	ConfirmarBloqueado bool              `json:"confirmarBloqueado"`
}

// enviarTemplate é o POST /v1/conversas/{id}/mensagens/template. A ordem é a da spec 009, item 8:
// assumiu, bloqueio, template aprovado, variáveis completas; só então chama a Meta.
func (m *Modulo) enviarTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	var corpo corpoTemplate
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxTemplate)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || !corpo.TemplateID.Valid || !corpo.ChaveIdempotencia.Valid {
		sessao.Problema(w, http.StatusBadRequest, "templateId e chaveIdempotencia obrigatorios")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	p := Pedido{TenantID: quem.TenantID, ConversaID: id, UsuarioID: quem.UsuarioID, Chave: corpo.ChaveIdempotencia}
	if m.repeticao(r, p) { // a mesma chave já foi gravada: devolve a mesma mensagem sem conferir de novo
		m.responderEnvio(w, r, p)
		return
	}
	modelo, ok := m.conferirTemplate(w, r, p, corpo)
	if !ok {
		return
	}
	p.ConfirmarBloqueado = corpo.ConfirmarBloqueado
	p.Template = &PedidoTemplate{Modelo: modelo, Valores: corpo.Variaveis}
	p.Texto = preencher(modelo.Texto, corpo.Variaveis)
	m.responderEnvio(w, r, p)
}

// repeticao: a chave já existe e não está em "falhou" (falhou tenta de novo, com tudo conferido outra vez).
func (m *Modulo) repeticao(r *http.Request, p Pedido) bool {
	l, err := db.New(m.pool).MensagemPorChave(r.Context(), db.MensagemPorChaveParams{TenantID: p.TenantID, ChaveIdempotencia: p.Chave})
	return err == nil && l.Status != string(Falhou)
}

// conferirTemplate faz as conferências em ordem e responde o erro de quem falhou primeiro.
func (m *Modulo) conferirTemplate(w http.ResponseWriter, r *http.Request, p Pedido, corpo corpoTemplate) (Modelo, bool) {
	c, err := VerConversa(r.Context(), m.pool, p.TenantID, p.ConversaID)
	if err != nil {
		m.responderConversa(w, r, c, err)
		return Modelo{}, false
	}
	switch {
	case c.Canal != "whatsapp":
		sessao.Problema(w, http.StatusBadRequest, "template so existe no WhatsApp")
		return Modelo{}, false
	case c.Atendimento != "humano" || c.AssumidaPor != p.UsuarioID:
		conflito(w, "Assuma a conversa para responder")
		return Modelo{}, false
	}
	// Confirmado, quem registra o envio a quem pediu para parar é o Enviar, uma vez só.
	if !corpo.ConfirmarBloqueado && !m.clienteLivre(w, r, p, c) {
		return Modelo{}, false
	}
	return m.conferirModelo(w, r, p, corpo)
}

func (m *Modulo) conferirModelo(w http.ResponseWriter, r *http.Request, p Pedido, corpo corpoTemplate) (Modelo, bool) {
	modelo, err := m.modelos.Modelo(r.Context(), p.TenantID, corpo.TemplateID)
	switch {
	case errors.Is(err, ErrModeloNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, "template nao encontrado")
		return Modelo{}, false
	case err != nil:
		falhar(w, r, "template", err)
		return Modelo{}, false
	case modelo.Situacao != "aprovado":
		conflito(w, "O template não está aprovado na Meta")
		return Modelo{}, false
	case !modelo.Suportado:
		recusar(w, "Template ainda não suportado", "cabeçalho, botão com variável e carrossel ainda não são enviados por aqui")
		return Modelo{}, false
	}
	if falta := faltando(modelo, corpo.Variaveis); len(falta) > 0 {
		recusar(w, "Variáveis incompletas", "preencha: "+strings.Join(falta, ", "))
		return Modelo{}, false
	}
	return modelo, true
}

func conflito(w http.ResponseWriter, titulo string) {
	escrever(w, http.StatusConflict, "application/problem+json", map[string]any{"status": http.StatusConflict, "title": titulo})
}

// preencher troca cada {{x}} pelo valor: o texto que o histórico e a prévia da conversa mostram.
func preencher(texto string, valores map[string]string) string {
	return marcador.ReplaceAllStringFunc(texto, func(mc string) string { return valores[mc[2:len(mc)-2]] })
}

// clienteLivre responde 409 quando o cliente pediu para não receber mensagens (spec 008).
func (m *Modulo) clienteLivre(w http.ResponseWriter, r *http.Request, p Pedido, c Resumo) bool {
	err := contato.ConferirBloqueio(r.Context(), m.pool, p.TenantID, c.ContatoID, p.UsuarioID, false)
	if errors.Is(err, contato.ErrBloqueado) {
		conflito(w, "Cliente pediu para não receber mensagens")
		return false
	}
	if err != nil {
		falhar(w, r, "conferir bloqueio", err)
		return false
	}
	return true
}
