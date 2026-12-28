package tarefa

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 102, cenário 10: o conflito sinaliza e nada é sobrescrito.

type conflitoGravado struct {
	id     pgtype.UUID
	campos []campoEmConflito
}

func (c conflitoGravado) campo(nome string) *campoEmConflito {
	for i := range c.campos {
		if c.campos[i].Campo == nome {
			return &c.campos[i]
		}
	}
	return nil
}

// conflitos são os abertos do escritório, por id externo.
func (it *importacaoTeste) conflitos(t *testing.T) map[string]conflitoGravado {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT id_externo, id, campos FROM importacoes_conflitos
		WHERE tenant_id = $1 AND resolvido_em IS NULL`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	cs := map[string]conflitoGravado{}
	for linhas.Next() {
		var ext string
		var c conflitoGravado
		var bruto []byte
		if err := linhas.Scan(&ext, &c.id, &bruto); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(bruto, &c.campos); err != nil {
			t.Fatal(err)
		}
		cs[ext] = c
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return cs
}

// noNM é o resumo de cada campo da tarefa no NM.
func (it *importacaoTeste) noNM(t *testing.T, externo string) map[string]string {
	t.Helper()
	lados, err := ladosDasTarefas(t.Context(), it.q, it.e.tenant, externo)
	if err != nil || lados[externo] == nil {
		t.Fatalf("lados de %s: %v (%v)", externo, lados, err)
	}
	return lados[externo].atual
}

func (it *importacaoTeste) historico(t *testing.T) int {
	t.Helper()
	return it.contar(t, `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1`)
}

// completa relê tudo e exige que a rodada conclua.
func (it *importacaoTeste) completa(t *testing.T) relatorioImportacao {
	t.Helper()
	it.retomarImportacao(t, true)
	_, r := it.rodarAteOFim(t)
	return r
}

func comEquipe(t *testing.T, it *importacaoTeste) {
	t.Helper()
	anaNaEquipe(t, it)
	it.executar(t, `UPDATE usuarios SET email = 'x' || uuidv7() || '@teste.br' WHERE email = 'bruno@escritorio.test' AND $1::uuid IS NOT NULL`)
	it.executar(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, 'bruno@escritorio.test', 'Dr. Bruno', 'atendente', 'x')`)
}

// mudancaTeste é o mesmo campo mudado em cada lado e o texto que cada um deve ter no conflito.
type mudancaTeste struct {
	campo, de, para, sql, noNM, noClickUp string
	// junto são outros campos que a mudança no ClickUp leva.
	junto   []string
	preparo func(*importacaoTeste)
}

const daT1 = ` WHERE tenant_id = $1 AND chave_origem = 't1'`

const idDaT1 = `(SELECT id FROM tarefas` + daT1 + `)`

func fechadaNoClickUp(it *importacaoTeste) {
	it.s.Trocar("tasks_9101_0.json", `"id":"p8001_ea","status":"em análise"`, `"id":"p8001_ar","status":"arquivado"`)
	it.s.Trocar("tasks_9101_0.json", `"type":"custom"}`, `"type":"closed"}`)
	it.s.Trocar("tasks_9101_0.json", `"date_closed":null`, `"date_closed":"1730600000000"`)
}

