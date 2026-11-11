package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// SalvarRascunho cria o rascunho ou troca o que existe; a publicada segue atendendo (cenário 27). Dois salvando, vale o último.
func (m *Modulo) SalvarRascunho(ctx context.Context, tenant, usuario pgtype.UUID, chave, instrucoes string, ps []string) (Agente, error) {
	canal, err := m.canalConectado(ctx, tenant) // para o bloqueioPublicar da resposta
	if err != nil {
		return Agente{}, fmt.Errorf("canal conectado: %w", err)
	}
	return m.comAgenteTravado(ctx, tenant, chave, canal, func(q *db.Queries, c Chave) error {
		instrucoes, ps, err := m.validarRascunho(c.Papel, instrucoes, ps)
		if err != nil {
			return err
		}
		_, err = q.SalvarRascunho(ctx, db.SalvarRascunhoParams{
			Instrucoes: instrucoes, PalavrasPassagem: ps, CriadaPor: usuario, TenantID: tenant, AgenteID: c.ID,
		})
		if err != nil {
			return fmt.Errorf("salvar rascunho: %w", err)
		}
		return nil
	})
}

// comAgenteTravado abre a transação com a linha do agente da chave travada: quem chega depois espera e já lê o que o
// primeiro gravou (Read Committed tira foto nova a cada comando). Arquivado é 404. Devolve o agente como ficou, lido
// na mesma transação; os nomes saem depois do commit.
func (m *Modulo) comAgenteTravado(ctx context.Context, tenant pgtype.UUID, chave string, canal bool, f func(*db.Queries, Chave) error) (Agente, error) {
	var a Agente
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		c, err := chaveParaEscrever(ctx, tx, tenant, chave)
		if err != nil {
			return err
		}
		q := db.New(tx)
		if _, err := q.TravarAgente(ctx, db.TravarAgenteParams{TenantID: tenant, AgenteID: c.ID}); err != nil {
			return fmt.Errorf("travar agente: %w", err)
		}
		if err := f(q, c); err != nil {
			return err
		}
		a, err = m.lerPapel(ctx, q, tenant, c.ID, canal)
		return err
	})
	if err != nil {
		return Agente{}, err
	}
	return a, m.preencherNomes(ctx, tenant, versoesDe(&a))
}
