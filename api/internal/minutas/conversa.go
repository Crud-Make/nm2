package minutas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Papéis e estados das mensagens do chat (spec 056, item 6), como no contrato.
const (
	PapelUsuario        = "usuario"
	MensagemEnviada     = "enviada"
	MensagemRespondendo = "respondendo"
	MensagemRespondida  = "respondida"
	MensagemFalhou      = "falhou"
	maxMensagensChat    = 200
)

// MensagemConversa é uma mensagem do chat como sai na API.
type MensagemConversa struct {
	ID          string    `json:"id"`
	Papel       string    `json:"papel"`
	Texto       string    `json:"texto"`
	Estado      string    `json:"estado"`
	MotivoFalha string    `json:"motivoFalha,omitempty"`
	// Alteracoes são as mudanças que a resposta do chat do documento propôs (item 22).
	Alteracoes []AlteracaoMinuta `json:"alteracoes,omitempty"`
	CriadaEm   time.Time         `json:"criadaEm"`
}

// Conversa é o chat da minuta, da mensagem mais antiga para a mais nova.
type Conversa struct {
	MinutaID    string             `json:"minutaId"`
	Mensagens   []MensagemConversa `json:"mensagens"`
	Respondendo bool               `json:"respondendo"`
}

// VerConversa devolve o chat, ou o chat do documento com as alterações de cada resposta; sem conversa, vazia; de outro
// tenant ou sigilosa alheia dá ErrNaoEncontrada.
func (m *Modulo) VerConversa(ctx context.Context, q Quem, id pgtype.UUID) (Conversa, error) {
	l, err := m.acharPara(ctx, q, id)
	if err != nil {
		return Conversa{}, err
	}
	msgs, err := m.mensagensDa(ctx, l)
	if err != nil {
		return Conversa{}, err
	}
	alteracoes, err := m.alteracoesPorMensagem(ctx, l)
	if err != nil {
		return Conversa{}, err
	}
	return conversaDe(id, msgs, alteracoes), nil
}

// mensagensDa lista as mensagens da conversa da minuta; sem conversa, nenhuma.
func (m *Modulo) mensagensDa(ctx context.Context, mi db.Minuta) ([]db.MensagensConversaMinutum, error) {
	q := db.New(m.pool)
	c, err := q.AcharConversaDaMinuta(ctx, db.AcharConversaDaMinutaParams{TenantID: mi.TenantID, MinutaID: mi.ID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("achar conversa: %w", err)
	}
	msgs, err := q.ListarMensagensConversa(ctx, db.ListarMensagensConversaParams{TenantID: mi.TenantID, ConversaID: c.ID})
	if err != nil {
		return nil, fmt.Errorf("listar mensagens: %w", err)
	}
	return msgs, nil
}

func conversaDe(id pgtype.UUID, msgs []db.MensagensConversaMinutum, alteracoes map[pgtype.UUID][]AlteracaoMinuta) Conversa {
	c := Conversa{MinutaID: id.String(), Mensagens: make([]MensagemConversa, 0, len(msgs))}
	for _, x := range msgs {
		c.Mensagens = append(c.Mensagens, MensagemConversa{
			ID: x.ID.String(), Papel: x.Papel, Texto: x.Texto, Estado: x.Estado, MotivoFalha: x.MotivoFalha,
			Alteracoes: alteracoes[x.ID], CriadaEm: x.CriadaEm.Time,
		})
		c.Respondendo = c.Respondendo || x.Estado == MensagemRespondendo
	}
	return c
}

// par é uma pergunta do advogado com a resposta que a IA terminou.
type par struct{ pergunta, resposta string }

// paresRespondidos tira da conversa só as perguntas com resposta respondida: a que falhou ou ainda responde não entra.
func paresRespondidos(msgs []db.MensagensConversaMinutum) []par {
	var pares []par
	var pergunta string
	aberta := false
	for _, x := range msgs {
		switch {
		case x.Papel == PapelUsuario:
			pergunta, aberta = x.Texto, true
		case aberta && x.Estado == MensagemRespondida:
			pares = append(pares, par{pergunta: pergunta, resposta: x.Texto})
			aberta = false
		default:
			aberta = false
		}
	}
	return pares
}

func (m *Modulo) verConversaHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	c, err := m.VerConversa(r.Context(), quemDe(r), id)
	if err != nil {
		responderErro(w, r, "ver conversa", err)
		return
	}
	responder(w, http.StatusOK, c)
}
