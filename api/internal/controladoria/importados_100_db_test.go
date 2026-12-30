package controladoria

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 100, itens 1 a 5, 12 e 19, contra o Postgres.

func pasta100(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, nome, cpf string, autorizado bool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome, cpf_cnpj, processamento_autorizado)
		VALUES ($1, $2, nullif($3, ''), $4) RETURNING id`, tenant, nome, cpf, autorizado).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func midia100(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, hash string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `INSERT INTO midias (tenant_id, mime, tamanho, sha256, estado, nome_arquivo)
		VALUES ($1, 'application/pdf', 1, $2, 'disponivel', 'contrato.pdf') RETURNING id`, tenant, hash).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func identificar100(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, c CandidatoImportado) Identificacao {
	t.Helper()
	r, err := IdentificarCliente(t.Context(), pool, tenant, c)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestImportados100_Identificar(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, outro := novoTenant(t, pool), novoTenant(t, pool)
	ana := pasta100(t, pool, tenant, "Ana Maria Souza", "529.982.247-25", true)
	bia := pasta100(t, pool, tenant, "Beatriz Lima", "", true)
	pasta100(t, pool, tenant, "José da Silva", "", true)
	pasta100(t, pool, tenant, "Jose  da SILVA", "", true)
	pasta100(t, pool, tenant, "Carla Nunes", "", false)
	pasta100(t, pool, outro, "Davi Rocha", "", true)

	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "Revisão", Textos: []string{"CPF 52998224725 no contrato"}}); r.ClienteID != ana || r.Regra != "documento" {
		t.Fatalf("CPF válido não ligou: %+v", r)
	}
	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "Revisão 529.982.247-26"}); r.ClienteID.Valid || r.Motivo != "nenhum cliente" {
		t.Fatalf("CPF com dígito errado ligou: %+v", r)
	}
	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "josé da silva"}); r.ClienteID.Valid || r.Candidatos != 2 || r.Motivo != "2 clientes com o mesmo nome" {
		t.Fatalf("homônimo ligou: %+v", r)
	}
	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "Beatriz Lima", Textos: []string{"529.982.247-25"}}); r.ClienteID.Valid || r.Motivo != "documento e nome apontam clientes diferentes" {
		t.Fatalf("documento e nome divergentes ligaram: %+v", r)
	}
	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "Petição", NomeLista: "BEATRIZ  LIMA"}); r.ClienteID != bia || r.Regra != "nomeLista" {
		t.Fatalf("nome da lista não ligou: %+v", r)
	}
	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "Carla Nunes"}); r.ClienteID.Valid {
		t.Fatalf("cliente sem processamento autorizado ligou: %+v", r)
	}
	if r := identificar100(t, pool, tenant, CandidatoImportado{NomeTarefa: "Davi Rocha"}); r.ClienteID.Valid {
		t.Fatalf("ligou a pasta de outro escritório: %+v", r)
	}
}

// Item 19: o cliente travado é procurado e nunca ligado, sozinho ou em dúvida com outro; sem travado no meio, nada muda.
func TestImportados100_ClienteTravadoNuncaLiga(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	ana := pasta100(t, pool, tenant, "Ana Maria Souza", "529.982.247-25", true)
	pasta100(t, pool, tenant, "Carla Nunes", "111.444.777-35", false)
	pasta100(t, pool, tenant, "José da Silva", "", true)
	pasta100(t, pool, tenant, "Jose  da SILVA", "", false)
	for range 11 {
		pasta100(t, pool, tenant, "Paulo Reis", "", true)
	}
	pasta100(t, pool, tenant, "Paulo Reis", "", false)
	arquivadas := []pgtype.UUID{pasta100(t, pool, tenant, "Rita Campos", "", true), pasta100(t, pool, tenant, "Lia Prado", "", false)}
	if _, err := pool.Exec(t.Context(), `UPDATE clientes SET arquivado_em = now() WHERE id = ANY($1)`, arquivadas); err != nil {
		t.Fatal(err)
	}
	travado := func(candidatos int) Identificacao {
		return Identificacao{Motivo: "cliente com o processamento travado", Candidatos: candidatos, Travado: true}
	}
	for nome, c := range map[string]struct {
		c    CandidatoImportado
		quer Identificacao
	}{
		"pelo nome":                         {CandidatoImportado{NomeTarefa: "carla  NUNES"}, travado(1)},
		"pelo CPF":                          {CandidatoImportado{NomeTarefa: "Revisão", Textos: []string{"CPF 11144477735"}}, travado(1)},
		"pelo nome da lista":                {CandidatoImportado{NomeTarefa: "Petição", NomeLista: "Carla Nunes"}, travado(1)},
		"homônimo de um autorizado":         {CandidatoImportado{NomeTarefa: "José da Silva"}, travado(2)},
		"homônimo de mais de dez":           {CandidatoImportado{NomeTarefa: "Paulo Reis"}, travado(10)},
		"CPF do autorizado, nome do outro":  {CandidatoImportado{NomeTarefa: "Carla Nunes", Textos: []string{"529.982.247-25"}}, travado(2)},
		"CPF do travado, nome do outro":     {CandidatoImportado{NomeTarefa: "Ana Maria Souza", Textos: []string{"111.444.777-35"}}, travado(2)},
		"CPF dos dois":                      {CandidatoImportado{NomeTarefa: "Acordo", Textos: []string{"529.982.247-25 e 111.444.777-35"}}, travado(2)},
		"arquivado e travado":               {CandidatoImportado{NomeTarefa: "Lia Prado"}, travado(1)},
		"arquivado e autorizado fica fora":  {CandidatoImportado{NomeTarefa: "Rita Campos"}, Identificacao{Motivo: "nenhum cliente"}},
		"autorizado liga como antes":        {CandidatoImportado{NomeTarefa: "Ana Maria Souza"}, Identificacao{ClienteID: ana, Regra: "nomeTarefa", Candidatos: 1}},
		"autorizado liga pelo CPF, sem par": {CandidatoImportado{NomeTarefa: "Acordo 529.982.247-25"}, Identificacao{ClienteID: ana, Regra: "documento", Candidatos: 1}},
	} {
		if r := identificar100(t, pool, tenant, c.c); r != c.quer {
			t.Errorf("%s: %+v, quer %+v", nome, r, c.quer)
		}
	}
}

func TestImportados100_AnexarNaoDuplica(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	ana := pasta100(t, pool, tenant, "Ana Maria Souza", "", true)
	travada := pasta100(t, pool, tenant, "Carla Nunes", "", false)
	m1, m2, m3 := midia100(t, pool, tenant, "h1"), midia100(t, pool, tenant, "h1"), midia100(t, pool, tenant, "h2")
	midias := []MidiaImportada{{m1, "Procuração.pdf"}, {m2, "Procuração cópia.pdf"}, {m3, ""}}

	if n, err := AnexarImportados(t.Context(), pool, tenant, travada, Autor{}, midias); err != nil || n != 0 {
		t.Fatalf("pasta sem autorização recebeu %d, %v", n, err)
	}
	if n, err := AnexarImportados(t.Context(), pool, tenant, ana, Autor{}, midias); err != nil || n != 2 {
		t.Fatalf("primeira rodada: %d, %v", n, err)
	}
	if n, err := AnexarImportados(t.Context(), pool, tenant, ana, Autor{}, midias); err != nil || n != 0 {
		t.Fatalf("segunda rodada duplicou: %d, %v", n, err)
	}
	var linhas, hist int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FILTER (WHERE origem = 'importacao' AND hash_arquivo IS NOT NULL),
		(SELECT count(*) FROM clientes_historico WHERE tenant_id = $1 AND cliente_id = $2 AND acao = 'importados_vinculados')
		FROM anexos_cliente WHERE tenant_id = $1 AND cliente_id = $2`, tenant, ana).Scan(&linhas, &hist); err != nil {
		t.Fatal(err)
	}
	if linhas != 2 || hist != 1 {
		t.Fatalf("linhas %d, histórico %d", linhas, hist)
	}
}

