package tarefa

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenários 2, 6 e 9, na fase docs: o Doc só entra se tudo que está acima dele no ClickUp pode entrar.

// docEm troca o pai do Doc d1-100, que nas fixtures é a lista 9101.
func docEm(s *clickupteste.Servidor, tipo int, id string) {
	s.Trocar("docs_9001.json", `{"id": "9101", "type": 6}`, fmt.Sprintf(`{"id": %q, "type": %d}`, id, tipo))
}

// fasesDeDocs prepara o cenário do cenarioDocs contando os pedidos ao ClickUp, com a memória do Caco ligada.
func fasesDeDocs(t *testing.T, srv *clickupteste.Servidor) (*importacaoTeste, func() *execucao, *pastaFalsaDocs) {
	t.Helper()
	pool := testebanco.Pool(t)
	c, _, p := cenarioDocs(t, pool, srv)
	it := &importacaoTeste{pool: pool, q: db.New(pool), e: c.escritorio, s: srv, t: &transporteContado{base: srv.Client().Transport}, id: c.importacao}
	return it, func() *execucao {
		e := c.execucao(pool)
		e.cliente = mascarado(srv.Cliente(clickupteste.Token, clickup.ComHTTP(&http.Client{Transport: it.t})))
		e.pasta, e.indexar, e.limparBloqueios = p, true, true
		return e
	}, p
}