var mudancasPorCampo = []mudancaTeste{
	{campo: campoTitulo, de: `"name":"Petição inicial — Silva"`, para: `"name":"Petição revista"`,
		sql: `UPDATE tarefas SET descricao = 'Do NM'` + daT1, noNM: "Do NM", noClickUp: "Petição revista"},
	{campo: campoDescricao, de: `"markdown_description":"## Petição\n\nRedigir a petição inicial.\n\n- juntar procuração\n- calcular custas\n\n` + "```" + `\nart. 319 CPC\n` + "```" + `\n"`,
		para: `"markdown_description":"Só isto"`, sql: `UPDATE tarefas SET descricao_rica = '{"blocos":[{"id":"b1","tipo":"paragrafo","texto":"Do NM"}]}'` + daT1,
		noNM: "Do NM", noClickUp: "Só isto"},
	{campo: campoStatus, de: `"id":"p8001_ea","status":"em análise"`, para: `"id":"p8001_pr","status":"pronto"`, junto: []string{campoConcluidaEm},
		sql:  `UPDATE tarefas SET (status_id, status) = (SELECT status_id, status FROM tarefas WHERE tenant_id = $1 AND chave_origem = 't1a')` + daT1,
		noNM: "novo", noClickUp: "pronto"},
	{campo: campoPrioridade, de: `"priority":"urgent"`, para: `"priority":"high"`, sql: `UPDATE tarefas SET prioridade = 'baixa'` + daT1, noNM: "Baixa", noClickUp: "Alta"},
	{campo: campoResponsaveis, de: `"assignees":[{"id":101,"username":"Ana Souza","color":"#ff0000","initials":"AS","email":"ana@escritorio.test"`,
		para: `"assignees":[{"id":102,"username":"Bruno Lima","color":"#ff0000","initials":"BL","email":"bruno@escritorio.test"`,
		sql:  `WITH x AS (UPDATE tarefas SET responsavel_id = NULL` + daT1 + `) DELETE FROM tarefas_responsaveis WHERE tenant_id = $1 AND tarefa_id = ` + idDaT1,
		noNM: "", noClickUp: "Bruno Lima, Carla Externa"},
	{campo: campoObservadores, de: `"watchers":[{"id":102,"username":"Bruno Lima","color":"#00ff00","initials":"BL","email":"bruno@escritorio.test","profilePicture":null}]`,
		para: `"watchers":[{"id":101,"username":"Ana Souza","email":"ana@escritorio.test"}]`,
		sql:  `DELETE FROM tarefas_observadores WHERE tenant_id = $1 AND tarefa_id = ` + idDaT1, noNM: "", noClickUp: "Ana Souza"},
	{campo: campoPrazo, de: `"due_date":"1731000000000"`, para: `"due_date":"1731100000000"`,
		sql: `UPDATE tarefas SET prazo = '2025-03-10 15:00+00'` + daT1, noNM: "10/03/2025 12:00", noClickUp: "08/11/2024 18:06"},
	{campo: campoInicio, de: `"start_date":"1730100000000"`, para: `"start_date":"1730200000000"`,
		sql: `UPDATE tarefas SET inicio = '2024-10-20 15:00+00'` + daT1, noNM: "20/10/2024", noClickUp: "29/10/2024"},
	{campo: campoEstimativa, de: `"time_estimate":5400000`, para: `"time_estimate":7200000`,
		sql: `UPDATE tarefas SET estimativa_min = 30` + daT1, noNM: "30 min", noClickUp: "120 min"},
	{campo: campoPontos, de: `"points":3`, para: `"points":5`, sql: `UPDATE tarefas SET pontos = 8` + daT1, noNM: "8", noClickUp: "5"},
	{campo: campoTipo, de: `"custom_item_id":0`, para: `"custom_item_id":1300`,
		sql:  `WITH n AS (INSERT INTO tipos_tarefa (tenant_id, nome) VALUES ($1, 'Do NM') RETURNING id) UPDATE tarefas SET tipo_id = (SELECT id FROM n)` + daT1,
		noNM: "Do NM"},
	{campo: campoPai, de: `"parent":null,"top_level_parent":null`, para: `"parent":"t3","top_level_parent":"t3"`,
		sql: `UPDATE tarefas SET tarefa_pai_id = (SELECT id FROM tarefas WHERE tenant_id = $1 AND chave_origem = 't2')` + daT1, noClickUp: "Contestação — Souza"},
	{campo: campoTags, de: `"tags":[{"name":"urgente"`, para: `"tags":[{"name":"liminar"`,
		sql: `DELETE FROM tarefas_tags WHERE tenant_id = $1 AND tarefa_id = ` + idDaT1, noNM: "", noClickUp: "liminar"},
	{campo: campoChecklists, de: `"name":"Procuração","orderindex":0`, para: `"name":"Procuração nova","orderindex":0`,
		sql:  `UPDATE checklist_itens SET texto = 'RG' WHERE tenant_id = $1 AND texto = 'Comprovante de residência'`,
		noNM: "Documentos: [x] Procuração\nDocumentos: [ ] RG", noClickUp: "Documentos: [x] Procuração nova\nDocumentos: [ ] Comprovante de residência"},
	{campo: campoPersonaliz, de: `"value":"0001234-56.2026.8.26.0100"`, para: `"value":"999"`,
		sql:  `UPDATE tarefas_campos_valores SET valor = '"111"' WHERE tenant_id = $1 AND valor = '"0001234-56.2026.8.26.0100"'`,
		noNM: "Nº do processo: 111", noClickUp: "Nº do processo: 999"},
	{campo: campoConcluidaEm, de: `"date_closed":"1730600000000"`, para: `"date_closed":"1730700000000"`, preparo: fechadaNoClickUp,
		sql: `UPDATE tarefas SET concluida_em = '2025-01-02 15:00+00'` + daT1, noNM: "02/01/2025", noClickUp: "04/11/2024"},
}

func (m mudancaTeste) importar(t *testing.T) *importacaoTeste {
	t.Helper()
	it := novaImportacaoTeste(t)
	comEquipe(t, it)
	if m.preparo != nil {
		m.preparo(it)
	}
	it.rodarAteOFim(t)
	return it
}

func (m mudancaTeste) conferirTextos(t *testing.T, c campoEmConflito) {
	t.Helper()
	if (m.noNM != "" && c.NoNM != m.noNM) || (m.noClickUp != "" && c.NoClickUp != m.noClickUp) || c.NoNM == c.NoClickUp {
		t.Fatalf("conflito = %+v, quer %q e %q", c, m.noNM, m.noClickUp)
	}
}