func TestImportados100_PastaImportada(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	pasta100(t, pool, tenant, "José da Silva", "", true)
	pasta100(t, pool, tenant, "Jose da Silva", "", true)

	if id, motivo, err := CriarPastaImportada(t.Context(), pool, tenant, Autor{}, "José  da Silva"); err != nil || id.Valid || motivo == "" {
		t.Fatalf("homônimo criou pasta: %v %q %v", id, motivo, err)
	}
	if id, motivo, err := CriarPastaImportada(t.Context(), pool, tenant, Autor{}, "Fulano"); err != nil || id.Valid || motivo == "" {
		t.Fatalf("nome de uma palavra criou pasta: %v %q %v", id, motivo, err)
	}
	id, motivo, err := CriarPastaImportada(t.Context(), pool, tenant, Autor{}, "Maria Clara Dias")
	if err != nil || !id.Valid || motivo != "" {
		t.Fatalf("pasta nova não criada: %v %q %v", id, motivo, err)
	}
	if de2, _, err := CriarPastaImportada(t.Context(), pool, tenant, Autor{}, "maria clara dias"); err != nil || de2 != id {
		t.Fatalf("segunda rodada não devolveu a mesma pasta: %v %v", de2, err)
	}
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM clientes WHERE tenant_id = $1`, tenant).Scan(&n); err != nil || n != 3 {
		t.Fatalf("pastas: %d, %v", n, err)
	}
}

// Criar a pasta puxa os arquivos que citam o cliente, menos o anexo de tarefa de espaço privado (055-A1).
func TestImportados100_PastaNovaNaoPuxaAnexoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant := novoTenant(t, pool)
	anexo := func(ordem string, privado bool) pgtype.UUID {
		id := midia100(t, pool, tenant, "hash-"+ordem)
		if _, err := pool.Exec(t.Context(), `WITH n AS (UPDATE midias SET nome_arquivo = 'RG Maria Clara Dias.pdf' WHERE id = $2),
			e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'E' || $3, $4, $3) RETURNING id),
			l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'L', 'a' FROM e RETURNING id),
			t AS (INSERT INTO tarefas (tenant_id, descricao, origem, lista_id) SELECT $1, 'T', 'pessoa', id FROM l RETURNING id)
			INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, id, $2, 'RG.pdf' FROM t`, tenant, id, ordem, privado); err != nil {
			t.Fatal(err)
		}
		return id
	}
	aberto, sigilo := anexo("a", false), anexo("b", true)
	id, motivo, err := CriarPastaImportada(t.Context(), pool, tenant, Autor{}, "Maria Clara Dias")
	if err != nil || motivo != "" {
		t.Fatal(motivo, err)
	}
	var temAberto, temSigilo bool
	if err := pool.QueryRow(t.Context(), `SELECT coalesce(bool_or(midia_id = $2), false), coalesce(bool_or(midia_id = $3), false)
		FROM anexos_cliente WHERE cliente_id = $1`, id, aberto, sigilo).Scan(&temAberto, &temSigilo); err != nil {
		t.Fatal(err)
	}
	if !temAberto || temSigilo {
		t.Errorf("pasta nova: anexo aberto = %v, privado = %v; quer só o aberto", temAberto, temSigilo)
	}
}

// trocar100 roda TrocarImportados numa transação própria.
func trocar100(t *testing.T, pool *pgxpool.Pool, tenant, cliente, velha, nova pgtype.UUID) {
	t.Helper()
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return TrocarImportados(t.Context(), tx, tenant, cliente, Autor{}, map[pgtype.UUID]pgtype.UUID{velha: nova})
	}); err != nil {
		t.Fatal(err)
	}
}

// Item 12: a versão nova da página entra na linha que a pasta já tem, com o mesmo id.
func TestImportados100_TrocarNaMesmaLinha(t *testing.T) {
	pool := testebanco.Pool(t)
	for caso, c := range map[string]struct {
		preparar string // roda com o arquivo já na pasta de Ana; $1 é o escritório
		doDoc    string // o cliente do Doc nesta rodada; vazio, o Doc está sem cliente
		linha    string // nome, hash e versão depois da troca
	}{
		"conteúdo e nome":        {"", "Ana Souza", "Fatos novos.md h2 2"},
		"nome mudado no NM fica": {`UPDATE anexos_cliente SET nome = 'Relato.md' WHERE tenant_id = $1`, "Ana Souza", "Relato.md h2 2"},
		"conteúdo igual ao de outro arquivo da pasta": {`WITH m AS (INSERT INTO midias (tenant_id, mime, tamanho, sha256, estado) VALUES ($1, 'text/plain', 1, 'h2', 'disponivel') RETURNING id)
			INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, origem, hash_arquivo)
			SELECT a.tenant_id, a.cliente_id, 'igual.md', m.id, 'importacao', 'h2' FROM m, anexos_cliente a WHERE a.tenant_id = $1`, "Ana Souza", "Fatos novos.md 2"},
		"Doc que ficou sem cliente":       {"", "", "Fatos.md h1 1"},
		"Doc que passou a outro cliente":  {"", "Bia Lima", "Fatos.md h1 1"},
		"arquivo que não é da importação": {`UPDATE anexos_cliente SET origem = 'upload' WHERE tenant_id = $1`, "Ana Souza", "Fatos.md h1 1"},
	} {
		t.Run(caso, func(t *testing.T) {
			tenant := novoTenant(t, pool)
			clientes := map[string]pgtype.UUID{"Ana Souza": pasta100(t, pool, tenant, "Ana Souza", "", true), "Bia Lima": pasta100(t, pool, tenant, "Bia Lima", "", true)}
			velha, nova := midia100(t, pool, tenant, "h1"), midia100(t, pool, tenant, "h2")
			if _, err := pool.Exec(t.Context(), `UPDATE midias SET nome_arquivo = CASE id WHEN $2 THEN 'Fatos.md' ELSE 'Fatos novos.md' END WHERE tenant_id = $1`, tenant, velha); err != nil {
				t.Fatal(err)
			}
			if n, err := AnexarImportados(t.Context(), pool, tenant, clientes["Ana Souza"], Autor{}, []MidiaImportada{{velha, "Fatos.md"}}); err != nil || n != 1 {
				t.Fatalf("anexou %d: %v", n, err)
			}
			var anexo pgtype.UUID
			if err := pool.QueryRow(t.Context(), `SELECT id FROM anexos_cliente WHERE tenant_id = $1`, tenant).Scan(&anexo); err != nil {
				t.Fatal(err)
			}
			if c.preparar != "" {
				if _, err := pool.Exec(t.Context(), c.preparar, tenant); err != nil {
					t.Fatal(err)
				}
			}
			trocar100(t, pool, tenant, clientes[c.doDoc], velha, nova)

			var linha string
			var coerente bool
			if err := pool.QueryRow(t.Context(), `SELECT concat_ws(' ', nome, hash_arquivo, versao), (midia_id = $3) = (versao = 2) AND (versao - 1) =
				(SELECT count(*) FROM clientes_historico h WHERE h.tenant_id = $1 AND h.cliente_id = a.cliente_id AND h.acao = 'importados_atualizados')
				FROM anexos_cliente a WHERE tenant_id = $1 AND id = $2`, tenant, anexo, nova).Scan(&linha, &coerente); err != nil {
				t.Fatal(err)
			}
			if linha != c.linha || !coerente {
				t.Errorf("linha = %q, quer %q; mídia e histórico de acordo com a versão = %v", linha, c.linha, coerente)
			}
		})
	}
}

func TestImportados100_TrocarNaoTocaOutroEscritorio(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, outro := novoTenant(t, pool), novoTenant(t, pool)
	ana, velha := pasta100(t, pool, tenant, "Ana Souza", "", true), midia100(t, pool, tenant, "h1")
	if n, err := AnexarImportados(t.Context(), pool, tenant, ana, Autor{}, []MidiaImportada{{velha, ""}}); err != nil || n != 1 {
		t.Fatalf("anexou %d: %v", n, err)
	}
	trocar100(t, pool, outro, ana, velha, midia100(t, pool, tenant, "h2"))
	trocar100(t, pool, tenant, ana, velha, midia100(t, pool, outro, "h3"))
	var intactas int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM anexos_cliente WHERE tenant_id = $1 AND midia_id = $2 AND versao = 1`, tenant, velha).Scan(&intactas); err != nil || intactas != 1 {
		t.Fatalf("a troca passou de um escritório para outro: %d linhas intactas, %v", intactas, err)
	}
}