// docsBloqueados são os bloqueios de Doc como "id motivo espaço tarefas", em ordem.
func (it *importacaoTeste) docsBloqueados(t *testing.T) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT concat_ws(' ', id_externo, motivo, espaco_externo, tarefas) FROM importacoes_bloqueios
		WHERE tenant_id = $1 AND importacao_id = $2 AND tipo = 'doc' ORDER BY 1`, it.e.tenant, it.id)
	if err != nil {
		t.Fatal(err)
	}
	bs, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

func TestDocDeLugarPrivadoFicaDeFora(t *testing.T) {
	recusar := func(status int) func(s *clickupteste.Servidor) {
		return func(s *clickupteste.Servidor) { s.RecusarAcesso(clickup.TipoLista, clickupteste.ListaID, status) }
	}
	for nome, c := range map[string]struct {
		preparar func(s *clickupteste.Servidor)
		bloqueio string
	}{
		"espaço privado sem a dona do escritório": {func(s *clickupteste.Servidor) {
			s.Trocar("spaces_9001.json", "ana@escritorio.test", "outra@escritorio.test")
		}, "gestor_sem_acesso 7001 0"},
		"pasta da lista": {func(s *clickupteste.Servidor) { s.Privar(clickup.TipoPasta, clickupteste.PastaID) }, "privado 7001 0"},
		"pasta": {func(s *clickupteste.Servidor) {
			docEm(s, clickup.PaiPasta, clickupteste.PastaID)
			s.Privar(clickup.TipoPasta, clickupteste.PastaID)
		}, "privado 7001 0"},
		"pasta de cima": {func(s *clickupteste.Servidor) {
			s.Trocar("folders_7001.json", `"id":"8001",`, `"id":"8001","parent_folder":"8000",`)
			s.Privar(clickup.TipoPasta, "8000")
		}, "privado 7001 0"},
		"pasta arquivada, sem dizer a de cima": {func(s *clickupteste.Servidor) {
			s.Trocar("folders_7001.json", `"id":"8001",`, `"id":"8002",`)
		}, "nao_verificado 7001 0"},
		"lista":              {func(s *clickupteste.Servidor) { s.Privar(clickup.TipoLista, clickupteste.ListaID) }, "privado 7001 0"},
		"lista com 403":      {recusar(http.StatusForbidden), "nao_verificado  0"},
		"lista com 404":      {recusar(http.StatusNotFound), "nao_verificado  0"},
		"lista sem o campo":  {func(s *clickupteste.Servidor) { s.SemCampoPrivado(clickup.TipoLista, clickupteste.ListaID) }, "nao_verificado  0"},
		"lista que não abre": {func(s *clickupteste.Servidor) { docEm(s, clickup.PaiLista, "9999") }, "nao_verificado  0"},
		"tarefa": {func(s *clickupteste.Servidor) {
			docEm(s, clickup.PaiTarefa, "t2")
			s.Privar(clickup.TipoTarefa, "t2")
		}, "privado 7001 0"},
		"subtarefa de tarefa privada": {func(s *clickupteste.Servidor) {
			docEm(s, clickup.PaiTarefa, "t1a")
			s.Privar(clickup.TipoTarefa, "t1")
		}, "privado 7001 0"},
	} {
		t.Run(nome, func(t *testing.T) {
			srv := clickupteste.Novo(t)
			it, nova, p := fasesDeDocs(t, srv)
			c.preparar(srv)
			e := nova()
			rodarFase(t, e, faseDocs, importarDocs)
			if bs := it.docsBloqueados(t); !slices.Contains(bs, "d1-100 "+c.bloqueio) {
				t.Fatalf("bloqueios de Doc = %q, quer d1-100 %s", bs, c.bloqueio)
			}
			if len(e.relatorio.Falhas) != 0 || e.relatorio.impede {
				t.Errorf("o Doc de fora virou falha (%+v) ou segurou o marco (%v)", e.relatorio.Falhas, e.relatorio.impede)
			}
			if it.t.pedidos("/docs/d1-100/pages") != 0 {
				t.Error("leu as páginas do Doc que não entra")
			}
			it.semNome(t, "Petição inicial")
			if slices.ContainsFunc(p.memorias, func(m MemoriaDaPasta) bool { return strings.Contains(m.Nome, "Petição inicial") }) {
				t.Error("o Doc que não entra foi à memória do Caco")
			}
		})
	}
}

// O Doc que já estava no NM e cujo lugar ficou privado não é atualizado.
func TestDocDeLugarQueFicouPrivadoNaoAtualiza(t *testing.T) {
	srv := clickupteste.Novo(t)
	it, nova, _ := fasesDeDocs(t, srv)
	rodarFase(t, nova(), faseDocs, importarDocs)
	midias := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`)
	srv.Trocar("doc_pages_d1-100.json", `"name": "Fatos"`, `"name": "Segredo"`)
	srv.Trocar("doc_pages_d1-100.json", `"date_updated": 1762434000000`, `"date_updated": 4102444800000`)
	srv.Privar(clickup.TipoLista, clickupteste.ListaID)
	rodarFase(t, nova(), faseDocs, importarDocs)
	if bs := it.docsBloqueados(t); !slices.Equal(bs, []string{"d1-100 ficou_privado 7001 0", "d3-300 ficou_privado 7001 0"}) {
		t.Fatalf("bloqueios de Doc = %q", bs)
	}
	if n := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`); n != midias {
		t.Fatalf("mídias = %d, quer as mesmas %d", n, midias)
	}
	it.semNome(t, "Segredo")
}

// Com espaço escolhido, o Doc de outro espaço ou solto no workspace é ignorado: nem falha, nem bloqueio, nem contagem.
func TestDocForaDoEspacoEscolhidoEIgnorado(t *testing.T) {
	srv := clickupteste.Novo(t)
	it, nova, _ := fasesDeDocs(t, srv)
	docEm(srv, clickup.PaiWorkspace, clickupteste.WorkspaceID)
	srv.Privar(clickup.TipoLista, clickupteste.ListaID) // o de outro espaço não vira bloqueio nem quando é privado
	e := nova()
	e.espacoIDs = []string{clickupteste.EspacoDois}
	rodarFase(t, e, faseDocs, importarDocs)
	if r := e.relatorio; len(r.Falhas) != 0 || r.Vinculos != nil || len(r.Contagens) != 0 || len(it.docsBloqueados(t)) != 0 {
		t.Fatalf("relatório %+v e bloqueios %q, quer tudo vazio", r, it.docsBloqueados(t))
	}
	if it.t.pedidos("/pages") != 0 || it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`) != 0 {
		t.Fatal("leu ou guardou Doc de fora do espaço escolhido")
	}
}

