package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// gravarCampo traduz a config do ClickUp para o tipo e grava; as opções guardam o id no mapa (tipo opcao), o mesmo
// que vai em config.opcoes[].id.
func (e *execucao) gravarCampo(ctx context.Context, tx pgx.Tx, espaco pgtype.UUID, c clickup.Campo, tipo string) error {
	idOpcao, err := e.idsDasOpcoes(ctx, db.New(tx), c.Config.Opcoes)
	if err != nil {
		return err
	}
	cfg, err := configDoCampo(tipo, c, idOpcao)
	if err != nil {
		e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaCampo, IDExterno: c.ID, Nome: c.Nome, Motivo: motivoDadoRecusado})
		return nil
	}
	return e.gravarCampoConfig(ctx, tx, espaco, c, tipo, cfg)
}

// idsDasOpcoes devolve o id do NM de cada opção: o do mapa, ou um novo.
func (e *execucao) idsDasOpcoes(ctx context.Context, q *db.Queries, ops []clickup.OpcaoCampo) (map[string]pgtype.UUID, error) {
	if len(ops) == 0 {
		return nil, nil
	}
	externos := make([]string, len(ops))
	for i, o := range ops {
		externos[i] = o.ID
	}
	ids, err := e.doMapa(ctx, q, tipoMapaOpcao, externos)
	if err != nil {
		return nil, err
	}
	for _, o := range ops {
		if _, ok := ids[o.ID]; !ok {
			var id pgtype.UUID
			if err := id.Scan(novoID()); err != nil {
				return nil, fmt.Errorf("id da opção: %w", err)
			}
			ids[o.ID] = id
		}
	}
	return ids, nil
}

// gravarCampoConfig grava o campo (no espaço da lista) e o mapa das opções num savepoint.
func (e *execucao) gravarCampoConfig(ctx context.Context, tx pgx.Tx, espaco pgtype.UUID, c clickup.Campo, tipo string, cfg ConfigCampo) error {
	config, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("config do campo: %w", err)
	}
	ordem, err := ChaveEntre(e.ordemCampo, "")
	if err != nil {
		return fmt.Errorf("ordem do campo: %w", err)
	}
	_, err = e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaCampo, IDExterno: c.ID, Nome: c.Nome}, func(q *db.Queries) error {
		r, err := q.ImportarCampo(ctx, db.ImportarCampoParams{
			TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: c.ID, Nome: c.Nome, Config: config, Tipo: tipo,
			EspacoID: espaco, Ordem: ordem, CriadoPor: e.criadaPor, ImportacaoID: e.id,
		})
		if err != nil {
			return err
		}
		e.ordemCampo = ordem
		e.contar(tipoMapaCampo, r.Criado)
		return e.mapearOpcoes(ctx, q, cfg.Opcoes, c.Config.Opcoes)
	})
	return err
}

func (e *execucao) mapearOpcoes(ctx context.Context, q *db.Queries, nm []OpcaoCampo, clickUp []clickup.OpcaoCampo) error {
	if len(nm) == 0 {
		return nil
	}
	externos := make([]string, len(nm))
	internos := make([]pgtype.UUID, len(nm))
	for i, o := range nm {
		externos[i] = clickUp[i].ID
		if err := internos[i].Scan(o.ID); err != nil {
			return fmt.Errorf("id da opção: %w", err)
		}
	}
	return e.mapear(ctx, q, tipoMapaOpcao, externos, internos)
}
