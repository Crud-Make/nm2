package agente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// VerConsultaAberta devolve a consulta aberta da conversa com os eventos, ou nil quando não há (cenários 8 e 9).
func VerConsultaAberta(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) (*Consulta, error) {
	q := db.New(b)
	c, err := q.VerConsultaAberta(ctx, db.VerConsultaAbertaParams{TenantID: tenant, ConversaID: conv})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ver consulta aberta: %w", err)
	}
	out, err := consultaComEventos(ctx, q, c)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// lerConsulta põe a consulta aberta no turno: libera o veto de promessa e leva o que a equipe pediu.
func (t *Turno) lerConsulta(ctx context.Context, e *execucao) error {
	c, err := VerConsultaAberta(ctx, t.Pool, e.tenant, e.conv)
	if err != nil {
		return err
	}
	e.consulta = c
	return nil
}

// blocoDaConsulta vai no contexto volátil; aguardando o cliente, leva o que a equipe pediu e a ferramenta a chamar.
func blocoDaConsulta(e *execucao) string {
	c := e.consulta
	if c == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n## Consulta à equipe aberta\nId: %s\nTítulo: %s\nO que você perguntou: %s\n", c.ID.String(), c.Titulo, c.Falta)
	if c.Status == ConsultaAguardandoCliente {
		fmt.Fprintf(&b, "A equipe pediu ao cliente: %s\nQuando o cliente responder isso, chame atualizar_consulta com o "+
			"que ele trouxe.\n", pedidoDaEquipe(c.Eventos))
	} else {
		b.WriteString("Esperando a equipe: não prometa prazo; diga ao cliente que vai confirmar e volta com a resposta.\n")
	}
	b.WriteString("Se o cliente resolveu sozinho, chame fechar_consulta.\n")
	return b.String()
}

// pedidoDaEquipe é o texto da última resposta "preciso do cliente".
func pedidoDaEquipe(evs []EventoConsulta) string {
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Tipo == EventoRespondida {
			return evs[i].Texto
		}
	}
	return ""
}

// consultaDe converte as linhas do banco; as falas são o JSON gravado ao abrir.
func consultaDe(c db.Consulta, evs []db.EventoConsulta) (Consulta, error) {
	out := Consulta{
		ID: c.ID, ConversaID: c.ConversaID, Status: c.Status, Tipo: c.Tipo, Origem: c.Origem, Titulo: c.Titulo,
		Situacao: c.Situacao, Falta: c.Falta, Cobrancas: int(c.Cobrancas), AbertaEm: c.AbertaEm.Time,
		FechadaEm: c.FechadaEm.Time, Eventos: make([]EventoConsulta, 0, len(evs)),
	}
	if err := json.Unmarshal(c.Falas, &out.Falas); err != nil {
		return Consulta{}, fmt.Errorf("falas da consulta: %w", err)
	}
	for _, ev := range evs {
		out.Eventos = append(out.Eventos, EventoConsulta{
			Tipo: ev.Tipo, Quem: ev.Quem, Usuario: ev.UsuarioID, Acao: ev.Acao.String, Texto: ev.Texto.String,
			CriadoEm: ev.CriadoEm.Time,
		})
	}
	return out, nil
}

// consultaComEventos lê os eventos da consulta e converte.
func consultaComEventos(ctx context.Context, q *db.Queries, c db.Consulta) (Consulta, error) {
	evs, err := q.ListarEventosDasConsultas(ctx, db.ListarEventosDasConsultasParams{TenantID: c.TenantID, ConsultaIds: []pgtype.UUID{c.ID}})
	if err != nil {
		return Consulta{}, fmt.Errorf("eventos da consulta: %w", err)
	}
	return consultaDe(c, evs)
}
