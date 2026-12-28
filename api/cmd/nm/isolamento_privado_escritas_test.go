package main

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// corposDeEscrita são os corpos válidos por rota: sem eles o 400 da validação esconderia a falta da conferência.
func (c *cenarioIsolado) corposDeEscrita() map[string]string {
	mae, responsavel := c.ids["mae"][0], c.pessoa("responsavel").id
	return map[string]string{
		"PATCH /v1/tarefas/{id}":                          `{"descricao":"Trocada"}`,
		"PUT /v1/tarefas/{id}/status":                     `{"status":"em_andamento"}`,
		"POST /v1/tarefas/{id}/comentarios":               `{"texto":"Intruso"}`,
		"POST /v1/tarefas/{id}/observacoes":               `{"texto":"Intruso"}`,
		"POST /v1/tarefas/{id}/subtarefas":                `{"descricao":"Intrusa"}`,
		"POST /v1/tarefas/{id}/checklists":                `{"nome":"Intruso"}`,
		"POST /v1/tarefas/{id}/dependencias":              `{"bloqueiaId":"` + c.ids["filhaAberta"][0] + `"}`,
		"POST /v1/tarefas/{id}/relacoes":                  `{"tarefaId":"` + mae + `"}`,
		"PUT /v1/tarefas/{id}/estimativas":                `{"itens":[{"usuarioId":"` + responsavel + `","minutos":30}]}`,
		"POST /v1/tarefas/{id}/tempo":                     `{"duracao":"30m"}`,
		"POST /v1/tarefas/{id}/duplicar":                  `{"subtarefas":false,"checklists":false}`,
		"PUT /v1/tarefas/{id}/campos/{campoId}":           `{"valor":"intruso"}`,
		"PUT /v1/clicknm/tarefas/{id}/lugar":              `{"statusId":"` + c.ids["statusAberto"][0] + `","listaId":"` + c.ids["listas"][0] + `"}`,
		"POST /v1/clicknm/tarefas/{id}/pasta":             `{"clienteId":"` + c.ids["clientes"][0] + `"}`,
		"PATCH /v1/clicknm/comentarios/{id}":              `{"texto":"Trocado"}`,
		"PATCH /v1/clicknm/comentarios-painel/{id}":       `{"texto":"Trocado"}`,
		"PATCH /v1/clicknm/checklists/{id}":               `{"nome":"Trocado"}`,
		"POST /v1/clicknm/checklists/{id}/itens":          `{"texto":"Intruso"}`,
		"PATCH /v1/clicknm/checklist-itens/{id}":          `{"feito":true}`,
		"PATCH /v1/clicknm/tempo/{id}":                    `{"notas":"Trocada"}`,
		"PATCH /v1/clicknm/visualizacoes/{id}":            `{"nome":"Trocada"}`,
		"POST /v1/clicknm/visualizacoes/{id}/comentarios": `{"texto":"Intruso"}`,
		"PATCH /v1/clicknm/formularios/{id}":              `{"nome":"Trocado"}`,
		"POST /v1/clicknm/listas/{id}/formularios":        `{"nome":"Intruso"}`,
		"PATCH /v1/clicknm/espacos/{id}":                  `{"nome":"Trocado"}`,
		"POST /v1/clicknm/espacos/{id}/pastas":            `{"nome":"Intrusa"}`,
		"POST /v1/clicknm/espacos/{id}/tags":              `{"nome":"intrusa","cor":"#112233"}`,
		"PATCH /v1/clicknm/pastas/{id}":                   `{"nome":"Trocada"}`,
		"PATCH /v1/clicknm/listas/{id}":                   `{"nome":"Trocada"}`,
		"PATCH /v1/clicknm/tags/{id}":                     `{"nome":"trocada"}`,
		"PATCH /v1/clicknm/campos/{id}":                   `{"nome":"Trocado"}`,
		"POST /v1/clicknm/{donoTipo}/{id}/duplicar":       `{"comTarefas":false}`,
		"PATCH /v1/caco/memorias/{id}":                    `{"texto":"Trocada","tipo":"fato"}`,
	}
}

// escritaIsolada é um pedido que mexeria em dado privado; recusas são os status que valem (vazio: qualquer um fora do 2xx,
// na rota sem corpo válido na tabela). Em todas o banco não pode mudar.
type escritaIsolada struct {
	rota, metodo, alvo, corpo string
	recusas                   []int
}

func (e escritaIsolada) recusou(status int) bool {
	if len(e.recusas) == 0 {
		return status >= 400 && status < 500
	}
	return slices.Contains(e.recusas, status)
}

