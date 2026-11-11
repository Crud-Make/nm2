package tarefa

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Campos personalizados da página da consulta (spec 055-D): só os pedidos nas colunas ou no cartão, em vigor na
// lista de cada tarefa, com os calculados prontos (como a ficha) e a máscara de relação da 055-C.

// camposDaPagina são os campos pedidos e os citados pelas fórmulas deles, os pares em vigor, os valores e os votos.
type camposDaPagina struct {
	campos  map[pgtype.UUID]CampoPersonalizado
	vigor   map[pgtype.UUID]map[pgtype.UUID]bool
	valores map[pgtype.UUID]map[string][]byte
	votos   map[pgtype.UUID]map[string][]pgtype.UUID
}

// camposPedidos são os campoId das colunas e do cartão, sem repetir, na ordem em que aparecem.
func camposPedidos(cfg ConfigVisualizacao) []pgtype.UUID {
	itens := cfg.Colunas
	if cfg.Cartao != nil {
		itens = append(append([]ColunaVisualizacao{}, itens...), cfg.Cartao.Campos...)
	}
	vistos := map[pgtype.UUID]bool{}
	var ids []pgtype.UUID
	for _, c := range itens {
		id := mustUUID(c.CampoID)
		if c.Campo == "campo" && !vistos[id] {
			vistos[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func (p *paginaConsulta) completarCampos(ctx context.Context, b Banco, quem sessao.Identidade, pedidos []pgtype.UUID) error {
	if len(pedidos) == 0 || len(p.ids) == 0 {
		return nil
	}
	q := db.New(b)
	cp, err := lerCamposDaPagina(ctx, q, quem.TenantID, pedidos)
	if err != nil {
		return err
	}
	if err := cp.lerValores(ctx, q, quem.TenantID, p); err != nil {
		return err
	}
	var todos []ValorCampo
	relacoes := map[string]bool{}
	for i := range p.ts {
		p.ts[i].Campos = cp.daTarefa(p.ts[i], pedidos)
		todos = append(todos, p.ts[i].Campos...)
	}
	for _, c := range cp.campos {
		relacoes[c.ID] = c.Tipo == tipoCampoRelacao
	}
	if err := mascararRelacoes(ctx, b, quem, todos, relacoes); err != nil {
		return err
	}
	for i := range p.ts {
		n := len(p.ts[i].Campos)
		copy(p.ts[i].Campos, todos[:n])
		todos = todos[n:]
	}
	return nil
}

// lerCamposDaPagina lê os pedidos e, numa segunda ida, os citados pelas fórmulas que ainda não vieram.
func lerCamposDaPagina(ctx context.Context, q *db.Queries, tenant pgtype.UUID, pedidos []pgtype.UUID) (*camposDaPagina, error) {
	cp := &camposDaPagina{campos: map[pgtype.UUID]CampoPersonalizado{}}
	if err := cp.lerCampos(ctx, q, tenant, pedidos); err != nil {
		return nil, err
	}
	var citados []pgtype.UUID
	for _, c := range cp.campos {
		if f, err := analisarFormula(c.Config.Expressao); c.Tipo == tipoCampoFormula && err == nil {
			for _, id := range f.citados() {
				if _, ok := cp.campos[id]; !ok {
					citados = append(citados, id)
				}
			}
		}
	}
	return cp, cp.lerCampos(ctx, q, tenant, citados)
}

func (cp *camposDaPagina) lerCampos(ctx context.Context, q *db.Queries, tenant pgtype.UUID, ids []pgtype.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	cs, err := q.CamposPorIds(ctx, db.CamposPorIdsParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return fmt.Errorf("campos da consulta: %w", err)
	}
	for _, c := range cs {
		var cfg ConfigCampo
		if err := json.Unmarshal(c.Config, &cfg); err != nil {
			return fmt.Errorf("config do campo da consulta: %w", err)
		}
		cp.campos[c.ID] = CampoPersonalizado{ID: c.ID.String(), Tipo: c.Tipo, Config: cfg}
	}
	return nil
}

// lerValores traz os pares em vigor nas listas da página, os valores gravados e os votos, uma consulta cada.
func (cp *camposDaPagina) lerValores(ctx context.Context, q *db.Queries, tenant pgtype.UUID, p *paginaConsulta) error {
	ids, listas, vistas := make([]pgtype.UUID, 0, len(cp.campos)), []pgtype.UUID{}, map[string]bool{}
	for id := range cp.campos {
		ids = append(ids, id)
	}
	for _, t := range p.ts {
		if !vistas[t.ListaID] {
			vistas[t.ListaID] = true
			listas = append(listas, mustUUID(t.ListaID))
		}
	}
	pares, err := q.CamposEmVigorDasListas(ctx, db.CamposEmVigorDasListasParams{TenantID: tenant, ListaIds: listas, CampoIds: ids})
	if err != nil {
		return fmt.Errorf("campos em vigor da consulta: %w", err)
	}
	cp.vigor = map[pgtype.UUID]map[pgtype.UUID]bool{}
	for _, v := range pares {
		if cp.vigor[v.ListaID] == nil {
			cp.vigor[v.ListaID] = map[pgtype.UUID]bool{}
		}
		cp.vigor[v.ListaID][v.CampoID] = true
	}
	vs, err := q.ValoresDasTarefas(ctx, db.ValoresDasTarefasParams{TenantID: tenant, TarefaIds: p.ids, CampoIds: ids})
	if err != nil {
		return fmt.Errorf("valores da consulta: %w", err)
	}
	cp.valores = map[pgtype.UUID]map[string][]byte{}
	for _, v := range vs {
		if cp.valores[v.TarefaID] == nil {
			cp.valores[v.TarefaID] = map[string][]byte{}
		}
		cp.valores[v.TarefaID][v.CampoID.String()] = v.Valor
	}
	return cp.lerVotos(ctx, q, tenant, p.ids, ids)
}

func (cp *camposDaPagina) lerVotos(ctx context.Context, q *db.Queries, tenant pgtype.UUID, tarefas, campos []pgtype.UUID) error {
	vs, err := q.VotosDasTarefas(ctx, db.VotosDasTarefasParams{TenantID: tenant, TarefaIds: tarefas, CampoIds: campos})
	if err != nil {
		return fmt.Errorf("votos da consulta: %w", err)
	}
	cp.votos = map[pgtype.UUID]map[string][]pgtype.UUID{}
	for _, v := range vs {
		if cp.votos[v.TarefaID] == nil {
			cp.votos[v.TarefaID] = map[string][]pgtype.UUID{}
		}
		cp.votos[v.TarefaID][v.CampoID.String()] = v.Usuarios
	}
	return nil
}

// daTarefa monta os valores pedidos em vigor na lista da tarefa e os guarda nela (o tamanho separa a fatia depois).
func (cp *camposDaPagina) daTarefa(t ItemDaConsulta, pedidos []pgtype.UUID) []ValorCampo {
	id, vigor := mustUUID(t.ID), cp.vigor[mustUUID(t.ListaID)]
	var emVigor []CampoEmVigor
	for cid, c := range cp.campos {
		if vigor[cid] {
			emVigor = append(emVigor, CampoEmVigor{CampoPersonalizado: c})
		}
	}
	base := Tarefa{Subtarefas: t.Subtarefas, Checklist: t.Checklist}
	numeros := numerosDosCampos(emVigor, cp.valores[id], base)
	out := []ValorCampo{}
	for _, cid := range pedidos {
		if c, ok := cp.campos[cid]; ok && vigor[cid] {
			out = append(out, valorNaFicha(c, cp.valores[id], cp.votos[id], numeros, base))
		}
	}
	return out
}
