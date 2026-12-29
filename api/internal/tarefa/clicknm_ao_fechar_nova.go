package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// gerarProxima cria a tarefa do ciclo seguinte (origem recorrencia, chave_origem = a anterior: uma só por ciclo, pelo
// UNIQUE) no fim do status inicial, copiando o que a regra marca, e publica tarefa.criada.v1.
func gerarProxima(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, t db.Tarefa, r Regra, c cicloNovo) error {
	q := db.New(tx)
	p := db.CriarRecorrenciaParams{TenantID: t.TenantID, AnteriorID: t.ID, Motivo: TextoOuNulo(r.motivo()), StatusID: c.statusID,
		Prazo: c.prazo, Inicio: c.inicio, CriadaPor: quem.UsuarioID}
	if r.copia("descricaoRica") {
		p.DescricaoRica = t.DescricaoRica
	}
	if r.copia("responsaveis") {
		p.ResponsavelID = t.ResponsavelID
	}
	if t.ListaID.Valid && c.statusID.Valid {
		ordem, err := ordemNoFimDoStatus(ctx, q, t.TenantID, t.ListaID, c.statusID)
		if err != nil {
			return err
		}
		p.Ordem = TextoOuNulo(ordem)
	}
	nova, err := q.CriarRecorrencia(ctx, p)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // o ciclo já gerou a próxima
	}
	if err != nil {
		return fmt.Errorf("criar recorrência: %w", err)
	}
	if err := copiarDaRegra(ctx, tx, quem, t.ID, nova, r); err != nil {
		return err
	}
	dados := DadosDoFato(nova, FonteRecorrencia, "origem", "recorrencia").ComID("responsavelId", p.ResponsavelID)
	if err := eventos.Publicar(ctx, tx, t.TenantID, eventos.Evento{Nome: EventoCriada, Chave: nova.String(), Dados: dados}); err != nil {
		return fmt.Errorf("publicar tarefa criada: %w", err)
	}
	if !t.ListaID.Valid {
		return entrarNaEntrada(ctx, tx, t.TenantID, nova)
	}
	return avisarTelaDaTarefa(ctx, tx, t.TenantID, nova)
}

// copiarDaRegra copia responsáveis, tags, checklists e subtarefas quando a regra marca cada um.
func copiarDaRegra(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, de, para pgtype.UUID, r Regra) error {
	q := db.New(tx)
	tenant := quem.TenantID
	if r.copia("responsaveis") {
		rs, err := q.ResponsaveisDasTarefas(ctx, db.ResponsaveisDasTarefasParams{TenantID: tenant, TarefaIds: []pgtype.UUID{de}})
		if err != nil {
			return fmt.Errorf("responsáveis da anterior: %w", err)
		}
		ids := make([]pgtype.UUID, 0, len(rs))
		for _, l := range rs {
			ids = append(ids, l.UsuarioID)
		}
		if err := q.TrocarResponsaveis(ctx, db.TrocarResponsaveisParams{TenantID: tenant, TarefaID: para, UsuarioIds: ids}); err != nil {
			return fmt.Errorf("copiar responsáveis: %w", err)
		}
	}
	if r.copia("tags") {
		ts, err := q.TagsDasTarefas(ctx, db.TagsDasTarefasParams{TenantID: tenant, TarefaIds: []pgtype.UUID{de}})
		if err != nil {
			return fmt.Errorf("tags da anterior: %w", err)
		}
		ids := make([]pgtype.UUID, 0, len(ts))
		for _, l := range ts {
			ids = append(ids, l.ID)
		}
		if err := q.TrocarTagsTarefa(ctx, db.TrocarTagsTarefaParams{TenantID: tenant, TarefaID: para, TagIds: ids}); err != nil {
			return fmt.Errorf("copiar tags: %w", err)
		}
	}
	if r.copia("checklists") {
		if err := copiarChecklists(ctx, tx, tenant, de, para); err != nil {
			return err
		}
	}
	if r.copia("subtarefas") {
		// a cópia é do sistema: leva também a privada que quem fechou não vê (fica na lista dela); a autoria não muda
		sistema := IdentidadeDoAgente(tenant)
		sistema.UsuarioID = quem.UsuarioID
		return copiarSubtarefas(ctx, tx, sistema, de, para, pgtype.UUID{})
	}
	return nil
}

// ordemNoFimDoStatus é a chave depois da última tarefa do status na lista.
func ordemNoFimDoStatus(ctx context.Context, q *db.Queries, tenant, lista, status pgtype.UUID) (string, error) {
	ultima, err := q.UltimaOrdemTarefa(ctx, db.UltimaOrdemTarefaParams{TenantID: tenant, ListaID: lista, StatusID: status})
	if err != nil {
		return "", fmt.Errorf("última ordem: %w", err)
	}
	return ChaveEntre(ultima, "")
}
