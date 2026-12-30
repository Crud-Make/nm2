package tarefa

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// pastaFalsaDocs é a porta da controladoria nos testes da fase de Docs: anota o que foi para cada pasta e para a memória.
type pastaFalsaDocs struct {
	mu        sync.Mutex
	anexos    map[pgtype.UUID][]AnexoDaPasta
	memorias  []MemoriaDaPasta
	autorizar bool
	// travados são os clientes com o processamento travado; erroNaTrava é a resposta de Autorizado quando a leitura falha.
	travados    map[pgtype.UUID]bool
	erroNaTrava error
	// falhas é quantas vezes AnexarNaPasta ainda responde com erro a uma página de Doc.
	falhas int
}

func (p *pastaFalsaDocs) Identificar(context.Context, pgtype.UUID, CandidatoPasta) (IdentificacaoPasta, error) {
	return IdentificacaoPasta{}, nil
}

func (p *pastaFalsaDocs) CriarPastaImportada(context.Context, pgtype.UUID, AutorPasta, string) (pgtype.UUID, string, error) {
	return pgtype.UUID{}, "", nil
}

func (p *pastaFalsaDocs) AnexarNaPasta(_ context.Context, _, cliente pgtype.UUID, _ AutorPasta, as []AnexoDaPasta) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.falhas > 0 && len(as) > 0 && strings.HasSuffix(as[0].Nome, ".md") {
		p.falhas--
		return 0, errors.New("pasta fora do ar")
	}
	novos := 0
	for _, a := range as {
		if !slices.Contains(p.anexos[cliente], a) { // como na pasta de verdade, a mesma mídia não entra de novo
			p.anexos[cliente] = append(p.anexos[cliente], a)
			novos++
		}
	}
	return novos, nil
}

// TrocarNaPasta de verdade é a da pastaDaControladoria.
func (p *pastaFalsaDocs) TrocarNaPasta(context.Context, pgx.Tx, pgtype.UUID, pgtype.UUID, AutorPasta, map[pgtype.UUID]pgtype.UUID) error {
	return nil
}

func (p *pastaFalsaDocs) Autorizado(_ context.Context, _, cliente pgtype.UUID) (bool, error) {
	return p.autorizar && !p.travados[cliente], p.erroNaTrava
}

func (p *pastaFalsaDocs) Memorizar(_ context.Context, _ pgtype.UUID, _ AutorPasta, m MemoriaDaPasta) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.memorias = append(p.memorias, m)
	return nil
}

// cenarioDocs liga uma tarefa da lista 9101 (mapeada) ao cliente do escritório e prepara a execução com a porta falsa.
func cenarioDocs(t *testing.T, pool *pgxpool.Pool, srv *clickupteste.Servidor) (cenarioImportacao, *execucao, *pastaFalsaDocs) {
	t.Helper()
	c := novoCenarioImportacao(t, pool, srv)
	c.mapa(t, pool, tipoMapaEspaco, map[string]pgtype.UUID{"7001": c.espaco})
	r := criar(t, db.New(pool), c.escritorio, db.CriarTarefaParams{ClienteID: c.cliente})
	if _, err := pool.Exec(t.Context(), `UPDATE tarefas SET lista_id = $3 WHERE tenant_id = $1 AND id = $2`,
		c.tenant, r.ID, c.lista); err != nil {
		t.Fatal(err)
	}
	p := &pastaFalsaDocs{anexos: map[pgtype.UUID][]AnexoDaPasta{}, autorizar: true}
	e := c.execucao(pool)
	e.pasta = p
	return c, e, p
}

