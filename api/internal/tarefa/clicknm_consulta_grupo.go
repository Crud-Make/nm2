package tarefa

import (
	"strconv"
)

// Agrupamento da consulta (spec 055-D, item 29): cada tarefa ganha uma ou mais chaves de grupo (a tag, o responsável e
// as etiquetas põem a tarefa em vários grupos), com o rótulo, a cor, o limite de andamento e o peso que ordena os grupos.
// Sem valor, a chave é "vazio"; sem agrupamento, "todas".

const (
	chaveVazio = "vazio"
	chaveTodas = "todas"
)

// Ordens fixas dos grupos de prioridade e de prazo; o peso é a posição nelas.
var (
	ordemPrioridades = []string{"urgente", "alta", "media", "baixa"}
	ordemPrazos      = []string{"atrasada", "hoje", "esta_semana", "depois", "sem_prazo"}
)

const semGrupo = `SELECT 'todas'::text, ''::text, NULL::text, NULL::int, 0`

const grupoStatus = `SELECT coalesce(t.status_id::text, 'vazio'), coalesce(s.nome, ''), s.cor, s.limite_andamento,
  array_position(ARRAY['nao_iniciado','ativo','fechado'], s.grupo) * 1000 + s.ordem
  FROM (SELECT 1) u LEFT JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id`

const grupoPrioridade = `SELECT t.prioridade, ''::text, NULL::text, NULL::int,
  array_position(ARRAY['urgente','alta','media','baixa'], t.prioridade)`

// grupoPrazo usa as faixas do fuso de São Paulo; a semana vai de segunda a domingo.
const grupoPrazo = `SELECT b.c, ''::text, NULL::text, NULL::int,
  array_position(ARRAY['atrasada','hoje','esta_semana','depois','sem_prazo'], b.c)
  FROM (SELECT CASE WHEN t.prazo IS NULL THEN 'sem_prazo'
    WHEN (t.prazo AT TIME ZONE '` + fusoClickNM + `')::date < ` + hojeSP + ` THEN 'atrasada'
    WHEN (t.prazo AT TIME ZONE '` + fusoClickNM + `')::date = ` + hojeSP + ` THEN 'hoje'
    WHEN date_trunc('week', t.prazo AT TIME ZONE '` + fusoClickNM + `') = date_trunc('week', now() AT TIME ZONE '` +
	fusoClickNM + `') THEN 'esta_semana'
    ELSE 'depois' END AS c) b`

const grupoResponsavel = `SELECT x.usuario_id::text, u.nome, NULL::text, NULL::int, 0
  FROM tarefas_responsaveis x JOIN usuarios u ON u.tenant_id = x.tenant_id AND u.id = x.usuario_id
  WHERE x.tenant_id = t.tenant_id AND x.tarefa_id = t.id
  UNION ALL SELECT 'vazio', '', NULL, NULL, 0
  WHERE NOT EXISTS (SELECT 1 FROM tarefas_responsaveis x WHERE x.tenant_id = t.tenant_id AND x.tarefa_id = t.id)`

const grupoTag = `SELECT x.tag_id::text, g.nome, g.cor, NULL::int, 0
  FROM tarefas_tags x JOIN tags_tarefa g ON g.tenant_id = x.tenant_id AND g.id = x.tag_id
  WHERE x.tenant_id = t.tenant_id AND x.tarefa_id = t.id
  UNION ALL SELECT 'vazio', '', NULL, NULL, 0
  WHERE NOT EXISTS (SELECT 1 FROM tarefas_tags x WHERE x.tenant_id = t.tenant_id AND x.tarefa_id = t.id)`

// valorDoGrupo liga o valor do campo à tarefa; termina no $n do campo.
const valorDoGrupo = `tarefas_campos_valores v WHERE v.tenant_id = t.tenant_id AND v.tarefa_id = t.id AND v.campo_id = `

// itensDoValor abre o array do valor (etiquetas, pessoas); o valor fora do formato não abre nada.
const itensDoValor = `jsonb_array_elements_text(CASE WHEN jsonb_typeof(v.valor) = 'array' THEN v.valor ELSE '[]' END)`

// chaves é o LATERAL das chaves de grupo de cada tarefa; opcoes são os ids das opções do campo, na ordem da config.
func (m *montador) chaves(a *AgrupamentoVisualizacao, opcoes []string) (string, error) {
	if a == nil {
		return semGrupo, nil
	}
	fixos := map[string]string{"nenhum": semGrupo, "status": grupoStatus, "prioridade": grupoPrioridade,
		"prazo": grupoPrazo, "responsavel": grupoResponsavel, "tag": grupoTag}
	if s, ok := fixos[a.Tipo]; ok {
		return s, nil
	}
	if a.Tipo != "campo" {
		return "", erroConfig("agruparPor.tipo", tituloConfigInvalida)
	}
	campo := m.param(a.CampoID) + "::uuid"
	switch a.TipoCampo {
	case tipoCampoListaSuspensa:
		return `SELECT coalesce(o.c, 'vazio'), ''::text, NULL::text, NULL::int, array_position(` + m.param(opcoes) +
			`::text[], o.c) FROM (SELECT (SELECT v.valor #>> '{}' FROM ` + valorDoGrupo + campo + `) AS c) o`, nil
	case tipoCampoEtiquetas:
		return m.grupoDeItens(campo, `'', NULL::text, NULL::int, array_position(`+m.param(opcoes)+`::text[], e.c)`, ""), nil
	case tipoCampoPessoas:
		return m.grupoDeItens(campo, `coalesce(u.nome, ''), NULL::text, NULL::int, 0`,
			` LEFT JOIN usuarios u ON u.tenant_id = t.tenant_id AND u.id::text = e.c`), nil
	case tipoCampoCaixa:
		return `SELECT b.c, ''::text, NULL::text, NULL::int, CASE b.c WHEN 'true' THEN 0 ELSE 1 END
  FROM (SELECT CASE WHEN EXISTS (SELECT 1 FROM ` + valorDoGrupo + campo + ` AND v.valor = 'true'::jsonb)
    THEN 'true' ELSE 'false' END AS c) b`, nil
	}
	return "", erroConfig("agruparPor.campoId", tituloConfigInvalida)
}

// grupoDeItens põe a tarefa num grupo por item do array do valor, ou no "vazio" sem item.
func (m *montador) grupoDeItens(campo, resto, juncao string) string {
	return `SELECT e.c, ` + resto + ` FROM (SELECT v.valor FROM ` + valorDoGrupo + campo + `) v CROSS JOIN LATERAL ` +
		itensDoValor + ` AS e (c)` + juncao + `
  UNION ALL SELECT 'vazio', '', NULL, NULL, 0
  WHERE NOT EXISTS (SELECT 1 FROM ` + valorDoGrupo + campo + ` AND jsonb_typeof(v.valor) = 'array'
    AND jsonb_array_length(v.valor) > 0)`
}

// janela escolhe as linhas da página: sem grupo, as 50 primeiras de cada um; com grupo, a página dele (200).
func (m *montador) janela(grupo *string, pagina int) string {
	if grupo == nil {
		return "n <= " + strconv.Itoa(porGrupoConsulta)
	}
	de := (pagina - 1) * porPaginaLista
	return "chave = " + m.param(*grupo) + "::text AND n > " + strconv.Itoa(de) + " AND n <= " + strconv.Itoa(de+porPaginaLista)
}