// Cada campo mudado só no NM fica; mudado também no ClickUp, vira conflito com os dois valores e nada é gravado.
func TestConflitoPorCampo(t *testing.T) {
	for _, m := range mudancasPorCampo {
		t.Run(m.campo, func(t *testing.T) {
			it := m.importar(t)
			it.executar(t, m.sql)
			nm, hist := it.noNM(t, "t1"), it.historico(t)
			it.completa(t)
			if cs := it.conflitos(t); !maps.Equal(it.noNM(t, "t1"), nm) || len(cs) != 0 || it.historico(t) != hist {
				t.Fatalf("mudada só no NM: conflitos %+v, quer a do NM intacta", cs)
			}
			it.s.Trocar("tasks_9101_0.json", m.de, m.para)
			r := it.completa(t)
			if !maps.Equal(it.noNM(t, "t1"), nm) || it.historico(t) != hist {
				t.Fatal("o conflito gravou na tarefa do NM")
			}
			cs := it.conflitos(t)
			c := cs["t1"].campo(m.campo)
			if len(cs) != 1 || c == nil || len(cs["t1"].campos) > 1+len(m.junto) {
				t.Fatalf("conflitos = %+v, quer só o de t1 com %s", cs, m.campo)
			}
			m.conferirTextos(t, *c)
			if n := r.Contagens["tarefa"]; (n != nil && n.Atualizados != 0) || slices.ContainsFunc(r.Falhas, func(f falhaImportacao) bool { return f.Tipo == "tarefa" }) {
				t.Fatalf("contagem = %+v e falhas %+v, quer nada atualizado e o conflito fora das falhas", n, r.Falhas)
			}
		})
	}
}

// Cada campo mudado só no ClickUp atualiza só ele, e reler não muda mais nada.
func TestMudadaSoNoClickUpAtualiza(t *testing.T) {
	for _, m := range mudancasPorCampo {
		t.Run(m.campo, func(t *testing.T) {
			it := m.importar(t)
			antes := it.noNM(t, "t1")
			it.s.Trocar("tasks_9101_0.json", m.de, m.para)
			it.completa(t)
			nm := it.noNM(t, "t1")
			if mudou := camposDiferentes(antes, nm); !slices.Contains(mudou, m.campo) || len(mudou) > 1+len(m.junto) || len(it.conflitos(t)) != 0 {
				t.Fatalf("mudou %v com %d conflitos, quer só %s", mudou, len(it.conflitos(t)), m.campo)
			}
			hist := it.historico(t)
			it.completa(t)
			if !maps.Equal(it.noNM(t, "t1"), nm) || it.historico(t) != hist || len(it.conflitos(t)) != 0 {
				t.Fatal("reler sem mudança mexeu na tarefa")
			}
		})
	}
}

// moverT1 passa a t1 da lista 9101 para a 9102 no ClickUp.
func moverT1(t *testing.T, it *importacaoTeste) {
	t.Helper()
	bruto, err := os.ReadFile("clickup/clickupteste/fixtures/tasks_9101_0.json")
	if err != nil {
		t.Fatal(err)
	}
	_, resto, _ := strings.Cut(string(bruto), "\n")
	t1, _, ok := strings.Cut(resto, "\n {\"id\":\"t1a\"")
	if !ok {
		t.Fatal("a fixture mudou de forma")
	}
	it.s.Trocar("tasks_9101_0.json", t1, "")
	t1 = strings.Replace(t1, `"list":{"id":"9101"`, `"list":{"id":"9102"`, 1)
	t1 = strings.Replace(t1, `"id":"p8001_ea","status":"em análise"`, `"id":"p9102_ab","status":"aberta"`, 1)
	it.s.Trocar("tasks_9102_0.json", `{"tasks":[`, `{"tasks":[`+t1)
}

// A lista entra na matriz à parte: mover no ClickUp troca também o status.
func TestConflitoDeLista(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	antes := it.noNM(t, "t1")
	moverT1(t, it)
	it.completa(t)
	if mudou := camposDiferentes(antes, it.noNM(t, "t1")); !slices.Contains(mudou, campoLista) || len(it.conflitos(t)) != 0 {
		t.Fatalf("mover só no ClickUp mudou %v", mudou)
	}
	it = mudancaTeste{}.importar(t)
	it.executar(t, `WITH l AS (INSERT INTO listas (tenant_id, espaco_id, nome, cor, ordem) SELECT tenant_id, espaco_id, 'Do NM', '#123456', 'z'
		FROM listas WHERE id = (SELECT lista_id FROM tarefas`+daT1+`) RETURNING id) UPDATE tarefas SET lista_id = (SELECT id FROM l)`+daT1)
	antes = it.noNM(t, "t1")
	it.completa(t)
	if !maps.Equal(antes, it.noNM(t, "t1")) || len(it.conflitos(t)) != 0 {
		t.Fatalf("mudada só no NM: conflitos %+v, quer a lista do NM", it.conflitos(t))
	}
	moverT1(t, it)
	it.completa(t)
	c := it.conflitos(t)["t1"].campo(campoLista)
	if c == nil || c.NoNM != "Do NM" || c.NoClickUp != "Entrada" || !maps.Equal(antes, it.noNM(t, "t1")) {
		t.Fatalf("conflito de lista = %+v", c)
	}
}