// Quem já abriu o arquivo recebe o conteúdo novo no mesmo endereço, e não a cópia que o navegador guardou.
func TestImportados100_QuemJaAbriuVeOConteudoNovo(t *testing.T) {
	p := novaPastaComAnexos(t)
	midias, err := midia.New(p.pool, midia.Config{Dir: p.dir, ChaveURL: make([]byte, 32), URLPublica: "http://teste.local"})
	if err != nil {
		t.Fatal(err)
	}
	tenant := p.tenant["a"]
	ana := pasta100(t, p.pool, tenant, "Ana Souza", "", true)
	guardar := func(texto string) (id pgtype.UUID) {
		t.Helper()
		if err := pgx.BeginFunc(t.Context(), p.pool, func(tx pgx.Tx) (err error) {
			id, err = midias.GuardarAvulsa(t.Context(), tx, tenant, []byte(texto), "text/plain", "Fatos.md")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	velha := guardar("texto velho")
	if n, err := AnexarImportados(t.Context(), p.pool, tenant, ana, Autor{}, []MidiaImportada{{velha, "Fatos.md"}}); err != nil || n != 1 {
		t.Fatalf("anexou %d: %v", n, err)
	}
	var anexo string
	if err := p.pool.QueryRow(t.Context(), `SELECT id::text FROM anexos_cliente WHERE tenant_id = $1`, tenant).Scan(&anexo); err != nil {
		t.Fatal(err)
	}
	abrir := func(etag string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/anexos-cliente/"+anexo+"/arquivo", nil)
		r.Header.Set("Cookie", sessao.NomeCookie+"=a")
		r.Header.Set("If-None-Match", etag)
		w := httptest.NewRecorder()
		p.h.ServeHTTP(w, r)
		return w
	}
	antes := abrir("")
	if cache := antes.Header().Get("Cache-Control"); antes.Body.String() != "texto velho" || cache != "private, no-cache" {
		t.Fatalf("%q com Cache-Control %q; quer o texto velho, a conferir a cada vez", antes.Body.String(), cache)
	}
	if w := abrir(antes.Header().Get("ETag")); w.Code != http.StatusNotModified {
		t.Errorf("sem mudança = %d, quer 304", w.Code)
	}
	trocar100(t, p.pool, tenant, ana, velha, guardar("texto novo"))
	if w := abrir(antes.Header().Get("ETag")); w.Code != http.StatusOK || w.Body.String() != "texto novo" {
		t.Errorf("depois da troca = %d %q, quer 200 com o texto novo", w.Code, w.Body.String())
	}
}
