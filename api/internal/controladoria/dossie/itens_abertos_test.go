package dossie

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// checklist põe na tarefa, dada pelo título, um checklist com os itens na ordem.
func (c *cenario) checklist(t *testing.T, tarefa, nome string, itens ...string) {
	t.Helper()
	c.gravar(t, `WITH k AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) SELECT $1, id, $3, 'a' FROM tarefas WHERE tenant_id = $1 AND descricao = $2 RETURNING id)
		INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem) SELECT $1, k.id, x.i, lpad(x.n::text, 3, '0') FROM k, unnest($4::text[]) WITH ORDINALITY x (i, n)`, tarefa, nome, itens)
}

// Spec 116, item 12: o que falta está no item por fazer da tarefa aberta do cliente. O feito, o da tarefa concluída ou arquivada, o de
// outro cliente e o de outro escritório ficam fora; o de espaço privado, para quem não o vê, também da conta.
func TestLer_ItensDeChecklistAbertos(t *testing.T) {
	c := escritorio(t)
	joao := c.id(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'João Lima') RETURNING id`)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, criada_em, status, concluida_em, arquivada_em) VALUES
		($1, $2, 'Reunir documentos', 'pessoa', '2026-02-01T13:00:00Z', 'pendente', NULL, NULL), ($1, $2, 'Já concluída', 'pessoa', now(), 'concluida', now(), NULL),
		($1, $2, 'Arquivada', 'pessoa', now(), 'pendente', NULL, now()), ($1, $3, 'Do João', 'pessoa', now(), 'pendente', NULL, NULL)`, c.maria, joao)
	c.gravar(t, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Sócios', 'a', true) RETURNING id),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Acordos', 'a' FROM e RETURNING id)
		INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, lista_id) SELECT $1, $2, 'Privada', 'pessoa', id FROM l`, c.maria)
	c.checklist(t, "Reunir documentos", "Acessos", "Laudo do posto", "RG", "Meu INSS ficticia2030")
	c.gravar(t, `UPDATE checklist_itens SET feito_em = now() WHERE tenant_id = $1 AND texto = 'RG'`)
	c.gravar(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, pai_id, texto, ordem, responsavel_id)
		SELECT $1, checklist_id, id, 'Assinatura do médico', 'a', $2 FROM checklist_itens WHERE tenant_id = $1 AND texto = 'Laudo do posto'`, c.ana)
	for _, tarefa := range []string{"Já concluída", "Arquivada", "Do João", "Privada"} {
		c.checklist(t, tarefa, "Outro", "Item de "+tarefa)
	}
	link := linkDaTarefa + c.id(t, `SELECT id FROM tarefas WHERE tenant_id = $1 AND descricao = 'Reunir documentos'`).String()
	quer := []ItemAberto{
		{Item: "Laudo do posto", Checklist: "Acessos", Tarefa: "Reunir documentos", Link: link},
		{Item: "Assinatura do médico", DentroDe: "Laudo do posto", Checklist: "Acessos", Tarefa: "Reunir documentos", Responsavel: "Ana Souza", Link: link},
		{Item: "Meu INSS " + conhecimento.CredencialRemovida, Checklist: "Acessos", Tarefa: "Reunir documentos", Link: link},
	}
	h := c.ler(t, importadateste.Atendente(t, c.pool, c.tenant), "Maria Souza")
	if l := h.ItensDeChecklist; l == nil || l.Total != 3 || l.ForaDaLista != 0 || !slices.Equal(l.Itens, quer) {
		t.Errorf("o atendente leu %+v", l)
	}
	h = c.ler(t, sessao.Identidade{TenantID: c.tenant, Papel: sessao.Gestor}, "Maria Souza")
	if l := h.ItensDeChecklist; l.Total != 4 || l.Itens[3].Item != "Item de Privada" {
		t.Errorf("o gestor leu %+v", l)
	}
	outro := escritorio(t)
	if l := outro.ler(t, outro.admin, "Maria Souza").ItensDeChecklist; l == nil || l.Total != 0 {
		t.Errorf("a Maria de outro escritório leu %+v; quer total 0", l)
	}
}

// Além do teto, o total conta tudo e foraDaLista diz quantos não vieram.
func TestLer_ItensDeChecklistAlemDoTeto(t *testing.T) {
	c := escritorio(t)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem) VALUES ($1, $2, 'Reunir documentos', 'pessoa')`, c.maria)
	c.checklist(t, "Reunir documentos", "Documentos", slices.Repeat([]string{"Documento"}, tetoDaLista+3)...)
	if l := c.ler(t, c.admin, "Maria Souza").ItensDeChecklist; l.Total != tetoDaLista+3 || l.ForaDaLista != 3 || len(l.Itens) != tetoDaLista {
		t.Errorf("total %d, fora %d, itens %d", l.Total, l.ForaDaLista, len(l.Itens))
	}
}

// Na voz, os itens só vão se couberem com tudo o que já saía; senão, vai o total deles.
func TestParaVoz_ItensDeChecklistSoSeCouberem(t *testing.T) {
	itens := slices.Repeat([]ItemAberto{{Item: strings.Repeat("i", 80), Checklist: "Documentos", Tarefa: "Reunir documentos", Link: linkDaTarefa + strings.Repeat("0", 36)}}, 5)
	h := Historico{ItensDeChecklist: lista(itens, 5)}
	if l := h.ParaVoz().ItensDeChecklist; l.Total != 5 || len(l.Itens) != tetoNaVoz || l.ForaDaLista != 2 {
		t.Errorf("com espaço: %+v", l)
	}
	h.Feito = lista([]Fato{{OQue: strings.Repeat("f", 2_300)}}, 1)
	v := h.ParaVoz()
	if l := v.ItensDeChecklist; l.Total != 5 || len(l.Itens) != 0 || l.ForaDaLista != 5 || len(v.Feito.Itens) != 1 {
		t.Errorf("sem espaço: %+v", l)
	}
	if b, err := json.Marshal(v); err != nil || !strings.Contains(string(b), `"itensDeChecklistAbertos":{"total":5,"foraDaLista":5,"continuaEm":1}`) {
		t.Errorf("na voz: %s, %v", b, err)
	}
}