// ataques são todas as escritas do contrato sobre um id privado, mais as que partem de coisa aberta e citam a privada.
func (c *cenarioIsolado) ataques(t *testing.T, ops []operacaoDoContrato) []escritaIsolada {
	t.Helper()
	corpos := c.corposDeEscrita()
	var es []escritaIsolada
	for _, op := range ops {
		if op.Metodo == http.MethodGet || !c.temAlvo(op) || foraDosAtaques[op.nome()] != "" {
			continue
		}
		corpo, comCorpo := corpos[op.nome()]
		delete(corpos, op.nome())
		if !comCorpo && op.TemCorpo {
			corpo = `{}`
		}
		var recusas []int
		if comCorpo || !op.TemCorpo {
			recusas = []int{http.StatusForbidden, http.StatusNotFound}
		}
		for _, caminho := range c.caminhos(op, c.alvo) {
			es = append(es, escritaIsolada{op.nome(), op.Metodo, caminho, corpo, recusas})
		}
	}
	if len(corpos) > 0 {
		t.Errorf("corpo de rota que saiu do contrato: %v", ordenados(corpos))
	}
	es = append(es, c.ataquesPorCitacao()...)
	// apagar por último: um DELETE que passasse faria a edição seguinte dar 404 por falta do dado
	slices.SortStableFunc(es, func(a, b escritaIsolada) int {
		return cmp.Compare(strings.Count(a.metodo, http.MethodDelete), strings.Count(b.metodo, http.MethodDelete))
	})
	return es
}

// foraDosAtaques são as escritas cujo efeito não é sobre a tarefa privada.
var foraDosAtaques = map[string]string{
	"PATCH /v1/avisos/{id}": "o aviso é do escritório e resolver é de todos; o que ele mostra é conferido na varredura",
}

func (c *cenarioIsolado) temAlvo(op operacaoDoContrato) bool {
	partes := strings.Split(op.Caminho, "/")
	for i, p := range partes[1:] {
		if strings.HasPrefix(p, "{") && (len(c.alvo[partes[i]]) > 0 || partes[i] == "{donoTipo}") {
			return true
		}
	}
	return false
}

// ataquesPorCitacao tentam criar, ligar ou mover usando no corpo o id que a pessoa não vê.
func (c *cenarioIsolado) ataquesPorCitacao() []escritaIsolada {
	p, lista, mae := c.alvo["tarefas"][0], c.alvo["listas"][0], c.ids["mae"][0]
	f := func(metodo, alvo, corpo string) escritaIsolada {
		return escritaIsolada{metodo + " " + alvo + " citando privada", metodo, alvo, corpo, []int{403, 404, 422}}
	}
	// o lote responde 200 com a falha de cada tarefa; a prova é o banco igual
	lote := func(corpo string) escritaIsolada {
		e := f("POST", "/v1/tarefas/lote", corpo)
		e.recusas = []int{200, 403, 404, 422}
		return e
	}
	return []escritaIsolada{
		f("POST", "/v1/tarefas", `{"descricao":"Intrusa","listaId":"`+lista+`"}`),
		f("POST", "/v1/tarefas", `{"descricao":"Intrusa","tarefaPaiId":"`+p+`"}`),
		f("POST", "/v1/tarefas/"+c.ids["filhaAberta"][0]+"/dependencias", `{"esperaPorId":"`+p+`"}`),
		f("POST", "/v1/tarefas/"+c.ids["filhaAberta"][0]+"/relacoes", `{"tarefaId":"`+p+`"}`),
		f("DELETE", "/v1/tarefas/"+mae+"/dependencias/"+p, ""),
		f("DELETE", "/v1/tarefas/"+mae+"/relacoes/"+p, ""),
		f("PUT", "/v1/clicknm/tarefas/"+mae+"/lugar", `{"statusId":"`+c.ids["statusPrivado"][0]+`","listaId":"`+lista+`"}`),
		f("POST", "/v1/clicknm/visualizacoes", `{"tipo":"lista","nome":"Intrusa","dono":{"tipo":"lista","id":"`+lista+`"}}`),
		lote(`{"ids":["` + p + `"],"acao":"prioridade","prioridade":"baixa"}`),
		lote(`{"ids":["` + p + `"],"acao":"duplicar"}`),
		lote(`{"ids":["` + p + `"],"acao":"apagar"}`),
	}
}

// fotoDoBanco é o resumo de cada tabela dos dois escritórios; as sessões ficam de fora porque o próprio teste as cria.
func (c *cenarioIsolado) fotoDoBanco(t *testing.T, consulta string, tenants []string) map[string]string {
	t.Helper()
	linhas, err := c.pool.Query(t.Context(), consulta, tenants)
	if err != nil {
		t.Fatal(err)
	}
	foto := map[string]string{}
	var tabela, soma string
	if _, err := pgx.ForEachRow(linhas, []any{&tabela, &soma}, func() error { foto[tabela] = soma; return nil }); err != nil {
		t.Fatal(err)
	}
	return foto
}

