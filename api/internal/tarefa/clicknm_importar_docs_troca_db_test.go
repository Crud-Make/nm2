package tarefa

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// pastaDaControladoria identifica, lê a trava, anexa e troca na pasta de verdade; as falhas e a memória continuam as do falso.
type pastaDaControladoria struct {
	*pastaFalsaDocs
	pool *pgxpool.Pool
}

func (p pastaDaControladoria) Identificar(ctx context.Context, tenant pgtype.UUID, c CandidatoPasta) (IdentificacaoPasta, error) {
	id, err := controladoria.IdentificarCliente(ctx, p.pool, tenant, controladoria.CandidatoImportado(c))
	return IdentificacaoPasta(id), err
}

func (p pastaDaControladoria) Autorizado(ctx context.Context, tenant, cliente pgtype.UUID) (bool, error) {
	return controladoria.ClienteAutorizado(ctx, p.pool, tenant, cliente)
}

func (p pastaDaControladoria) AnexarNaPasta(ctx context.Context, tenant, cliente pgtype.UUID, a AutorPasta, as []AnexoDaPasta) (int, error) {
	if _, err := p.pastaFalsaDocs.AnexarNaPasta(ctx, tenant, cliente, a, as); err != nil {
		return 0, err
	}
	ms := make([]controladoria.MidiaImportada, len(as))
	for i, x := range as {
		ms[i] = controladoria.MidiaImportada(x)
	}
	return controladoria.AnexarImportados(ctx, p.pool, tenant, cliente, controladoria.Autor{UsuarioID: a.UsuarioID}, ms)
}

func (p pastaDaControladoria) TrocarNaPasta(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, a AutorPasta, novas map[pgtype.UUID]pgtype.UUID) error {
	return controladoria.TrocarImportados(ctx, tx, tenant, cliente, controladoria.Autor{UsuarioID: a.UsuarioID}, novas)
}

// docsComPastaDeVerdade é o fasesDeDocs com a pasta da controladoria no lugar da falsa.
func docsComPastaDeVerdade(t *testing.T, srv *clickupteste.Servidor) (*importacaoTeste, func() *execucao, *pastaFalsaDocs) {
	t.Helper()
	it, nova, falsa := fasesDeDocs(t, srv)
	return it, func() *execucao {
		e := nova()
		e.pasta = pastaDaControladoria{pastaFalsaDocs: falsa, pool: it.pool}
		return e
	}, falsa
}

