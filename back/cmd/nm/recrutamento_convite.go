package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/recrutamento"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
)

// ligarRecrutamento liga os jobs da análise da assinatura e do convite (spec 048) e o envio por template.
func ligarRecrutamento(workers *river.Workers, pool *pgxpool.Pool, e envio, m modulos) {
	river.AddWorker(workers, recrutamento.NovoAnalisador(m.recrutamento))
	river.AddWorker(workers, recrutamento.NovoAvaliador(m.recrutamento))
	river.AddWorker(workers, recrutamento.NovoConvidador(m.recrutamento))
	m.recrutamento.LigarMensageiro(mensageiroConvite{pool: pool, conversas: m.conversas, templates: e.templates})
}

// variaveisConvite: nome, data por extenso e link (spec 048 cenário 15).
const variaveisConvite = 3

// mensageiroConvite manda o convite da entrevista pelo envio de template do módulo conversa (specs 005 e 009),
// sempre template: o candidato nunca abriu a janela de 24 h.
type mensageiroConvite struct {
	pool      *pgxpool.Pool
	conversas *conversa.Modulo
	templates *whatsapp.Templates
}

func (m mensageiroConvite) ConferirTemplate(ctx context.Context, tenant pgtype.UUID, nome string) error {
	_, err := m.modelo(ctx, tenant, nome)
	return err
}

func (m mensageiroConvite) modelo(ctx context.Context, tenant pgtype.UUID, nome string) (conversa.Modelo, error) {
	modelo, tem, err := templateDoNome(m.templates, nome)(ctx, tenant)
	if err != nil {
		return conversa.Modelo{}, fmt.Errorf("template do convite: %w", err)
	}
	if !tem || !modelo.Suportado || len(modelo.Variaveis) != variaveisConvite {
		return conversa.Modelo{}, recrutamento.ErrSemTemplate
	}
	return modelo, nil
}

func (m mensageiroConvite) EnviarConvite(ctx context.Context, e recrutamento.EnvioConvite) (string, error) {
	modelo, err := m.modelo(ctx, e.TenantID, e.Template)
	if errors.Is(err, recrutamento.ErrSemTemplate) {
		return "", &recrutamento.RecusaError{Motivo: "O template do convite deixou de estar aprovado na Meta."}
	}
	if err != nil {
		return "", err
	}
	conversaID, err := m.conversaDoCandidato(ctx, e.TenantID, e.Whatsapp, e.Valores[0])
	if err != nil {
		return "", err
	}
	valores := make(map[string]string, variaveisConvite)
	for i, v := range modelo.Variaveis {
		valores[v] = e.Valores[i]
	}
	item, err := m.conversas.EnviarDaAutomacao(ctx, conversa.EnvioAutomacao{
		TenantID: e.TenantID, ConversaID: conversaID, Chave: e.Chave,
		Template: &conversa.PedidoTemplate{Modelo: modelo, Valores: valores},
	})
	switch {
	case errors.Is(err, contato.ErrBloqueado):
		return "", &recrutamento.RecusaError{Motivo: "O candidato pediu para não receber mensagens."}
	case err != nil:
		return "", fmt.Errorf("enviar convite: %w", err)
	case item.Status != "falhou":
		return item.IDExterno, nil
	case item.ErroMotivo == conversa.MotivoCanalSemAcesso:
		return "", &recrutamento.RecusaError{Motivo: conversa.MotivoCanalSemAcesso}
	case item.ErroCodigo != 0:
		return "", &recrutamento.RecusaError{Motivo: fmt.Sprintf("A Meta recusou o envio (código %d).", item.ErroCodigo)}
	}
	return "", fmt.Errorf("meta fora ou sem resposta: %s", item.ErroMotivo)
}

// conversaDoCandidato acha ou cria o contato e a conversa do WhatsApp do candidato (id externo sem o +).
func (m mensageiroConvite) conversaDoCandidato(ctx context.Context, tenant pgtype.UUID, e164, nome string) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		fone := strings.TrimPrefix(e164, "+")
		contatoID, err := contato.Garantir(ctx, tx, contato.Dados{TenantID: tenant, Canal: "whatsapp", IDExterno: fone, Nome: nome})
		if err != nil {
			return err
		}
		id, err = conversa.IniciarLead(ctx, tx, tenant, contatoID, "whatsapp", "Convite de entrevista", "", "recrutamento")
		return err
	})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("conversa do candidato: %w", err)
	}
	return id, nil
}
