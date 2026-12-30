package dossie

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

func (c *cenario) semCliente(t *testing.T, titulo, descricao, criada string) string {
	t.Helper()
	return linkDaTarefa + c.id(t, `INSERT INTO tarefas (tenant_id, descricao, descricao_rica, origem, criada_em)
		VALUES ($1, $2, jsonb_build_object('blocos', jsonb_build_array(jsonb_build_object('tipo', 'paragrafo', 'texto', $3::text))), 'pessoa', $4) RETURNING id`,
		titulo, descricao, criada).String()
}

// Spec 116, item 25: a tarefa que ninguém ligou à pasta e traz o nome completo do cliente vem à parte, a mais nova primeiro. Pedaço de outro
// nome, a já ligada a uma pasta e a de outro escritório ficam fora; a de espaço privado, para quem não o vê, também da conta.
func TestLer_TarefasSemPasta(t *testing.T) {
	c := escritorio(t)
	joao := c.id(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'João  Conceição') RETURNING id`)
	c.gravar(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Jandira'), ($1, 'Lima % Filho')`)
	c.semCliente(t, "Procuração do Joãozinho Conceição", "Falar com João da Conceição", "2026-03-01T13:00:00Z")
	c.semCliente(t, "Ligar para Jandira", "Lima e Silva Filho", "2026-03-01T13:00:00Z")
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem) VALUES ($1, $2, 'Recurso de João Conceição', 'pessoa')`, c.maria)
	atendente := importadateste.Atendente(t, c.pool, c.tenant)
	for _, nome := range []string{"João Conceição", "Jandira", "Lima % Filho"} {
		if b, err := json.Marshal(c.ler(t, atendente, nome)); err != nil || strings.Contains(string(b), "tarefasSemPasta") {
			t.Errorf("%s sem nenhuma solta: %s, %v", nome, b, err)
		}
	}

	noTitulo := c.semCliente(t, "RECURSO DE JOÃO_CONCEICAO (BPC)", "", "2026-03-01T13:00:00Z")
	naDescricao := c.semCliente(t, "Protocolar, senha: abacate-123", "Cliente: João\nConceição, ligar antes", "2026-03-02T13:00:00Z")
	c.gravar(t, `UPDATE tarefas SET responsavel_id = $2, status = 'em_andamento' WHERE tenant_id = $1 AND descricao LIKE 'RECURSO%'`, c.ana)
	c.semCliente(t, "Acordo de João Conceição", "", "2026-03-03T13:00:00Z")
	c.gravar(t, `UPDATE tarefas SET lista_id = $2, arquivada_em = now() WHERE tenant_id = $1 AND descricao LIKE 'Acordo%'`, c.lista(t, true))
	quer := []TarefaSemPasta{
		{Titulo: "Protocolar, senha: " + conhecimento.CredencialRemovida, Status: "pendente", Responsaveis: []string{}, Link: naDescricao},
		{Titulo: "RECURSO DE JOÃO_CONCEICAO (BPC)", Status: "em andamento", Responsaveis: []string{"Ana Souza"}, Link: noTitulo},
	}
	if l := c.ler(t, atendente, "João Conceição").TarefasSemPasta; l == nil || l.Total != 2 || !reflect.DeepEqual(l.Itens, quer) {
		t.Errorf("o atendente leu %+v; quer %+v", l, quer)
	}
	if l := c.ler(t, sessao.Identidade{TenantID: c.tenant, Papel: sessao.Gestor}, "João Conceição").TarefasSemPasta; l == nil || l.Total != 3 ||
		l.Itens[0].Titulo != "Acordo de João Conceição" || l.Itens[0].Status != "pendente (arquivada)" {
		t.Errorf("o gestor leu %+v", l)
	}
	outro := escritorio(t)
	outro.gravar(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'João Conceição')`)
	if l := outro.ler(t, outro.admin, "João Conceição").TarefasSemPasta; l != nil {
		t.Errorf("o João de outro escritório leu %+v", l)
	}
	c.gravar(t, `UPDATE clientes SET processamento_autorizado = false WHERE tenant_id = $1 AND id = $2`, joao)
	if l := c.ler(t, atendente, "João Conceição").TarefasSemPasta; l != nil {
		t.Errorf("o atendente leu do travado %+v", l)
	}
	if l := c.ler(t, c.admin, "João Conceição").TarefasSemPasta; l == nil || l.Total != 3 {
		t.Errorf("a direção leu do travado %+v", l)
	}
}

func TestLer_TarefasSemPastaAlemDoTeto(t *testing.T) {
	c := escritorio(t)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, descricao, origem) SELECT $1, 'Maria Souza ' || n, 'pessoa' FROM generate_series(1, $2::int) n`, tetoDaLista+3)
	if l := c.ler(t, c.admin, "Maria Souza").TarefasSemPasta; l == nil || l.Total != tetoDaLista+3 || l.ForaDaLista != 3 || len(l.Itens) != tetoDaLista {
		t.Errorf("leu %+v", l)
	}
}

// Na voz, as tarefas sem pasta saem antes dos itens de checklist quando não cabe tudo; o total delas fica sempre.
func TestParaVoz_TarefasSemPastaSoSeCouberem(t *testing.T) {
	soltas := slices.Repeat([]TarefaSemPasta{{Titulo: strings.Repeat("t", 80), Status: "pendente", Link: linkDaTarefa + strings.Repeat("0", 36)}}, 5)
	itens := slices.Repeat([]ItemAberto{{Item: strings.Repeat("i", 80), Checklist: "Documentos", Tarefa: "Reunir documentos", Link: linkDaTarefa + strings.Repeat("0", 36)}}, 5)
	h := Historico{TarefasSemPasta: lista(soltas, 5), ItensDeChecklist: lista(itens, 5)}
	for _, caso := range []struct{ feito, soltas, itens int }{{1, tetoNaVoz, tetoNaVoz}, {1_700, 0, tetoNaVoz}, {2_300, 0, 0}} {
		h.Feito = lista([]Fato{{OQue: strings.Repeat("f", caso.feito)}}, 1)
		v := h.ParaVoz()
		if len(v.TarefasSemPasta.Itens) != caso.soltas || len(v.ItensDeChecklist.Itens) != caso.itens || v.TarefasSemPasta.Total != 5 ||
			v.ItensDeChecklist.Total != 5 || v.TarefasSemPasta.ForaDaLista != 5-caso.soltas {
			t.Errorf("feito de %d: soltas %+v, itens %+v", caso.feito, v.TarefasSemPasta, v.ItensDeChecklist)
		}
	}
	if v := (Historico{}).ParaVoz(); v.TarefasSemPasta != nil || v.ItensDeChecklist != nil {
		t.Errorf("a parte que não veio apareceu na voz: %+v", v)
	}
}
