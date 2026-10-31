package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// NomeAssinante é a chave de idempotência da entrega do barramento.
const NomeAssinante = "orquestrador.propor"

// Propor é o assinante em job de mensagem.recebida.v1: lê só, e propõe numa transação; erro de banco volta ao River.
func (m *Modulo) Propor(ctx context.Context, r eventos.Recebido) error {
	conversaID := r.Dados.ID("conversaId")
	pasta, ok, err := controladoria.ClienteDaConversa(ctx, m.pool, r.TenantID, conversaID)
	if err != nil {
		return err
	}
	var candidatos []candidato
	if ok {
		if candidatos, err = m.candidatos(ctx, r.TenantID, pasta.ClienteID, time.Now()); err != nil {
			return err
		}
	}
	return pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		propostas := 0
		for _, c := range candidatos {
			criou, err := criar(ctx, tx, r, pasta.ClienteID, conversaID, c)
			if err != nil {
				return err
			}
			if criou {
				propostas++
			}
		}
		slog.InfoContext(ctx, "orquestrador.decidiu", "tenant_id", r.TenantID.String(), "evento_id", r.ID.String(),
			"com_pasta", ok, "candidatos", len(candidatos), "propostas", propostas)
		return nadaAFazer(ctx, tx, r, candidatos)
	})
}

func (m *Modulo) candidatos(ctx context.Context, tenant, cliente pgtype.UUID, agora time.Time) ([]candidato, error) {
	audiencias, err := audiencia.SemCienteDoCliente(ctx, m.pool, tenant, cliente)
	if err != nil {
		return nil, err
	}
	prazos, err := processo.PrazosEmAbertoDoCliente(ctx, m.pool, tenant, cliente)
	if err != nil {
		return nil, err
	}
	return append(regraAudiencia(agora, audiencias), regraPrazo(agora, prazos)...), nil
}

// criar grava a proposta, o aviso na Central, a auditoria e o evento; o mesmo fato já proposto não cria (cenário 11).
func criar(ctx context.Context, tx pgx.Tx, r eventos.Recebido, cliente, conversaID pgtype.UUID, c candidato) (bool, error) {
	q := db.New(tx)
	p, err := q.CriarProposta(ctx, db.CriarPropostaParams{TenantID: r.TenantID, Regra: c.Regra, FatoID: c.FatoID,
		ClienteID: cliente, ConversaID: conversaID, Ferramenta: c.Ferramenta, Motivo: c.Motivo})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, registrar(ctx, tx, r, c.Regra, "nada_a_fazer", pgtype.UUID{})
	}
	if err != nil {
		return false, fmt.Errorf("criar proposta: %w", err)
	}
	err = aviso.Abrir(ctx, tx, aviso.Novo{TenantID: r.TenantID, Tipo: aviso.PropostaDoAgente, Gravidade: aviso.Atencao,
		Titulo: "Proposta do agente", Corpo: c.Motivo, RefTipo: "proposta", RefID: p.ID})
	if err != nil {
		return false, err
	}
	if err := registrar(ctx, tx, r, c.Regra, "propos", p.ID); err != nil {
		return false, err
	}
	return true, publicar(ctx, tx, r.TenantID, EventoCriada, p)
}

// nadaAFazer registra a auditoria das regras que não propuseram nada nesta mensagem (cenário 9 e comportamento 7).
func nadaAFazer(ctx context.Context, tx pgx.Tx, r eventos.Recebido, candidatos []candidato) error {
	for _, regra := range []string{RegraAudiencia, RegraPrazo} {
		bateu := false
		for _, c := range candidatos {
			bateu = bateu || c.Regra == regra
		}
		if bateu {
			continue
		}
		if err := registrar(ctx, tx, r, regra, "nada_a_fazer", pgtype.UUID{}); err != nil {
			return err
		}
	}
	return nil
}

func registrar(ctx context.Context, tx pgx.Tx, r eventos.Recebido, regra, resultado string, proposta pgtype.UUID) error {
	err := db.New(tx).RegistrarDecisao(ctx, db.RegistrarDecisaoParams{TenantID: r.TenantID, EventoID: r.ID, Regra: regra,
		Resultado: resultado, PropostaID: proposta})
	if err != nil {
		return fmt.Errorf("registrar decisão: %w", err)
	}
	return nil
}

// publicar manda o fato da proposta ao barramento só com ids.
func publicar(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, nome eventos.Nome, p db.Proposta) error {
	dados := eventos.Dados{"propostaId": p.ID.String(), "clienteId": p.ClienteID.String(), "fatoId": p.FatoID.String()}
	return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: nome, Chave: p.ID.String(), Dados: dados.ComID("conversaId", p.ConversaID)})
}
