package controladoria

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 100, itens 1 a 5 e 19, contra o Postgres.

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