// consultaDaFoto cobre toda tabela com tenant_id, para a escrita que passa não se esconder numa tabela lateral.
func (c *cenarioIsolado) consultaDaFoto(t *testing.T) (consulta string) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT string_agg(format(
			'SELECT %L, count(*) || coalesce(md5(string_agg(x::text, ''|'' ORDER BY x::text)), '''') FROM %I x WHERE tenant_id = ANY($1::uuid[])', table_name, table_name), ' UNION ALL ')
		FROM information_schema.columns JOIN information_schema.tables USING (table_schema, table_name)
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE' AND column_name = 'tenant_id' AND table_name <> 'sessoes'`).Scan(&consulta)
	if err != nil {
		t.Fatal(err)
	}
	return consulta
}

// Quem não vê a tarefa privada também não escreve nela, nem por id no caminho nem citando no corpo: 403 ou 404, sem
// canário na recusa e com o banco igual ao de antes.
func TestIsolamentoDoEspacoPrivadoNasEscritas(t *testing.T) {
	ops := operacoesDoContrato(t)
	for _, nome := range []string{"fora", "responsavel", "outro"} {
		t.Run(nome, func(t *testing.T) {
			c, abrir := abrirIsolamento(t)
			n, ataques, foto := abrir(t, c.pessoa(nome)), c.ataques(t, ops), c.consultaDaFoto(t)
			tenants := []string{c.tenant, c.pessoa("outro").tenant}
			antes := c.fotoDoBanco(t, foto, tenants)
			for _, e := range ataques {
				r := n.pedir(t, e.metodo, e.alvo, e.corpo)
				if r.paniqu != "" || !e.recusou(r.status) {
					t.Errorf("%s em %s = %d %s, quer %v", e.rota, e.alvo, r.status, r.paniqu, e.recusas)
				}
				if v := c.vistos(r); len(v) > 0 {
					t.Errorf("%s: a recusa mostra %v", e.rota, v)
				}
				depois := c.fotoDoBanco(t, foto, tenants)
				for _, tabela := range ordenados(depois) {
					if depois[tabela] != antes[tabela] {
						t.Errorf("%s em %s = %d e mudou %s", e.rota, e.alvo, r.status, tabela)
					}
				}
				antes = depois
			}
			t.Logf("%s: %d escritas tentadas", nome, len(ataques))
		})
	}
	t.Run("os corpos valem para quem pode", func(t *testing.T) {
		c, abrir := abrirIsolamento(t)
		c.conferirCorpos(t, abrir(t, c.pessoa("admin")), abrir(t, c.pessoa("membro")), ops)
	})
}

// conferirCorpos prova que a recusa vem do acesso e não do corpo: para quem pode, todos dão 2xx. Comentário só o autor
// muda, por isso o membro; o lugar tira a tarefa da lista privada e o lote apaga, por isso vêm depois.
func (c *cenarioIsolado) conferirCorpos(t *testing.T, admin, autor *navegador, ops []operacaoDoContrato) {
	t.Helper()
	corpos := c.corposDeEscrita()
	var es, mudanca []escritaIsolada
	for _, op := range ops {
		corpo, ok := corpos[op.nome()]
		if !ok {
			continue
		}
		e := escritaIsolada{rota: op.nome(), metodo: op.Metodo, alvo: c.caminhos(op, c.alvo)[0], corpo: corpo}
		if strings.HasSuffix(op.Caminho, "/lugar") {
			mudanca = append(mudanca, e)
		} else {
			es = append(es, e)
		}
	}
	for _, e := range slices.Concat(es, mudanca, c.ataquesPorCitacao()) {
		n := admin
		if strings.HasPrefix(e.rota, "PATCH /v1/clicknm/comentarios") {
			n = autor
		}
		if r := n.pedir(t, e.metodo, e.alvo, e.corpo); r.status/100 != 2 {
			t.Errorf("%s com %s = %d para quem pode: %.200s", e.rota, e.corpo, r.status, r.texto)
		}
	}
}

// A mãe aberta é de todos, mas a subtarefa dela em lista privada não: quem não a vê não a muda nem a apaga pela mãe
// (apagada a mãe, a subtarefa fica solta na lista dela).
func TestSubtarefaPrivadaResisteAEscritaNaMaeAberta(t *testing.T) {
	c, abrir := abrirIsolamento(t)
	mae, sub := c.ids["mae"][0], c.ids["subtarefa"][0]
	linha := func() string {
		return c.novo(t, `SELECT coalesce((SELECT md5((to_jsonb(x) - 'tarefa_pai_id')::text) FROM tarefas x WHERE id = $1), 'apagada')`, sub)
	}
	antes, n := linha(), abrir(t, c.pessoa("fora"))
	for _, e := range []escritaIsolada{
		{metodo: "PUT", alvo: "/v1/tarefas/" + mae + "/status", corpo: `{"status":"concluida"}`},
		{metodo: "POST", alvo: "/v1/tarefas/lote", corpo: `{"ids":["` + mae + `"],"acao":"arquivar"}`},
		{metodo: "DELETE", alvo: "/v1/tarefas/" + mae},
	} {
		r := n.pedir(t, e.metodo, e.alvo, e.corpo)
		if depois := linha(); depois != antes {
			t.Errorf("%s %s %s = %d e a subtarefa privada foi de %s para %s", e.metodo, e.alvo, e.corpo, r.status, antes, depois)
			antes = depois
		}
	}
}