// O Doc solto no workspace não diz se é privado: não é lido nem guardado, conta como sem cliente e fica pendente, com o link e
// sem o nome (spec 102, cenário 18).
func TestDocSoltoFicaPendente(t *testing.T) {
	for _, tipo := range []int{clickup.PaiTudo, clickup.PaiWorkspace, 99} {
		srv := clickupteste.Novo(t)
		it, nova, p := fasesDeDocs(t, srv)
		docEm(srv, tipo, clickupteste.WorkspaceID)
		e := nova()
		rodarFase(t, e, faseDocs, importarDocs)
		if v := e.relatorio.Vinculos; v.DocsSemCliente != 2 || len(v.DocsSemPasta) != 1 || v.DocsNaPasta != 1 || len(e.relatorio.Falhas) != 0 {
			t.Fatalf("pai %d: vínculos %+v e falhas %+v; quer 2 sem cliente (ele e o do espaço) e 1 na pasta", tipo, v, e.relatorio.Falhas)
		}
		if bs := it.docsBloqueados(t); !slices.Equal(bs, []string{"d1-100 nao_verificado  0"}) || e.relatorio.impede {
			t.Fatalf("pai %d: bloqueios de Doc %q, quer só o solto, sem segurar o marco (%v)", tipo, bs, e.relatorio.impede)
		}
		if it.t.pedidos("/docs/d1-100/pages") != 0 || len(p.memorias) != 2 {
			t.Fatalf("pai %d: o Doc solto foi lido ou foi à memória (%d)", tipo, len(p.memorias))
		}
		it.semNome(t, "Petição inicial")
	}
}

// O Doc guardado sem cliente vai à pasta na rodada seguinte à que o lugar dele ganha um (spec 100, item 8), e a página sem
// texto não vira arquivo.
func TestDocGanhaClienteDepois(t *testing.T) {
	srv := clickupteste.Novo(t)
	it, nova, p := fasesDeDocs(t, srv)
	srv.Trocar("doc_pages_d1-100.json", `"content": "- Contrato\n- Recibos\n"`, `"content": " \n"`)
	it.executar(t, `UPDATE tarefas SET cliente_id = NULL WHERE tenant_id = $1`)
	e := nova()
	rodarFase(t, e, faseDocs, importarDocs)
	if v := e.relatorio.Vinculos; v.DocsSemCliente != 3 || len(p.anexos) != 0 || len(p.memorias) != 3 {
		t.Fatalf("vínculos %+v, pasta %+v e %d memórias; quer 3 sem cliente e as 3 páginas com texto", v, p.anexos, len(p.memorias))
	}
	it.executar(t, `UPDATE tarefas SET cliente_id = $2 WHERE tenant_id = $1`, it.e.cliente)
	e = nova()
	e.marco = time.Now() // rodada comum: o "Reler tudo" manda todas de novo à memória
	rodarFase(t, e, faseDocs, importarDocs)
	if v := e.relatorio.Vinculos; v.DocsNaPasta != 2 || v.DocsSemCliente != 1 || len(p.anexos[it.e.cliente]) != 2 || len(p.memorias) != 3 {
		t.Fatalf("vínculos %+v, pasta %+v e %d memórias; quer 2 Docs na pasta, sem repetir a memória", v, p.anexos, len(p.memorias))
	}
	if c := e.relatorio.Contagens; len(c) != 0 {
		t.Fatalf("contagens = %+v, quer nenhuma: nada mudou no ClickUp", c)
	}
}

