package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// maxTexto é o teto do texto fora da conversa do agente (item 11); nela vale maxTextoAgente (CHECK da 0201).
const maxTexto = 4000

// NovaMensagem é o texto já conferido; IDCliente é o UUID da tela que torna o envio repetível.
type NovaMensagem struct {
	Texto                  string
	RespostaAID, IDCliente pgtype.UUID
	// PastaClienteID é a pasta da controladoria aberta na tela (spec 077 4b); o agente a usa como cliente padrão.
	PastaClienteID pgtype.UUID
}

// Enviar grava o texto com as menções conferidas, sobe a conversa, marca lida para quem envia e avisa no SSE.
// Quem é marcado (menos o autor) vê a mensagem em Marcações para você (MinhasMencoes, spec 074, cenário 10).
// Na conversa do tipo agente publica a pergunta ao agente na mesma transação (spec 057).
// Repetir o mesmo idCliente devolve a mensagem já gravada, sem aviso nem evento novo; criada diz se nasceu agora.
func Enviar(ctx context.Context, b Transacional, nomes Nomes, quem sessao.Identidade, conversa pgtype.UUID, n NovaMensagem) (Mensagem, bool, error) {
	pr, err := paraGravar(ctx, b, nomes, quem, conversa, n, "texto")
	if err != nil {
		return Mensagem{}, false, err
	}
	var gravada db.GravarMensagemRow
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if gravada, err = gravar(ctx, db.New(tx), pr.p); err != nil || !gravada.Criada {
			return err
		}
		if !pr.agente {
			return nil
		}
		return perguntarAoAgente(ctx, tx, quem, conversa, gravada.ID, entradaTexto, n.PastaClienteID)
	})
	if err != nil {
		return Mensagem{}, false, err
	}
	lida, err := lerEnviada(ctx, b, quem, conversa, gravada, pr.autor, "texto")
	return lida, gravada.Criada, err
}

// Entrada da pergunta ao agente, para a medição (spec 063).
const (
	entradaTexto = "texto"
	entradaVoz   = "voz"
)

// perguntarAoAgente publica só os ids e a entrada; o orquestrador lê o texto pelo Historico.
func perguntarAoAgente(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, conversa, mensagem pgtype.UUID, entrada string, pasta pgtype.UUID) error {
	dados := eventos.Dados{"conversaId": conversa.String(), "mensagemId": mensagem.String(), "usuarioId": quem.UsuarioID.String(), "entrada": entrada}
	if pasta.Valid {
		dados["clienteId"] = pasta.String()
	}
	err := eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoPerguntaAoAgente, Chave: mensagem.String(), Dados: dados})
	return embrulhar("publicar pergunta ao agente", err)
}

// preparo é a linha a gravar, o nome de quem envia e se a conversa é a do agente.
type preparo struct {
	p      db.GravarMensagemParams
	autor  string
	nomes  map[pgtype.UUID]string
	agente bool
	pasta  pgtype.UUID
}

// paraGravar confere a participação e monta a linha com as menções conferidas contra quem está na conversa.
// Na conversa do agente só entra texto sem menção (spec 057) ou áudio gravado (spec 063).
func paraGravar(ctx context.Context, b Banco, nomes Nomes, quem sessao.Identidade, conversa pgtype.UUID, n NovaMensagem, tipo string) (preparo, error) {
	if err := conferirParticipacao(ctx, b, quem.TenantID, conversa, quem.UsuarioID); err != nil {
		return preparo{}, err
	}
	tipoConversa, err := tipoDe(ctx, b, quem.TenantID, conversa)
	if err != nil {
		return preparo{}, err
	}
	agente := tipoConversa == tipoAgente
	ids, err := db.New(b).ParticipantesDaConversa(ctx, db.ParticipantesDaConversaParams{TenantID: quem.TenantID, ConversaID: conversa})
	if err != nil {
		return preparo{}, fmt.Errorf("participantes da conversa: %w", err)
	}
	participantes, err := nomes(ctx, quem.TenantID, ids)
	if err != nil {
		return preparo{}, fmt.Errorf("nomes dos participantes: %w", err)
	}
	p := db.GravarMensagemParams{TenantID: quem.TenantID, ConversaID: conversa, AutorID: quem.UsuarioID, Texto: n.Texto, Tipo: tipo,
		RespostaAID: n.RespostaAID, Mencionados: mencionados(n.Texto, participantes), IDCliente: n.IDCliente}
	if !agente && utf8.RuneCountInString(n.Texto) > maxTexto {
		return preparo{}, &ErrRegra{"Mensagem vai até 4000 caracteres"}
	}
	if agente && len(p.Mencionados) > 0 {
		return preparo{}, &ErrRegra{"A conversa com o agente não tem menções"}
	}
	return preparo{p: p, autor: participantes[quem.UsuarioID], nomes: participantes, agente: agente, pasta: n.PastaClienteID}, nil
}