// Spec 100, item 12, com a pasta e a mídia de verdade: a página que muda no ClickUp atualiza o mesmo arquivo, mesmo com o
// job caindo antes de levar o Doc à pasta, e a versão velha não sobra em lugar nenhum.
func TestPaginaAlteradaAtualizaOArquivoDaPasta(t *testing.T) {
	srv := clickupteste.Novo(t)
	it, nova, falsa := docsComPastaDeVerdade(t, srv)
	midias := nova().arquivos.(*midia.Modulo)
	conferir := func(quando string, quer ...string) (ids []pgtype.UUID) {
		t.Helper()
		linhas, err := it.pool.Query(t.Context(), `SELECT nome, midia_id FROM anexos_cliente WHERE tenant_id = $1 AND cliente_id = $2 ORDER BY nome`, it.e.tenant, it.e.cliente)
		if err != nil {
			t.Fatal(err)
		}
		as, err := pgx.CollectRows(linhas, pgx.RowToStructByPos[struct {
			Nome string
			ID   pgtype.UUID
		}])
		if err != nil {
			t.Fatal(err)
		}
		var tem []string
		for _, a := range as {
			dados, err := midias.Ler(it.e.tenant, a.ID, 1<<20)
			if err != nil {
				t.Fatalf("%s: %s sem o arquivo: %v", quando, a.Nome, err)
			}
			tem, ids = append(tem, a.Nome+": "+string(dados)), append(ids, a.ID)
		}
		if !slices.Equal(tem, quer) {
			t.Fatalf("%s: a pasta tem %q, quer %q", quando, tem, quer)
		}
		vivas := it.contar(t, `SELECT count(*) FROM importacoes_mapa i JOIN midias m ON m.id = i.id_interno WHERE i.tenant_id = $1 AND i.tipo IN ('doc', 'pagina_doc')`)
		if n := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`); n != 4 || vivas != 7 {
			t.Fatalf("%s: %d mídias e %d pares do mapa com mídia; quer 4 e os 7 (3 Docs e 4 páginas)", quando, n, vivas)
		}
		return ids
	}
	const acordo, provas = "Acordo antigo · Termos.md: Acordo de 2025.\n", "- Contrato\n- Recibos\n"
	rodarFase(t, nova(), faseDocs, importarDocs)
	antes := conferir("primeira rodada", acordo, "Petição inicial · Fatos.md: # Fatos\n\nO cliente relata o atraso.\n", "Petição inicial · Provas.md: "+provas)

	it.executar(t, `UPDATE anexos_cliente SET nome = 'Relato do cliente.md' WHERE tenant_id = $1 AND nome LIKE '%Fatos.md'`)
	srv.Trocar("doc_pages_d1-100.json", `O cliente relata o atraso.`, `O cliente relata a multa.`)
	srv.Trocar("doc_pages_d1-100.json", `"date_updated": 1762434000000`, `"date_updated": 4102444800000`)
	falsa.falhas = 1
	e := nova()
	e.cursor = cursorImportacao{Fase: faseDocs}
	if _, err := importarDocs(t.Context(), e); err == nil {
		t.Fatal("a pasta fora do ar devia parar o Doc depois de guardar as páginas")
	}
	mudada := []string{acordo, "Petição inicial · Provas.md: " + provas, "Relato do cliente.md: # Fatos\n\nO cliente relata a multa.\n"}
	conferir("caiu antes de levar à pasta", mudada...)
	if _, err := midias.Ler(it.e.tenant, antes[1], 1<<20); err == nil {
		t.Error("o arquivo da versão velha ficou no disco")
	}
	rodarFase(t, nova(), faseDocs, importarDocs)
	conferir("retomada", mudada...)

	srv.Trocar("doc_pages_d1-100.json", `# Fatos\n\nO cliente relata a multa.\n`, `- Contrato\n- Recibos\n`)
	rodarFase(t, nova(), faseDocs, importarDocs)
	conferir("página com o mesmo texto de outra", acordo, "Petição inicial · Provas.md: "+provas, "Relato do cliente.md: "+provas)
}

// O arquivo da pasta antiga fica como estava: a versão nova do Doc vai só à pasta do cliente que ele tem agora, se tiver um.
func TestDocQueMudouDeClienteNaoMexeNaPastaAntiga(t *testing.T) {
	for caso, c := range map[string]struct {
		mudar    string
		arquivos int
	}{
		"passou a outro cliente": {`WITH c AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Outro Cliente') RETURNING id)
			UPDATE tarefas SET cliente_id = c.id FROM c WHERE tenant_id = $1 AND cliente_id IS NOT NULL`, 2},
		"ficou sem cliente": {`UPDATE tarefas SET cliente_id = NULL WHERE tenant_id = $1`, 1},
	} {
		t.Run(caso, func(t *testing.T) {
			srv := clickupteste.Novo(t)
			it, nova, _ := docsComPastaDeVerdade(t, srv)
			rodarFase(t, nova(), faseDocs, importarDocs)
			it.executar(t, c.mudar)
			srv.Trocar("doc_pages_d1-100.json", `O cliente relata o atraso.`, `O outro cliente relata a multa.`)
			srv.Trocar("doc_pages_d1-100.json", `"date_updated": 1762434000000`, `"date_updated": 4102444800000`)
			rodarFase(t, nova(), faseDocs, importarDocs)
			if n := it.contar(t, `SELECT count(*) FROM anexos_cliente a JOIN clientes c ON c.tenant_id = a.tenant_id AND c.id = a.cliente_id
				WHERE a.tenant_id = $1 AND a.nome LIKE '%Fatos.md' AND a.versao = 1 AND (c.nome = 'Outro Cliente') = EXISTS (SELECT 1
					FROM importacoes_mapa i WHERE i.tenant_id = a.tenant_id AND i.tipo = 'pagina_doc' AND i.id_interno = a.midia_id)`); n != c.arquivos {
				t.Fatalf("%d arquivos certos, quer %d: o velho na pasta antiga e o novo só na do outro cliente", n, c.arquivos)
			}
		})
	}
}

// O arquivo que a pessoa apagou da pasta não trava a fase quando a página muda no ClickUp.
func TestPaginaApagadaNoNMNaoTravaOsDocs(t *testing.T) {
	srv := clickupteste.Novo(t)
	it, nova, _ := docsComPastaDeVerdade(t, srv)
	rodarFase(t, nova(), faseDocs, importarDocs)
	var anexo pgtype.UUID
	if err := it.pool.QueryRow(t.Context(), `SELECT id FROM anexos_cliente WHERE tenant_id = $1 AND nome LIKE '%Fatos.md'`, it.e.tenant).Scan(&anexo); err != nil {
		t.Fatal(err)
	}
	if err := controladoria.ApagarAnexo(t.Context(), it.pool, nova().arquivos, it.e.tenant, anexo); err != nil {
		t.Fatal(err)
	}
	srv.Trocar("doc_pages_d1-100.json", `"date_updated": 1762434000000`, `"date_updated": 4102444800000`)
	rodarFase(t, nova(), faseDocs, importarDocs)
	if n := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`); n != 4 {
		t.Fatalf("%d mídias, quer 4 com a versão nova da página apagada", n)
	}
}
