package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/conversa"
)

// Tamanhos do schema ConsultaNova e quantas falas ficam congeladas na consulta (cenário 1).
const (
	tituloMaximo    = 200
	situacaoMaxima  = 4000
	faltaMaxima     = 1000
	falasCongeladas = 10
)

// Aviso na Central quando a consulta passa a esperar a equipe; sem dado do cliente (cenário 12, telas.md).
const (
	tituloAvisoConsulta = "O atendimento automático pediu ajuda"
	corpoAvisoConsulta  = "Há uma consulta à equipe esperando resposta na conversa."
)

// NovaConsulta é o schema ConsultaNova: o que o agente pergunta à equipe.
type NovaConsulta struct {
	Titulo   string `json:"titulo"`
	Situacao string `json:"situacao"`
	Falta    string `json:"falta"`
	Tipo     string `json:"tipo"`
}

func (n NovaConsulta) validar() error {
	switch {
	case n.Titulo == "" || utf8.RuneCountInString(n.Titulo) > tituloMaximo:
		return &ErroCampo{"titulo", "informe o título, até 200 caracteres"}
	case n.Situacao == "" || utf8.RuneCountInString(n.Situacao) > situacaoMaxima:
		return &ErroCampo{"situacao", "informe o que está acontecendo, até 4000 caracteres"}
	case n.Falta == "" || utf8.RuneCountInString(n.Falta) > faltaMaxima:
		return &ErroCampo{"falta", "informe o que falta, até 1000 caracteres"}
	case !slices.Contains(TiposDeConsulta, n.Tipo):
		return &ErroCampo{"tipo", "tipo: agendamento, duvida, documento, financeiro ou outro"}
	}
	return nil
}

// PedidoConsulta é quem abre, em qual conversa: usuário inválido é o agente (rota e ferramenta são o mesmo caso de uso).
type PedidoConsulta struct {
	Tenant, Conversa, Usuario pgtype.UUID
	Origem                    string // agente ou veto
	Nova                      NovaConsulta
}

// AbrirConsulta grava a consulta com as últimas falas, o evento e o aviso na mesma transação (cenários 1 e 3).
func AbrirConsulta(ctx context.Context, pool *pgxpool.Pool, p PedidoConsulta) (Consulta, error) {
	var out Consulta
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		falas, err := falasDaConversa(ctx, tx, p.Tenant, p.Conversa)
		if err != nil {
			return err
		}
		if err := p.Nova.validar(); err != nil {
			return err
		}
		q := db.New(tx)
		c, err := q.AbrirConsulta(ctx, db.AbrirConsultaParams{
			TenantID: p.Tenant, ConversaID: p.Conversa, Tipo: p.Nova.Tipo, Titulo: p.Nova.Titulo,
			Situacao: p.Nova.Situacao, Falta: p.Nova.Falta, Origem: p.Origem, Falas: falas,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrJaTemConsulta
		}
		if err != nil {
			return fmt.Errorf("abrir consulta: %w", err)
		}
		if err := registrar(ctx, q, c, EventoAberta, quemAbriu(p), p.Usuario, ""); err != nil {
			return err
		}
		if err := avisarEquipe(ctx, tx, c); err != nil {
			return err
		}
		out, err = consultaComEventos(ctx, q, c)
		return err
	})
	if err != nil {
		return Consulta{}, err
	}
	slog.InfoContext(ctx, EventoConsultaAberta, "tenant_id", p.Tenant.String(), "conversa_id", p.Conversa.String(),
		"consulta_id", out.ID.String(), "origem", out.Origem, "tipo", out.Tipo)
	return out, nil
}

// falasDaConversa congela as últimas falas; a conversa de outro escritório dá 404 antes de olhar o corpo.
func falasDaConversa(ctx context.Context, tx pgx.Tx, tenant, conv pgtype.UUID) ([]byte, error) {
	ctxConv, err := conversa.ContextoDoAgente(ctx, tx, tenant, conv)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return nil, ErrConversaNaoEncontrada
	}
	if err != nil {
		return nil, fmt.Errorf("falas da consulta: %w", err)
	}
	ms := ctxConv.Mensagens[max(0, len(ctxConv.Mensagens)-falasCongeladas):]
	falas := make([]Fala, 0, len(ms))
	for _, m := range ms {
		falas = append(falas, Fala{Autor: autorDaFala(m), Texto: m.Texto, EnviadaEm: m.EnviadaEm})
	}
	b, err := json.Marshal(falas)
	if err != nil {
		return nil, fmt.Errorf("falas da consulta: %w", err)
	}
	return b, nil
}

func autorDaFala(m conversa.MensagemDoContexto) string {
	switch {
	case m.Direcao == "entrada":
		return QuemCliente
	case m.Autor == "ia":
		return QuemAgente
	}
	return QuemEquipe
}

// quemAbriu: a equipe pela rota, o sistema no 2º veto de promessa, senão o agente.
func quemAbriu(p PedidoConsulta) string {
	switch {
	case p.Usuario.Valid:
		return QuemEquipe
	case p.Origem == OrigemVeto:
		return QuemSistema
	}
	return QuemAgente
}

// registrar grava o evento da transição na mesma transação; usuário só quando foi alguém da equipe.
func registrar(ctx context.Context, q *db.Queries, c db.Consulta, tipo, quem string, usuario pgtype.UUID, texto string) error {
	_, err := q.InserirEventoConsulta(ctx, db.InserirEventoConsultaParams{
		TenantID: c.TenantID, ConsultaID: c.ID, Tipo: tipo, Quem: quem, UsuarioID: usuario,
		Texto: pgtype.Text{String: texto, Valid: texto != ""},
	})
	if err != nil {
		return fmt.Errorf("evento da consulta: %w", err)
	}
	return nil
}

// avisarEquipe abre o aviso consulta_equipe da conversa; o índice único descarta o repetido.
func avisarEquipe(ctx context.Context, tx pgx.Tx, c db.Consulta) error {
	err := aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: c.TenantID, Tipo: aviso.ConsultaEquipe, Gravidade: aviso.Atencao, RefTipo: "conversa", RefID: c.ConversaID,
		Titulo: tituloAvisoConsulta, Corpo: corpoAvisoConsulta,
	})
	if err != nil {
		return fmt.Errorf("aviso da consulta: %w", err)
	}
	return nil
}
