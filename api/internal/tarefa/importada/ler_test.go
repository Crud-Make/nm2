package importada

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 091, 3ª rodada, item 3: a tarefa importada volta com status, espaço, pasta, lista, responsável, os três
// comentários em ordem (com a resposta), o anexo e o histórico; senha e token saem mascarados; com a tarefa no NM, o
// texto do acervo vem sem o registro do LerClickUp (os dados estruturados são os do NM).
func TestVerTarefa_ImportadaCompletaEmOrdemEMascarada(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	tarefa := importadateste.TarefaImportada(t, pool, tenant, ana, "86adx58y4")
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · espacos/12/006.md", "", "86adx58y4", "[Tarefa 86adx58y4] Pedir CNIS da Maria\n#### Pedir CNIS da Maria")
	r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "86adx58y4")
	if err != nil || len(r.NoNM) != 1 || len(r.NoAcervo) != 1 || r.NoAcervo[0].Registro != nil {
		t.Fatalf("err=%v registro=%+v", err, r)
	}
	nm := r.NoNM[0]
	if nm.Link != "/tarefas?aberto="+tarefa.String() || nm.Titulo != "Pedir CNIS da Maria" || nm.Status != "aguardando cliente" ||
		nm.Prioridade != "alta" || nm.Prazo == nil || nm.Espaco != "Previdenciário" || nm.Pasta != "Clientes 2026" ||
		nm.Lista != "Maria da Silva" || !slices.Equal(nm.Responsaveis, []string{"Ana Souza"}) || !strings.HasPrefix(nm.Origem, "tarefa importada do ClickUp") {
		t.Fatalf("metadados = %+v", nm)
	}
	if strings.Contains(nm.Descricao, "abc123") || !strings.Contains(nm.Descricao, conhecimento.CredencialRemovida) {
		t.Fatalf("descrição sem máscara: %q", nm.Descricao)
	}
	c := nm.Comentarios
	if len(c) != 3 || c[0].N != 1 || c[1].N != 2 || c[2].N != 3 || c[0].Autor != "Ana Souza" || c[1].RespostaDe != 1 ||
		c[2].RespostaDe != 0 || !strings.HasPrefix(c[1].Texto, "(do ClickUp: João)") || nm.ComentariosAntigosDeFora != 0 {
		t.Fatalf("comentários = %+v", c)
	}
	if strings.Contains(c[2].Texto, "Segredo@123") || !strings.Contains(c[2].Texto, "senha: ") {
		t.Fatalf("senha sem máscara: %q", c[2].Texto)
	}
	if len(nm.Anexos) != 1 || nm.Anexos[0].Nome != "CNIS Maria.pdf" || len(nm.Historico) != 1 || nm.Historico[0].Mudanca != "nome: vazio → Pedir CNIS da Maria" {
		t.Fatalf("anexos=%+v histórico=%+v", nm.Anexos, nm.Historico)
	}
	if r.LinkClickUp != "https://app.clickup.com/t/86adx58y4" || !slices.Contains(r.Avisos, avisoHistoricoClickUp) {
		t.Fatalf("link=%q avisos=%v", r.LinkClickUp, r.Avisos)
	}
}

