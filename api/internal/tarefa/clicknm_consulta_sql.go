package tarefa

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Montador do SQL da consulta das visualizações (decisão 025): o texto só tem trechos escritos neste código, escolhidos
// pela config já validada; todo valor (inclusive os ids de campo) vai como parâmetro $n. A base fixa ($1 tenant,
// $2 vê todo espaço, $3 usuário) vem sempre e a parte variável só entra com AND, dentro de parênteses.

// fusoClickNM é o fuso do agrupamento por prazo e dos operadores hoje, atrasada e esta_semana.
const fusoClickNM = "America/Sao_Paulo"

// baseFixa é a tarefa do tenant, numa lista, não arquivada e fora de espaço privado sem acesso (055-A1).
const baseFixa = `%[1]s.tenant_id = $1 AND %[1]s.lista_id IS NOT NULL AND %[1]s.arquivada_em IS NULL
  AND ($2::boolean OR NOT EXISTS (SELECT 1 FROM listas bl
       JOIN espacos be ON be.tenant_id = bl.tenant_id AND be.id = bl.espaco_id
       WHERE bl.tenant_id = %[1]s.tenant_id AND bl.id = %[1]s.lista_id AND be.privado
         AND NOT EXISTS (SELECT 1 FROM espacos_membros bm
                         WHERE bm.tenant_id = be.tenant_id AND bm.espaco_id = be.id AND bm.usuario_id = $3::uuid)))`

// colunasConsulta são as colunas da tarefa que a página lê (o resto vem das consultas de cada parte).
const colunasConsulta = `t.id, t.descricao, t.status_id, t.prioridade, t.prazo,
  (t.status <> 'concluida' AND t.prazo IS NOT NULL AND t.prazo <= now() + interval '48 hours')::boolean AS fatal,
  t.lista_id, t.tarefa_pai_id, t.inicio, t.prazo_com_hora, t.tipo, t.tipo_id, t.ordem, t.estimativa_min, t.pontos,
  t.criada_em, t.atualizada_em`

// noConsulta é o dono da consulta já conferido; tipo escritorio não filtra lista.
type noConsulta struct {
	tipo string
	id   pgtype.UUID
}

// montador junta os parâmetros na ordem em que os trechos os citam.
type montador struct {
	args []any
	eu   string
}

func novoMontador(quem sessao.Identidade) *montador {
	return &montador{args: []any{quem.TenantID, PodeVerPrivado(quem.Papel), quem.UsuarioID}, eu: quem.UsuarioID.String()}
}

// semPrivado tira da base fixa todo espaço privado; o "eu" dos filtros continua sendo quem pediu.
func (m *montador) semPrivado() { m.args[1], m.args[2] = false, pgtype.UUID{} }

// param guarda o valor e devolve o $n dele.
func (m *montador) param(v any) string {
	m.args = append(m.args, v)
	return "$" + strconv.Itoa(len(m.args))
}

// base é a parte fixa sobre o apelido dado; sem incluirFechadas, só as abertas.
func (m *montador) base(a string, fechadas bool) string {
	s := fmt.Sprintf(baseFixa, a)
	if !fechadas {
		s += " AND " + a + ".status <> 'concluida'"
	}
	return s
}

// doDono restringe às listas do nó: a lista, as listas da pasta ou as do espaço (com as das pastas dele).
func (m *montador) doDono(n noConsulta) string {
	switch n.tipo {
	case noLista:
		return " AND t.lista_id = " + m.param(n.id)
	case noPasta:
		return " AND t.lista_id IN (SELECT dl.id FROM listas dl WHERE dl.tenant_id = $1 AND dl.pasta_id = " + m.param(n.id) + ")"
	case noEspaco:
		return " AND t.lista_id IN (SELECT dl.id FROM listas dl WHERE dl.tenant_id = $1 AND dl.espaco_id = " + m.param(n.id) + ")"
	}
	return ""
}

// onde é o WHERE das linhas: base, dono, só as raízes fora do modo como_linhas e o filtro da config. Com
// incluirSubtarefas, a raiz entra também quando uma subtarefa direta dela passa no filtro.
func (m *montador) onde(cfg ConfigVisualizacao, n noConsulta) (string, error) {
	w := m.base("t", cfg.IncluirFechadas) + m.doDono(n)
	raizes := cfg.Subtarefas != modoComoLinhas
	if raizes {
		w += " AND t.tarefa_pai_id IS NULL"
	}
	f, err := m.filtro(cfg.Filtros, "t")
	if err != nil || f == "" {
		return w, err
	}
	if raizes && cfg.IncluirSubtarefas {
		g, err := m.filtro(cfg.Filtros, "c")
		if err != nil {
			return w, err
		}
		f = "(" + f + " OR EXISTS (SELECT 1 FROM tarefas c WHERE c.tenant_id = t.tenant_id AND c.tarefa_pai_id = t.id AND " +
			m.base("c", cfg.IncluirFechadas) + " AND " + g + "))"
	}
	return w + " AND " + f, nil
}

