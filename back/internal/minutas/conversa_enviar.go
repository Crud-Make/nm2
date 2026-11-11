package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const (
	maxTextoMensagem  = 4000
	corpoMaxMensagem  = 16 << 10
	codigoViolaUnico  = "23505"
	indiceRespondendo = "uq_mensagens_conversa_minuta_respondendo"
)

var (
	// ErrConversaCheia é a conversa que chegou a 200 mensagens: vira 422, o advogado gera a minuta.
	ErrConversaCheia = errors.New("minutas: conversa cheia")
	// ErrRespondendo é a mensagem mandada com a resposta anterior ainda sendo escrita: vira 409.
	ErrRespondendo = errors.New("minutas: resposta ainda sendo escrita")
	// ErrMensagemInvalida é o texto vazio ou longo demais, ou a chave faltando: vira 422.
	ErrMensagemInvalida = errors.New("minutas: mensagem inválida")
)

// Mensagem é o que o advogado manda no chat; Chave torna o reenvio idempotente.
type Mensagem struct {
	Texto string
	Chave pgtype.UUID
}

// EnviarMensagem grava a mensagem e a resposta em respondendo e enfileira o job na mesma transação; a mesma chave
// devolve a conversa sem mensagem nova. Em minuta ou análise é o chat do documento (item 22): só pronta, e a conversa
// nasce na primeira mensagem.
func (m *Modulo) EnviarMensagem(ctx context.Context, q Quem, id pgtype.UUID, msg Mensagem) (Conversa, error) {
	n := utf8.RuneCountInString(msg.Texto)
	if strings.TrimSpace(msg.Texto) == "" || n > maxTextoMensagem || !msg.Chave.Valid {
		return Conversa{}, ErrMensagemInvalida
	}
	l, err := m.acharPara(ctx, q, id)
	if err != nil {
		return Conversa{}, err
	}
	if l.Modo != ModoChat {
		if err := m.conferirChatDocumento(ctx, l, msg.Texto); err != nil {
			return Conversa{}, err
		}
	}
	conv, err := db.New(m.pool).CriarConversa(ctx, db.CriarConversaParams{TenantID: q.TenantID, MinutaID: id})
	if err != nil {
		return Conversa{}, fmt.Errorf("abrir conversa: %w", err)
	}
	if err := m.gravarMensagem(ctx, q, l, conv.ID, msg); err != nil {
		return Conversa{}, err
	}
	return m.VerConversa(ctx, q, id)
}

// gravarMensagem confere estado e teto e grava; a repetição da chave não grava nada nem enfileira de novo.
func (m *Modulo) gravarMensagem(ctx context.Context, quem Quem, l db.Minuta, conversaID pgtype.UUID, msg Mensagem) error {
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		_, err := q.InserirMensagemUsuario(ctx, db.InserirMensagemUsuarioParams{
			TenantID: quem.TenantID, ConversaID: conversaID, Texto: msg.Texto, ChaveIdempotencia: msg.Chave, CriadaPor: quem.UsuarioID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("gravar mensagem: %w", err)
		}
		if l.Estado == EstadoDescartada {
			return ErrEstado
		}
		total, err := q.ContarMensagensConversa(ctx, db.ContarMensagensConversaParams{TenantID: quem.TenantID, ConversaID: conversaID})
		if err != nil {
			return fmt.Errorf("contar mensagens: %w", err)
		}
		if total+1 > maxMensagensChat { // a do advogado já entrou; a resposta é a próxima
			return ErrConversaCheia
		}
		return m.pedirResposta(ctx, tx, quem.TenantID, l.ID, conversaID)
	})
}

// abrirConversa é o começo do chat no pedido: a conversa, a instrução como primeira mensagem e a resposta.
func (m *Modulo) abrirConversa(ctx context.Context, tx pgx.Tx, p Pedido, minutaID pgtype.UUID) error {
	q := db.New(tx)
	c, err := q.CriarConversa(ctx, db.CriarConversaParams{TenantID: p.TenantID, MinutaID: minutaID})
	if err != nil {
		return fmt.Errorf("criar conversa: %w", err)
	}
	if _, err := q.InserirMensagemUsuario(ctx, db.InserirMensagemUsuarioParams{
		TenantID: p.TenantID, ConversaID: c.ID, Texto: p.Instrucao, ChaveIdempotencia: p.Chave, CriadaPor: p.CriadaPor,
	}); err != nil {
		return fmt.Errorf("gravar primeira mensagem: %w", err)
	}
	return m.pedirResposta(ctx, tx, p.TenantID, minutaID, c.ID)
}

// pedirResposta grava a resposta em respondendo e enfileira o job; o índice único dá a corrida de duas ao mesmo tempo.
func (m *Modulo) pedirResposta(ctx context.Context, tx pgx.Tx, tenant, minutaID, conversaID pgtype.UUID) error {
	r, err := db.New(tx).InserirResposta(ctx, db.InserirRespostaParams{TenantID: tenant, ConversaID: conversaID})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == codigoViolaUnico && pgErr.ConstraintName == indiceRespondendo {
		return ErrRespondendo
	}
	if err != nil {
		return fmt.Errorf("gravar resposta: %w", err)
	}
	args := ResponderArgs{TenantID: tenant.String(), MinutaID: minutaID.String(), MensagemID: r.ID.String()}
	if _, err := m.fila.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("agendar resposta: %w", err)
	}
	slog.InfoContext(ctx, "minuta.chat_mensagem", "tenant_id", tenant.String(), "minuta_id", minutaID.String(), "mensagem_id", r.ID.String())
	return nil
}

type corpoMensagem struct {
	Texto             string `json:"texto"`
	ChaveIdempotencia string `json:"chaveIdempotencia"`
}

func (m *Modulo) enviarMensagemHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c corpoMensagem
	if !lerJSON(w, r, &c) {
		return
	}
	msg := Mensagem{Texto: c.Texto}
	if msg.Chave.Scan(c.ChaveIdempotencia) != nil {
		sessao.Problema(w, http.StatusBadRequest, "chave invalida")
		return
	}
	conv, err := m.EnviarMensagem(r.Context(), quemDe(r), id, msg)
	switch {
	case errors.Is(err, ErrMensagemInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "texto vazio ou longo demais")
	case errors.Is(err, ErrPedidoGrande):
		sessao.Problema(w, http.StatusUnprocessableEntity, "documento e mensagem passam de 50 mil caracteres")
	case errors.Is(err, ErrConversaCheia):
		sessao.Problema(w, http.StatusUnprocessableEntity, "conversa cheia, gere a minuta")
	case err != nil:
		responderErro(w, r, "enviar mensagem", err)
	default:
		responder(w, http.StatusAccepted, conv)
	}
}