// Teto: passando de 200 comentários, voltam os 200 mais recentes, em ordem, e a conta dos antigos que ficaram de fora.
func TestVerTarefa_ComentariosAlemDoTetoSaoContados(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	tarefa := importadateste.TarefaImportada(t, pool, tenant, ana, "17tkhj545cb")
	importadateste.Gravar(t, pool, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, texto, criado_em)
		SELECT $1, $2, 'comentário ' || g, '2026-02-01'::timestamptz + g * interval '1 minute' FROM generate_series(1, 200) g`, tenant, tarefa)
	r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "17tkhj545cb")
	if err != nil {
		t.Fatal(err)
	}
	c := r.NoNM[0].Comentarios
	if len(c) != 200 || r.NoNM[0].ComentariosAntigosDeFora != 3 || c[0].N != 4 || c[199].N != 203 || c[199].Texto != "comentário 200" {
		t.Fatalf("de fora=%d primeiro=%+v último=%+v", r.NoNM[0].ComentariosAntigosDeFora, c[0], c[len(c)-1])
	}
}

// corpo1 e corpo2 são as duas partes de uma tarefa do export depois do corte pelo marcador: a parte 2 começa com a
// cauda da 1 (a sobreposição) e traz a credencial que a indexação já teria trocado (a ferramenta mascara de novo).
const (
	cabecalho86akgu78y = "[Tarefa 86akgu78y] Revisão da aposentadoria\nLista: Maria da Silva\n"
	corpo1             = "#### Revisão da aposentadoria\n**Status:** aguardando documentos\n**Prioridade:** urgent\n**Prazo:** 2026-01-10\n" +
		"**Descrição original**\n```text\nConferir tempo especial.\n```\nComentário · 2026-01-02 · Ana\n```text\nPedi o PPP.\n```"
	cauda1 = "Comentário · 2026-01-02 · Ana\n```text\nPedi o PPP.\n```"
	resto2 = "Comentário · 2026-01-05 · João\n```text\nPPP chegou; senha: X9k2\n```"
)

// Tarefa só no acervo, em 2 trechos com sobreposição: o texto volta inteiro, sem repetir a sobreposição e sem os
// cabeçalhos; o registro é lido pelo LerClickUp, com status, prioridade e prazo como estão no texto.
func TestVerTarefa_SoNoAcervoTextoInteiroSemSobreposicao(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · Clientes/maria.md", "arq1", "86akgu78y",
		cabecalho86akgu78y+corpo1, cabecalho86akgu78y+cauda1+"\n"+resto2)
	r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "86akgu78y")
	if err != nil || len(r.NoNM) != 0 || len(r.NoAcervo) != 1 {
		t.Fatalf("err=%v registro=%+v", err, r)
	}
	a := r.NoAcervo[0]
	quer := corpo1 + "\n" + strings.Replace(resto2, "X9k2", conhecimento.CredencialRemovida, 1)
	if a.Texto != quer || strings.Count(a.Texto, "Pedi o PPP.") != 1 || a.Titulo != "Revisão da aposentadoria" || a.CaracteresDeFora != 0 {
		t.Fatalf("texto = %q, quer %q", a.Texto, quer)
	}
	f := a.Fontes
	if len(f) != 1 || f[0].Lista != "Maria da Silva" || f[0].Trechos != 2 || f[0].Caminho != "Clientes/arq1.md" ||
		f[0].Link != "https://drive.google.com/file/d/arq1/view" {
		t.Fatalf("fontes = %+v", f)
	}
	g := a.Registro
	if g == nil || g.Titulo != "Revisão da aposentadoria" || g.Status != "aguardando documentos" || g.Prioridade != "urgent" ||
		g.Prazo != "2026-01-10" || g.Descricao != "Conferir tempo especial." || len(g.Comentarios) != 2 ||
		g.Comentarios[0] != "Pedi o PPP." || strings.Contains(g.Comentarios[1], "X9k2") {
		t.Fatalf("registro = %+v", g)
	}
}

// Spec 092, regra 1: a tarefa só em fonte de área que quem pede não tem é ErrTarefaSemAcesso; com a área, lê.
func TestVerTarefa_EscondidaPelaArea(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · Clientes/maria.md", "arq1", "86akgu78y", cabecalho86akgu78y+corpo1)
	if _, err := pool.Exec(t.Context(), `UPDATE fontes_conhecimento SET areas = '{financeiro}' WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	admin := sessao.Identidade{TenantID: tenant, UsuarioID: ana, Papel: sessao.Admin}
	if _, err := Ler(conhecimento.ComAreas(t.Context(), []string{"comercial"}), pool, admin, "86akgu78y"); !errors.Is(err, acervo.ErrTarefaSemAcesso) {
		t.Fatalf("sem a área: %v", err)
	}
	if _, err := Ler(t.Context(), pool, admin, "zz99zz99z"); !errors.Is(err, acervo.ErrTarefaNaoEncontrada) {
		t.Fatalf("inexistente: %v", err)
	}
	if r, err := Ler(conhecimento.ComAreas(t.Context(), []string{"financeiro"}), pool, admin, "86akgu78y"); err != nil || len(r.NoAcervo) != 1 {
		t.Fatalf("com a área: %v %+v", err, r)
	}
}