// filtro liga as condições por E ou OU; sem condição, vazio.
func (m *montador) filtro(f *FiltrosVisualizacao, a string) (string, error) {
	if f == nil || len(f.Condicoes) == 0 {
		return "", nil
	}
	ligacao := " AND "
	if f.Ligacao == "ou" {
		ligacao = " OR "
	}
	partes := make([]string, 0, len(f.Condicoes))
	for i, k := range f.Condicoes {
		s, err := m.condicao(k, a, fmt.Sprintf("filtros.condicoes[%d]", i))
		if err != nil {
			return "", err
		}
		partes = append(partes, "("+s+")")
	}
	return "(" + strings.Join(partes, ligacao) + ")", nil
}

// ordenacao é o ORDER BY dentro do grupo: os itens da config (nulos no fim) ou a ordem manual, e o id no desempate.
func (m *montador) ordenacao(os []OrdenacaoVisualizacao) (string, error) {
	if len(os) == 0 {
		return "t.ordem ASC NULLS LAST, t.prazo ASC NULLS LAST, t.criada_em DESC, t.id", nil
	}
	partes := make([]string, 0, len(os)+1)
	for i, o := range os {
		expr, err := m.chaveDeOrdem(o, fmt.Sprintf("ordenarPor[%d]", i))
		if err != nil {
			return "", err
		}
		dir, ok := direcoesSQL[o.Direcao]
		if !ok {
			return "", erroConfig(fmt.Sprintf("ordenarPor[%d].direcao", i), tituloConfigInvalida)
		}
		partes = append(partes, expr+" "+dir+" NULLS LAST")
	}
	return strings.Join(append(partes, "t.id"), ", "), nil
}

// direcoesSQL fecha o que entra no SQL: valor fora do mapa é erro, nunca texto da config.
var direcoesSQL = map[string]string{"asc": "ASC", "desc": "DESC"}

// ordensFixas são as expressões dos campos fixos de ordenação; prioridade asc começa pela urgente.
var ordensFixas = map[string]string{
	"ordem": "t.ordem", "prazo": "t.prazo", "inicio": "t.inicio", "criadaEm": "t.criada_em",
	"atualizadaEm": "t.atualizada_em", "nome": "lower(t.descricao)",
	"prioridade": "array_position(ARRAY['urgente','alta','media','baixa'], t.prioridade)",
}

func (m *montador) chaveDeOrdem(o OrdenacaoVisualizacao, caminho string) (string, error) {
	if expr, ok := ordensFixas[o.Campo]; ok {
		return expr, nil
	}
	expr, ok := exprDoValor(o.TipoCampo)
	if o.Campo != "campo" || !ok {
		return "", erroConfig(caminho+".campo", tituloConfigInvalida)
	}
	if o.TipoCampo == tipoCampoCaixa {
		expr = "(v.valor = 'true'::jsonb)"
	}
	return "(SELECT " + expr + " FROM tarefas_campos_valores v WHERE v.tenant_id = t.tenant_id AND v.tarefa_id = t.id" +
		" AND v.campo_id = " + m.param(o.CampoID) + "::uuid)", nil
}

// consultaPagina monta a página dos grupos: cada tarefa ganha a(s) chave(s) do grupo, a posição no grupo (n) e o total
// do grupo; os grupos vão na ordem do peso, com o "vazio" no fim, e no máximo 500.
func consultaPagina(onde, ordem, chaves, janela string) string {
	return `WITH f AS (SELECT t.* FROM tarefas t WHERE ` + onde + `),
g AS (SELECT ` + colunasConsulta + `, k.chave, k.rotulo, k.cor, k.limite, k.peso,
             row_number() OVER (PARTITION BY k.chave ORDER BY ` + ordem + `) AS n,
             count(*) OVER (PARTITION BY k.chave) AS total
      FROM f t CROSS JOIN LATERAL (` + chaves + `) AS k (chave, rotulo, cor, limite, peso)),
r AS (SELECT g.*, dense_rank() OVER (ORDER BY g.chave = 'vazio', g.peso NULLS LAST, lower(g.rotulo), g.chave) AS pos
      FROM g)
SELECT id, descricao, status_id, prioridade, prazo, fatal, lista_id, tarefa_pai_id, inicio, prazo_com_hora, tipo,
       tipo_id, ordem, estimativa_min, pontos, criada_em, atualizada_em, chave, rotulo, cor, limite, total
FROM r WHERE pos <= ` + strconv.Itoa(maxGruposConsulta) + ` AND ` + janela + ` ORDER BY pos, n`
}

// consultaFilhas são as subtarefas diretas das pais da página (modo expandidas), com a mesma base fixa.
func (m *montador) consultaFilhas(fechadas bool, pais []pgtype.UUID) string {
	return `SELECT ` + colunasConsulta + ` FROM tarefas t WHERE ` + m.base("t", fechadas) +
		` AND t.tarefa_pai_id = ANY(` + m.param(pais) + `::uuid[]) ORDER BY t.ordem ASC NULLS LAST, t.criada_em, t.id LIMIT ` +
		strconv.Itoa(maxFilhasConsulta)
}