// lerEnviada confere que o idCliente é desta conversa, mede a nova e lê a mensagem como a tela recebe.
func lerEnviada(ctx context.Context, b Banco, quem sessao.Identidade, conversa pgtype.UUID, g db.GravarMensagemRow, autor, tipo string) (Mensagem, error) {
	if g.ConversaID != conversa {
		return Mensagem{}, &ErrRegra{"idCliente já usado em outra conversa"}
	}
	if g.Criada {
		medirMensagemEnviada(ctx, b, quem.TenantID, conversa, tipo)
	}
	l, err := db.New(b).VerMensagem(ctx, db.VerMensagemParams{TenantID: quem.TenantID, ID: g.ID})
	if err != nil {
		return Mensagem{}, fmt.Errorf("ler mensagem enviada: %w", err)
	}
	return mensagemDe(conversa, db.ListarMensagensRow(l), autor), nil
}

// gravar insere e, só na mensagem nova, sobe a conversa, marca lida e avisa, tudo na mesma transação (decisão 001).
func gravar(ctx context.Context, q *db.Queries, p db.GravarMensagemParams) (db.GravarMensagemRow, error) {
	g, err := q.GravarMensagem(ctx, p)
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" && p.RespostaAID.Valid {
		return g, &ErrRegra{"Mensagem respondida não encontrada nesta conversa"}
	}
	if err != nil || !g.Criada {
		return g, embrulhar("gravar mensagem", err)
	}
	if err := q.TocarConversa(ctx, db.TocarConversaParams{TenantID: p.TenantID, ConversaID: p.ConversaID}); err != nil {
		return g, embrulhar("subir conversa", err)
	}
	if err := q.MarcarLida(ctx, db.MarcarLidaParams{TenantID: p.TenantID, ConversaID: p.ConversaID, UsuarioID: p.AutorID}); err != nil {
		return g, embrulhar("marcar lida ao enviar", err)
	}
	return g, embrulhar("avisar mensagem", q.Avisar(ctx, db.AvisarParams{TenantID: p.TenantID, ConversaID: p.ConversaID, Tipo: avisoMensagem}))
}

func embrulhar(onde string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", onde, err)
}

type corpoMensagem struct {
	Texto        string  `json:"texto"`
	RespostaAID  *string `json:"respostaAId"`
	IDCliente    string  `json:"idCliente"`
	PastaCliente *string `json:"pastaClienteId"`
}

// nova devolve a mensagem conferida ou o status e o título do erro (400 formato, 422 regra).
func (c corpoMensagem) nova() (NovaMensagem, int, string) {
	n := NovaMensagem{Texto: c.Texto}
	if n.IDCliente.Scan(c.IDCliente) != nil || !uuidOpcional(c.RespostaAID, &n.RespostaAID) || !uuidOpcional(c.PastaCliente, &n.PastaClienteID) {
		return n, http.StatusBadRequest, "Dados do chat inválidos"
	}
	if strings.TrimSpace(c.Texto) == "" {
		return n, http.StatusUnprocessableEntity, "Escreva a mensagem"
	}
	if utf8.RuneCountInString(c.Texto) > maxTextoAgente || temNUL(c.Texto) { // 4000 fora da conversa do agente: paraGravar
		return n, http.StatusUnprocessableEntity, "Mensagem vai até 100000 caracteres"
	}
	return n, 0, ""
}

func enviarHTTP(b Transacional, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoMensagem
		if !lerCorpo(w, r, &c) {
			return
		}
		n, st, titulo := c.nova()
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		m, criada, err := Enviar(r.Context(), b, nomes, quem, id, n)
		if err != nil {
			falhar(w, r, "enviar mensagem", err)
			return
		}
		status := http.StatusOK
		if criada {
			status = http.StatusCreated
		}
		responder(w, status, m)
	}
}