// O mesmo texto em duas fontes (espaços e maiúsculas diferentes) aparece uma vez, com as duas fontes; texto diferente
// da mesma tarefa em outra fonte aparece à parte.
func TestVerTarefa_MesmoTextoEmDuasFontesUmaVez(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · espacos/12/006.md", "arq2", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nPedir o CNIS.")
	importadateste.FonteComTrechos(t, pool, tenant, ana, "ClickUp · espacos/12/006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n####  cnis\npedir o  CNIS.")
	importadateste.FonteComTrechos(t, pool, tenant, ana, "Drive · outra/006.md", "", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS\nOutro texto.")
	r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "86adx58y4")
	if err != nil || len(r.NoAcervo) != 2 {
		t.Fatalf("err=%v textos=%+v", err, r.NoAcervo)
	}
	var nomes []string
	for _, f := range r.NoAcervo[0].Fontes {
		nomes = append(nomes, f.Nome)
	}
	if !slices.Equal(nomes, []string{"ClickUp · espacos/12/006.md", "Drive · espacos/12/006.md"}) || r.NoAcervo[1].Texto != "#### CNIS\nOutro texto." {
		t.Fatalf("fontes=%v textos=%+v", nomes, r.NoAcervo)
	}
}

// ID que não existe no NM nem no acervo é ErrTarefaNaoEncontrada; o de outro escritório também (tenant isolado).
func TestVerTarefa_NaoEncontradaETenantIsolado(t *testing.T) {
	pool := testebanco.Pool(t)
	a, ana := importadateste.EscritorioDoClickUp(t, pool)
	importadateste.TarefaImportada(t, pool, a, ana, "86adx58y4")
	importadateste.FonteComTrechos(t, pool, a, ana, "Drive · espacos/12/006.md", "arq3", "86adx58y4", "[Tarefa 86adx58y4] CNIS\n#### CNIS")
	b, _ := importadateste.EscritorioDoClickUp(t, pool)
	if _, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: a, Papel: sessao.Admin}, "zz99zz99z"); !errors.Is(err, acervo.ErrTarefaNaoEncontrada) {
		t.Fatalf("ID inexistente: err=%v", err)
	}
	if r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: b, Papel: sessao.Admin}, "86adx58y4"); !errors.Is(err, acervo.ErrTarefaNaoEncontrada) {
		t.Fatalf("outro escritório leu a tarefa: %+v err=%v", r, err)
	}
	if r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: a, Papel: sessao.Admin}, "86adx58y4"); err != nil || len(r.NoNM) != 1 || len(r.NoAcervo) != 1 {
		t.Fatalf("dono não leu a tarefa: %+v err=%v", r, err)
	}
}

// Formato do export do ClickUp de controladoria/clickup_ler_test.go:5, como o trecho guarda o bloco depois do corte (sem
// o marcador): o LerClickUp lê título, descrição e comentários, e o campo que falta no texto não ganha valor padrão.
func TestRegistroDoAcervo_FormatoDoExportSemInventar(t *testing.T) {
	abc1 := "\n\n#### Pedir documentos\n\n**Status:** complete\n\n**Prioridade:** urgent\n\n**Prazo:** 2026-01-10\n\n" +
		"**Descrição original**\n\n```text\nVer processo 0000001-23.2025.8.26.0100\n```\n\nComentário · data · autor\n\n```text\nCerto\n```\n\n"
	r := registroDoAcervo("abc1", abc1)
	if r.Titulo != "Pedir documentos" || r.Status != "complete" || r.Prioridade != "urgent" || r.Prazo != "2026-01-10" ||
		r.Descricao != "Ver processo 0000001-23.2025.8.26.0100" || !slices.Equal(r.Comentarios, []string{"Certo"}) {
		t.Fatalf("abc1 = %+v", r)
	}
	abc2 := "\n\n#### Segunda\n\n**Status:** open\n\n**Descrição original**\n\n```text\n<p><br/></p>\n```\n"
	if r := registroDoAcervo("abc2", abc2); r.Status != "open" || r.Prioridade != "" || r.Prazo != "" || r.Descricao != "" || len(r.Comentarios) != 0 {
		t.Fatalf("abc2 inventou campo: %+v", r)
	}
	// Trecho antigo (antes do corte pelo marcador) com o próprio marcador e o da tarefa seguinte no fim: vale o bloco dela.
	antigo := "<!-- registro-clickup:abc1 -->" + abc1 + "<!-- registro-clickup:abc2 -->" + abc2
	if r := registroDoAcervo("abc1", antigo); r.Titulo != "Pedir documentos" || !slices.Equal(r.Comentarios, []string{"Certo"}) {
		t.Fatalf("trecho antigo = %+v", r)
	}
	if r := registroDoAcervo("abc3", "sem título nem campos"); r.Titulo != "" || r.Status != "" {
		t.Fatalf("título inventado: %+v", r)
	}
}

