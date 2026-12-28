package conversa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
)

// AvisoMensagemEnviada é o evento do envio aceito pela Meta (x-agente de enviarTexto e enviarMidia).
const AvisoMensagemEnviada = "mensagem.enviada.v1"

// ErrJanelaFechada vira 409: passou 24 h da última mensagem do cliente (spec 005, cenário 15).
var ErrJanelaFechada = errors.New("janela de 24 h fechada")

// Pedido é um envio de quem assumiu a conversa: texto ou um arquivo já preparado.
type Pedido struct {
	TenantID   pgtype.UUID
	ConversaID pgtype.UUID
	UsuarioID  pgtype.UUID
	Chave      pgtype.UUID // chaveIdempotencia da tela
	Texto      string
	Midia      *midia.Pronta // nil = texto
	Legenda    string
	Voz        bool
	Template   *PedidoTemplate // não nil: envia o template aprovado; o Texto já vem preenchido para o histórico
	// ConfirmarBloqueado: a pessoa confirmou o envio a quem pediu para parar (spec 008).
	ConfirmarBloqueado bool
	// DoSistema: primeira mensagem de um lead, sem atendente; só vale com Template (ver EnviarTemplateDoSistema).
	DoSistema bool
	// DaAutomacao marca a mensagem de regra de automação (spec 018): não vira âncora do "sem resposta".
	DaAutomacao bool
	// DaIA: resposta do agente de atendimento, sem usuário; só sai com a conversa na IA (ver EnviarDoAgente).
	DaIA bool
}

// Enviar grava "enviando", chama a Meta fora da transação e grava o resultado; a mesma chave não envia duas vezes.
func (m *Modulo) Enviar(ctx context.Context, p Pedido) (Item, error) {
	c, err := VerConversa(ctx, m.pool, p.TenantID, p.ConversaID)
	if err != nil {
		return Item{}, err
	}
	if err := validarTexto(c.Canal, p.Texto); err != nil {
		return Item{}, err
	}
	if err := contato.ConferirBloqueio(ctx, m.pool, p.TenantID, c.ContatoID, p.UsuarioID, p.ConfirmarBloqueado); err != nil {
		return Item{}, fmt.Errorf("conferir bloqueio: %w", err)
	}
	id, enviar, err := m.gravarEnviando(ctx, c, p)
	if err != nil || !enviar {
		return m.porChave(ctx, p, err)
	}
	// Depois de gravar "enviando", o pedido vai até o fim mesmo se a tela desistir: senão o status mente.
	ctx = context.WithoutCancel(ctx)
	idExterno, errMeta := m.chamarMeta(ctx, c, p, id)
	if err := m.concluir(ctx, c, p, id, idExterno, errMeta); err != nil {
		return Item{}, err
	}
	return m.porChave(ctx, p, nil)
}

// gravarEnviando devolve o id da mensagem e enviar=false quando a chave já existia e não está em "falhou".
func (m *Modulo) gravarEnviando(ctx context.Context, c Resumo, p Pedido) (id pgtype.UUID, enviar bool, err error) {
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		existente, err := q.MensagemPorChave(ctx, db.MensagemPorChaveParams{TenantID: p.TenantID, ChaveIdempotencia: p.Chave})
		if err == nil {
			id = existente.ID
			enviar, err = retomar(ctx, q, c.Canal, p, existente)
			return err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("mensagem por chave: %w", err)
		}
		enviar = true
		id, err = m.inserirEnviando(ctx, tx, c, p)
		return err
	})
	if err != nil && p.Midia != nil {
		p.Midia.Arquivo.Desfazer()
	}
	return id, enviar, err
}

// retomar: a mesma chave em "falhou" tenta de novo; o update condicional faz dois cliques enviarem uma vez só.
func retomar(ctx context.Context, q *db.Queries, canal string, p Pedido, e db.MensagemPorChaveRow) (bool, error) {
	if e.Status != string(Falhou) {
		return false, nil
	}
	n, err := q.RetomarFalhou(ctx, db.RetomarFalhouParams{Conteudo: conteudoDe(canal, p), TenantID: p.TenantID, ID: e.ID})
	if err != nil {
		return false, fmt.Errorf("retomar falhou: %w", err)
	}
	return n > 0, nil
}

func (m *Modulo) inserirEnviando(ctx context.Context, tx pgx.Tx, c Resumo, p Pedido) (pgtype.UUID, error) {
	q := db.New(tx)
	tipo := tipoGravado(p)
	nova, err := m.inserirLinha(ctx, q, c, p, tipo)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, motivoDaRecusa(c, p)
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("inserir enviando: %w", err)
	}
	err = q.AtualizarPorEnviada(ctx, db.AtualizarPorEnviadaParams{
		EnviadaEm: nova.EnviadaEm, Previa: Previa(tipo, p.Texto), TenantID: p.TenantID, ID: c.ID,
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("atualizar conversa: %w", err)
	}
	if p.Midia != nil {
		if _, err := m.midias.Guardar(ctx, tx, p.TenantID, nova.ID, *p.Midia, p.Legenda, p.Voz); err != nil {
			return pgtype.UUID{}, fmt.Errorf("guardar mídia: %w", err)
		}
	}
	return nova.ID, avisarConversa(ctx, q, p.TenantID, c.ID, AvisoMensagemNova)
}