func contarMapa(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, tipo string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = $2`,
		tenant, tipo).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// conferirDocSemPasta exige só o Doc do espaço na lista, com o link do ClickUp e o nome sem a senha (spec 102, cenário 18).
func conferirDocSemPasta(t *testing.T, r *relatorioImportacao) {
	t.Helper()
	ds := r.Vinculos.DocsSemPasta
	if len(ds) != 1 || ds[0].URL != "https://app.clickup.com/9001/v/dc/d2-200" || !strings.HasPrefix(ds[0].Nome, "Manual do escritório") ||
		strings.Contains(ds[0].Nome, senhaFicticia) {
		t.Errorf("docsSemPasta = %+v, quer só o Doc do espaço, com o link e sem a senha", ds)
	}
}

// Página de Doc de lista ligada a um cliente vai à pasta dele; o Doc do espaço conta como sem cliente; rodar de novo
// não duplica nada (mapa, mídias nem pasta).
func TestImportarDocsPastaSemClienteERepeticao(t *testing.T) {
	pool := testebanco.Pool(t)
	srv := clickupteste.Novo(t)
	srv.Trocar("docs_9001_c2.json", `"name": "Manual do escritório"`, `"name": "Manual do escritório senha: `+senhaFicticia+`"`)
	c, e, p := cenarioDocs(t, pool, srv)
	rodarFase(t, e, faseDocs, importarDocs)
	conferirDocSemPasta(t, e.relatorio)

	naPasta := p.anexos[c.cliente]
	if len(naPasta) != 3 || naPasta[0].Nome != "Petição inicial · Fatos.md" || naPasta[1].Nome != "Petição inicial · Provas.md" {
		t.Fatalf("pasta do cliente = %+v, quer as duas páginas do Doc da lista e a do arquivado", naPasta)
	}
	if len(p.anexos) != 1 {
		t.Fatalf("pastas tocadas = %d, quer só a do cliente", len(p.anexos))
	}
	if len(p.memorias) != 0 {
		t.Fatal("memória do Caco recebeu página sem indexar_no_caco")
	}
	if got := e.relatorio.Vinculos.DocsNaPasta; got != 2 {
		t.Errorf("docsNaPasta = %d, quer 2", got)
	}
	if got := e.relatorio.Vinculos.DocsSemCliente; got != 1 {
		t.Errorf("docsSemCliente = %d, quer 1", got)
	}
	if n := contarMapa(t, pool, c.tenant, tipoMapaPaginaDoc); n != 4 {
		t.Fatalf("páginas no mapa = %d, quer 4", n)
	}
	var mime string
	if err := pool.QueryRow(t.Context(), `SELECT m.mime FROM importacoes_mapa i JOIN midias m ON m.id = i.id_interno
		WHERE i.tenant_id = $1 AND i.tipo = 'pagina_doc' AND i.id_externo = $2`, c.tenant, clickupteste.PaginaDaLista).Scan(&mime); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(mime, "text/plain") {
		t.Errorf("mime da página = %q", mime)
	}

	e2 := c.execucao(pool)
	e2.pasta = p
	rodarFase(t, e2, faseDocs, importarDocs)
	conferirDocSemPasta(t, e2.relatorio)
	if n := contarMapa(t, pool, c.tenant, tipoMapaPaginaDoc); n != 4 {
		t.Fatalf("páginas no mapa depois de repetir = %d, quer 4", n)
	}
	if n := contarMapa(t, pool, c.tenant, tipoMapaDoc); n != 3 {
		t.Fatalf("docs no mapa = %d, quer 3", n)
	}
	if len(p.anexos[c.cliente]) != 3 {
		t.Fatalf("pasta depois de repetir = %d anexos, quer 3", len(p.anexos[c.cliente]))
	}
}

func TestDocsSemPastaAlemDoTetoSoContam(t *testing.T) {
	r := novoRelatorio()
	for range maxListaRelatorio + 1 {
		r.docSemPasta("Doc", "https://app.clickup.com/9001/v/dc/d1")
	}
	if v := r.Vinculos; len(v.DocsSemPasta) != maxListaRelatorio || v.DocsSemCliente != maxListaRelatorio+1 {
		t.Fatalf("%d na lista e %d contados, quer %d e mais um", len(v.DocsSemPasta), v.DocsSemCliente, maxListaRelatorio)
	}
}

// Com indexar_no_caco a página vai à memória: a do cliente com o cliente, a do espaço como material interno.
func TestImportarDocsIndexaNoCaco(t *testing.T) {
	pool := testebanco.Pool(t)
	c, e, p := cenarioDocs(t, pool, clickupteste.Novo(t))
	e.indexar = true
	rodarFase(t, e, faseDocs, importarDocs)
	if len(p.memorias) != 4 {
		t.Fatalf("memórias = %d, quer 4", len(p.memorias))
	}
	if p.memorias[0].ClienteID != c.cliente || p.memorias[2].ClienteID.Valid {
		t.Errorf("memórias = %+v", p.memorias)
	}
}

// Sem a API v3 de Docs no plano, a fase registra a falha doc e termina sem erro.
func TestImportarDocsSemAPI(t *testing.T) {
	pool := testebanco.Pool(t)
	srv := clickupteste.Novo(t)
	srv.SemDocs()
	_, e, p := cenarioDocs(t, pool, srv)
	rodarFase(t, e, faseDocs, importarDocs)
	if len(e.relatorio.Falhas) != 1 || e.relatorio.Falhas[0].Tipo != tipoMapaDoc {
		t.Fatalf("falhas = %+v, quer uma de doc", e.relatorio.Falhas)
	}
	if len(p.anexos) != 0 {
		t.Fatal("pasta recebeu anexo sem a API")
	}
}

// O Doc arquivado no ClickUp entra pela segunda busca (archived=true), com a página arquivada, e vai à pasta do
// cliente da lista; rodar de novo não o duplica.
func TestImportarDocsArquivado(t *testing.T) {
	pool := testebanco.Pool(t)
	c, e, p := cenarioDocs(t, pool, clickupteste.Novo(t))
	rodarFase(t, e, faseDocs, importarDocs)
	if !e.cursor.Arquivados {
		t.Fatal("a fase acabou sem passar pela busca dos arquivados")
	}
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM importacoes_mapa WHERE tenant_id = $1
		AND ((tipo = 'doc' AND id_externo = $2) OR (tipo = 'pagina_doc' AND id_externo = $3))`,
		c.tenant, clickupteste.DocArquivado, clickupteste.PaginaArquivada).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("doc e página arquivados no mapa = %d, quer 2", n)
	}
	naPasta := p.anexos[c.cliente]
	if naPasta[len(naPasta)-1].Nome != "Acordo antigo · Termos.md" {
		t.Fatalf("pasta = %+v, quer a página do Doc arquivado por último", naPasta)
	}
	e2 := c.execucao(pool)
	e2.pasta = p
	rodarFase(t, e2, faseDocs, importarDocs)
	if len(p.anexos[c.cliente]) != len(naPasta) {
		t.Fatalf("repetir pôs %d anexos na pasta, quer %d", len(p.anexos[c.cliente]), len(naPasta))
	}
}
