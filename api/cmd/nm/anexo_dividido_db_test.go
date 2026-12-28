package main

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// O anexo ligado à pasta (spec 100) divide a mídia com a tarefa: apagar de um lado funciona e deixa o arquivo para o
// outro; apagado dos dois, a linha e o arquivo saem.
func TestApagarAnexoDivididoEntreTarefaEPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	midias, err := midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: make([]byte, 32), URLPublica: "http://localhost"})
	if err != nil {
		t.Fatal(err)
	}
	id := func(sql string, args ...any) (id pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	tenant := id(`INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
	quem := sessao.Identidade{TenantID: tenant, Papel: sessao.Admin,
		UsuarioID: id(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@teste.br', 'u', 'admin', 'x') RETURNING id`, tenant)}
	cliente := id(`INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Ana') RETURNING id`, tenant)
	pasta := pastaDoCliente{pool: pool, midias: midias}
	for _, tarefaPrimeiro := range []bool{true, false} {
		x := tarefa.AnexoDaPasta{Nome: "rg.txt"}
		if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) (err error) {
			x.MidiaID, err = midias.GuardarAvulsa(t.Context(), tx, tenant, []byte("documento"), "text/plain", x.Nome)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		naTarefa := id(`WITH t AS (INSERT INTO tarefas (tenant_id, descricao, origem) VALUES ($1, 'T', 'pessoa') RETURNING id)
			INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, id, $2, 'rg.txt' FROM t RETURNING id`, tenant, x.MidiaID)
		if n, err := pasta.AnexarNaPasta(t.Context(), tenant, cliente, tarefa.AutorPasta{UsuarioID: quem.UsuarioID}, []tarefa.AnexoDaPasta{x}); err != nil || n != 1 {
			t.Fatalf("anexou %d: %v", n, err)
		}
		naPasta := id(`SELECT id FROM anexos_cliente WHERE tenant_id = $1 AND midia_id = $2`, tenant, x.MidiaID)
		apagar := []func() error{
			func() error { return tarefa.ApagarAnexo(t.Context(), pool, midias, quem, naTarefa) },
			func() error { return controladoria.ApagarAnexo(t.Context(), pool, midias, tenant, naPasta) },
		}
		if !tarefaPrimeiro {
			apagar[0], apagar[1] = apagar[1], apagar[0]
		}
		if err := apagar[0](); err != nil {
			t.Fatalf("tarefa primeiro = %v, apagar do primeiro lado: %v", tarefaPrimeiro, err)
		}
		if dados, err := midias.Ler(tenant, x.MidiaID, 1<<20); err != nil || string(dados) != "documento" {
			t.Errorf("tarefa primeiro = %v: o outro lado perdeu o arquivo: %q %v", tarefaPrimeiro, dados, err)
		}
		if err := apagar[1](); err != nil {
			t.Fatalf("tarefa primeiro = %v, apagar do segundo lado: %v", tarefaPrimeiro, err)
		}
		if _, err := midias.Ler(tenant, x.MidiaID, 1<<20); err == nil {
			t.Errorf("tarefa primeiro = %v: o arquivo ficou no disco sem dono", tarefaPrimeiro)
		}
	}
	var sobrou int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM midias WHERE tenant_id = $1`, tenant).Scan(&sobrou); err != nil || sobrou != 0 {
		t.Errorf("sobraram %d mídias sem dono: %v", sobrou, err)
	}
}