// conferirDocsNaPasta exige as 4 páginas guardadas uma vez só, com as 3 da lista na pasta do cliente.
func conferirDocsNaPasta(t *testing.T, it *importacaoTeste, p *pastaFalsaDocs, r relatorioImportacao) {
	t.Helper()
	if v := r.Vinculos; v.DocsNaPasta != 2 || v.DocsSemCliente != 1 || v.DocsRetidos != 0 {
		t.Errorf("vínculos %+v, quer 2 Docs na pasta e 1 sem cliente", v)
	}
	naPasta := slices.DeleteFunc(slices.Clone(p.anexos[it.e.cliente]), func(a AnexoDaPasta) bool { return !strings.HasSuffix(a.Nome, ".md") })
	if n := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1 AND nome_arquivo LIKE '%.md'`); n != 4 || len(naPasta) != 3 {
		t.Errorf("%d páginas guardadas e %+v na pasta; quer 4 e 3", n, naPasta)
	}
}

// O job inteiro: o espaço nasce fechado no NM e os Docs só contam como retidos. Aberto pelo gestor, a rodada incremental
// os leva à pasta, mesmo caindo no meio, e a seguinte não repete nada.
func TestDocsRetidosVaoQuandoOEspacoAbre(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("spaces_9001.json", `"private":true`, `"private":false`)
	p := &pastaFalsaDocs{anexos: map[pgtype.UUID][]AnexoDaPasta{}, autorizar: true}
	it.w.ComPasta(p)
	doDoc := `SELECT count(*) FROM importacoes_mapa WHERE tenant_id = $1 AND tipo IN ('doc', 'pagina_doc')`
	l, r := it.rodarAteOFim(t)
	if r.Vinculos.DocsRetidos != 3 || len(p.anexos) != 0 || it.contar(t, doDoc) != 0 || !l.SincronizadaAte.Valid {
		t.Fatalf("espaço fechado: vínculos %+v e pasta %+v; quer 3 retidos e nada guardado", r.Vinculos, p.anexos)
	}
	it.executar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1`)
	it.executar(t, `UPDATE tarefas SET cliente_id = $2 WHERE tenant_id = $1 AND chave_origem = 't1'`, it.e.cliente)
	it.retomar(t)
	it.rodarPrevia(t)
	it.confirmar(t)
	p.falhas = 1
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("a pasta fora do ar devia devolver erro para o River tentar de novo")
	}
	if it.contar(t, `SELECT count(*) FROM importacoes WHERE tenant_id = $1 AND cursor->>'fase' = 'docs'
		AND jsonb_array_length(cursor->'lugares') = 2 AND cursor->'nomes' ? '7001'`) != 1 {
		t.Fatal("o cursor devia parar na fase docs, com os lugares e os nomes desta rodada")
	}
	_, r = it.rodarAteOFim(t)
	conferirDocsNaPasta(t, it, p, r)
	if d, g := r.Contagens[tipoMapaDoc], r.Contagens[tipoMapaPaginaDoc]; d == nil || g == nil || d.Importados != 3 || g.Importados != 4 {
		t.Errorf("contagens de Doc = %+v e de página = %+v, quer 3 e 4 importados", d, g)
	}
	it.deNovo(t)
	_, r = it.estado(t)
	conferirDocsNaPasta(t, it, p, r)
}

// O Doc que pende de uma tarefa e o que pende de uma pasta também vão à pasta do cliente do lugar deles.
func TestDocDeTarefaEDePastaVaoAoCliente(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("spaces_9001.json", `"private":true`, `"private":false`)
	docEm(it.s, clickup.PaiTarefa, "t2")
	it.s.Trocar("docs_9001_c2.json", `{"id": "7001", "type": 4}`, `{"id": "8001", "type": 5}`)
	p := &pastaFalsaDocs{anexos: map[pgtype.UUID][]AnexoDaPasta{}, autorizar: true}
	it.w.ComPasta(p)
	it.rodarAteOFim(t)
	it.executar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1`)
	it.executar(t, `UPDATE tarefas SET cliente_id = $2 WHERE tenant_id = $1 AND chave_origem = 't2'`, it.e.cliente)
	it.deNovo(t)
	if _, r := it.estado(t); r.Vinculos.DocsNaPasta != 3 || r.Vinculos.DocsSemCliente != 0 || len(it.docsBloqueados(t)) != 0 {
		t.Fatalf("vínculos %+v, bloqueios %q e falhas %+v; quer os 3 Docs na pasta", r.Vinculos, it.docsBloqueados(t), r.Falhas)
	}
}