// "Lista: <nome>" é cabeçalho só quando igual em todas as partes; corpo que começa assim fica intacto.
func TestSemCabecalhos_ListaSoQuandoIgualEmTodas(t *testing.T) {
	cab := "[Tarefa x1y2z3w45] Título\n"
	ts := []db.TrechosDaTarefaRow{{Conteudo: cab + "Lista: Maria\n#### Título"}, {Conteudo: cab + "Lista: Maria\nfim"}}
	if titulo, lista, corpos := semCabecalhos("x1y2z3w45", ts); titulo != "Título" || lista != "Maria" || !slices.Equal(corpos, []string{"#### Título", "fim"}) {
		t.Fatalf("titulo=%q lista=%q corpos=%q", titulo, lista, corpos)
	}
	ts = []db.TrechosDaTarefaRow{{Conteudo: cab + "#### Título"}, {Conteudo: cab + "Lista: de compras do cliente"}}
	if _, lista, corpos := semCabecalhos("x1y2z3w45", ts); lista != "" || corpos[1] != "Lista: de compras do cliente" {
		t.Fatalf("lista=%q corpos=%q", lista, corpos)
	}
}

// Spec 102, cenário 14: a passagem de status importada tira o aviso e sai com o nome dos status, a data original e sem
// autor; a de outro escritório não conta.
func TestVerTarefa_PassagemDeStatusDoClickUp(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := importadateste.EscritorioDoClickUp(t, pool)
	outro, bia := importadateste.EscritorioDoClickUp(t, pool)
	passagem := func(tenant, tarefa pgtype.UUID) {
		importadateste.Gravar(t, pool, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte, em)
			SELECT tenant_id, id, 'statusId', '"triagem antiga"', to_jsonb(status_id::text), 'pessoa', '2026-01-05T12:00:00Z'
			FROM tarefas WHERE tenant_id = $1 AND id = $2`, tenant, tarefa)
	}
	ler := func() PorID {
		r, err := Ler(t.Context(), pool, sessao.Identidade{TenantID: tenant, Papel: sessao.Admin}, "86adx58y4")
		if err != nil || len(r.NoNM) != 1 {
			t.Fatalf("err=%v registro=%+v", err, r)
		}
		return r
	}
	tarefa := importadateste.TarefaImportada(t, pool, tenant, ana, "86adx58y4")
	passagem(outro, importadateste.TarefaImportada(t, pool, outro, bia, "86adx58y4"))
	if r := ler(); !slices.Contains(r.Avisos, avisoHistoricoClickUp) {
		t.Fatalf("avisos = %v, quer o de que não há passagem", r.Avisos)
	}
	passagem(tenant, tarefa)
	r := ler()
	if len(r.Avisos) != 0 || r.Avisos == nil {
		t.Fatalf("avisos = %#v, quer a lista vazia", r.Avisos)
	}
	quero := mudancaNoNM{Mudanca: "status: triagem antiga → aguardando cliente", Fonte: "clickup",
		Em: time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)}
	h := r.NoNM[0].Historico
	if len(h) != 2 || !h[0].Em.Equal(quero.Em) {
		t.Fatalf("histórico = %+v", h)
	}
	if h[0].Em = quero.Em; h[0] != quero {
		t.Fatalf("passagem = %+v, quer %+v", h[0], quero)
	}
}
