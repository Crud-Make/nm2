package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Grupos da resposta: os que têm tarefa vêm da consulta; os esperados (os status em vigor da lista, as prioridades,
// as faixas de prazo, as opções do campo) aparecem mesmo vazios, para o quadro ter todas as colunas.

// opcoesDoAgrupamento são as opções do campo de lista suspensa ou etiquetas do agrupar por, na ordem da config.
func opcoesDoAgrupamento(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, a *AgrupamentoVisualizacao) ([]OpcaoCampo, error) {
	if a == nil || a.Tipo != "campo" || (a.TipoCampo != tipoCampoListaSuspensa && a.TipoCampo != tipoCampoEtiquetas) {
		return nil, nil
	}
	cs, err := db.New(tx).CamposPorIds(ctx, db.CamposPorIdsParams{TenantID: tenant, Ids: []pgtype.UUID{mustUUID(a.CampoID)}})
	if err != nil {
		return nil, fmt.Errorf("campo do agrupamento: %w", err)
	}
	if len(cs) == 0 {
		return nil, nil
	}
	var cfg ConfigCampo
	if err := json.Unmarshal(cs[0].Config, &cfg); err != nil {
		return nil, fmt.Errorf("config do campo do agrupamento: %w", err)
	}
	return cfg.Opcoes, nil
}

func idsDasOpcoes(os []OpcaoCampo) []string {
	ids := make([]string, len(os))
	for i, o := range os {
		ids[i] = o.ID
	}
	return ids
}

// gruposEsperados são os grupos que aparecem mesmo sem tarefa, na ordem da tela.
func gruposEsperados(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, n noConsulta, cfg ConfigVisualizacao, opcoes []OpcaoCampo) ([]GrupoConsulta, error) {
	a := cfg.AgruparPor
	switch {
	case a == nil || a.Tipo == "nenhum":
		return []GrupoConsulta{{Chave: chaveTodas}}, nil
	case a.Tipo == "prioridade":
		return gruposDeChaves(ordemPrioridades), nil
	case a.Tipo == "prazo":
		return gruposDeChaves(ordemPrazos), nil
	case a.Tipo == "status" && n.tipo == noLista:
		return statusEsperados(ctx, tx, quem.TenantID, n.id, cfg.IncluirFechadas)
	case a.TipoCampo == tipoCampoCaixa:
		return gruposDeChaves([]string{"true", "false"}), nil
	}
	gs := make([]GrupoConsulta, 0, len(opcoes))
	for _, o := range opcoes {
		gs = append(gs, GrupoConsulta{Chave: o.ID, Rotulo: o.Nome, Cor: o.Cor})
	}
	return gs, nil
}

func gruposDeChaves(chaves []string) []GrupoConsulta {
	gs := make([]GrupoConsulta, len(chaves))
	for i, c := range chaves {
		gs[i] = GrupoConsulta{Chave: c}
	}
	return gs
}

// statusEsperados são os status em vigor na lista (as colunas do quadro); o fechado só com incluirFechadas.
func statusEsperados(ctx context.Context, tx pgx.Tx, tenant, lista pgtype.UUID, fechadas bool) ([]GrupoConsulta, error) {
	sts, err := db.New(tx).StatusEmVigorDaLista(ctx, db.StatusEmVigorDaListaParams{TenantID: tenant, ListaID: lista})
	if err != nil {
		return nil, fmt.Errorf("status da consulta: %w", err)
	}
	gs := []GrupoConsulta{}
	for _, s := range sts {
		if s.Grupo != GrupoFechado || fechadas {
			gs = append(gs, GrupoConsulta{Chave: s.ID.String(), Rotulo: s.Nome, Cor: s.Cor, LimiteAndamento: minutos(s.LimiteAndamento)})
		}
	}
	return gs, nil
}

// montarGrupos junta as linhas (já na ordem dos grupos e, dentro deles, da ordenação) com os esperados; com grupo,
// só aquele.
func montarGrupos(linhas []linhaConsulta, ts []ItemDaConsulta, esperados []GrupoConsulta, grupo *string) []GrupoConsulta {
	var achados []GrupoConsulta
	pos := map[string]int{}
	for i, l := range linhas {
		k, ok := pos[l.grupo.Chave]
		if !ok {
			k, pos[l.grupo.Chave] = len(achados), len(achados)
			achados = append(achados, l.grupo)
			achados[k].Tarefas = []ItemDaConsulta{}
		}
		achados[k].Tarefas = append(achados[k].Tarefas, ts[i])
	}
	out := make([]GrupoConsulta, 0, len(esperados)+len(achados))
	usados := map[string]bool{}
	for _, e := range esperados {
		if grupo != nil && e.Chave != *grupo {
			continue
		}
		if k, ok := pos[e.Chave]; ok {
			e.Total, e.Tarefas, usados[e.Chave] = achados[k].Total, achados[k].Tarefas, true
		}
		if e.Tarefas == nil {
			e.Tarefas = []ItemDaConsulta{}
		}
		out = append(out, e)
	}
	for _, g := range achados {
		if !usados[g.Chave] {
			out = append(out, g)
		}
	}
	if grupo != nil && len(out) == 0 {
		out = append(out, GrupoConsulta{Chave: *grupo, Tarefas: []ItemDaConsulta{}})
	}
	return out[:min(len(out), maxGruposConsulta)]
}