// motivoDaRecusa explica o insert que não passou: ou a conversa não é de quem envia, ou a janela fechou, ou, no QR code,
// que não tem janela, a equipe está no celular (a query confere os três).
func motivoDaRecusa(c Resumo, p Pedido) error {
	switch {
	case p.DaIA && c.Atendimento != "ia":
		return ErrNaoEstaComIA
	case p.DaIA && c.Canal == "evolution":
		return ErrEquipeNoCelular
	case p.DaIA:
		return ErrJanelaFechada
	case c.Atendimento != "humano" || c.AssumidaPor != p.UsuarioID || p.Template != nil:
		return ErrNaoAssumiu
	}
	return ErrJanelaFechada
}

// porChave relê a mensagem para a resposta; err de antes passa adiante sem consulta.
func (m *Modulo) porChave(ctx context.Context, p Pedido, err error) (Item, error) {
	if err != nil {
		return Item{}, err
	}
	l, err := db.New(m.pool).MensagemPorChave(ctx, db.MensagemPorChaveParams{TenantID: p.TenantID, ChaveIdempotencia: p.Chave})
	if err != nil {
		return Item{}, fmt.Errorf("reler mensagem enviada: %w", err)
	}
	return itemDe(db.ListarMensagensRow{
		ID: l.ID, IDExterno: l.IDExterno, Direcao: l.Direcao, Tipo: l.Tipo, Conteudo: l.Conteudo, Status: l.Status,
		Reacao: l.Reacao, EnviadaEm: l.EnviadaEm, Autor: l.Autor, EnviadaPor: l.EnviadaPor,
		ErroCodigo: l.ErroCodigo, ErroMotivo: l.ErroMotivo,
	}), nil
}

func avisarConversa(ctx context.Context, q *db.Queries, tenantID, conversaID pgtype.UUID, tipo string) error {
	if err := q.AvisarConversa(ctx, db.AvisarConversaParams{TenantID: tenantID, ConversaID: conversaID, Tipo: tipo}); err != nil {
		return fmt.Errorf("avisar %s: %w", tipo, err)
	}
	return nil
}

// logEnvio registra o resultado sem dado pessoal: nem texto, nem número, nem token.
func logEnvio(ctx context.Context, c Resumo, p Pedido, inicio time.Time, codigo int32, err error) {
	attrs := []any{"tenant_id", p.TenantID.String(), "canal", c.Canal, "tipo", tipoGravado(p), "ms", time.Since(inicio).Milliseconds()}
	if err == nil {
		slog.InfoContext(ctx, "envio: aceito pela meta", attrs...)
		return
	}
	slog.WarnContext(ctx, "envio: falhou", append(attrs, "codigo", codigo, "erro", err)...)
}

type linhaEnviando struct {
	ID        pgtype.UUID
	EnviadaEm pgtype.Timestamptz
}

// inserirLinha grava a linha "enviando": a do agente, a do sistema (primeira mensagem do lead) ou a de quem assumiu.
func (m *Modulo) inserirLinha(ctx context.Context, q *db.Queries, c Resumo, p Pedido, tipo string) (linhaEnviando, error) {
	if p.DaIA {
		n, err := q.InserirEnviandoDaIA(ctx, db.InserirEnviandoDaIAParams{
			Tipo: tipo, Conteudo: conteudoDe(c.Canal, p), ChaveIdempotencia: p.Chave, TenantID: p.TenantID, ConversaID: c.ID,
		})
		return linhaEnviando{n.ID, n.EnviadaEm}, err
	}
	if p.DoSistema {
		n, err := q.InserirEnviandoDoSistema(ctx, db.InserirEnviandoDoSistemaParams{
			Tipo: tipo, Conteudo: conteudoDe(c.Canal, p), ChaveIdempotencia: p.Chave, TenantID: p.TenantID, ConversaID: c.ID, DaAutomacao: p.DaAutomacao,
		})
		return linhaEnviando{n.ID, n.EnviadaEm}, err
	}
	n, err := q.InserirEnviando(ctx, db.InserirEnviandoParams{
		Tipo: tipo, Conteudo: conteudoDe(c.Canal, p), EnviadaPor: p.UsuarioID,
		ChaveIdempotencia: p.Chave, TenantID: p.TenantID, ConversaID: c.ID, IgnoraJanela: p.Template != nil || c.Canal == "evolution", // Evolution não tem janela de 24 h (decisão 031)
	})
	return linhaEnviando{n.ID, n.EnviadaEm}, err
}
