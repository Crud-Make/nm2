package agente

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 084: se a gravação do que o documento trouxe falha, ele não fica marcado como lido e a leitura seguinte lança o
// prazo, uma vez só, com vencimento no próprio dia em Brasília.
func TestDocumentoDoCaco_FalhaNaGravacaoNaoPerdeOPrazo(t *testing.T) {
	pool := testebanco.Pool(t)
	id := func(sql string, args ...any) (id pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	tenant := id(`INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
	admin := id(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@t.br', 'u', 'admin', 'x') RETURNING id`, tenant)
	cliente := id(`INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Ana') RETURNING id`, tenant)
	leitura := iateste.Chamadas(
		ia.Chamada{ID: "1", Nome: "criar_tarefa", Entrada: json.RawMessage(`{"titulo":"Contestação","prazo":"2027-01-20"}`)},
		ia.Chamada{ID: "2", Nome: "registrar_pendencia", Entrada: json.RawMessage(`{"titulo":"Conferir a data da audiência"}`)})
	w := &caco.Documentos{Modelo: iateste.Novo(leitura, leitura, leitura), Portas: caco.Portas{
		Registrar: CacoRegistrar(pool), Executar: CacoExecutar(pool),
		Avisar:        func(context.Context, caco.Alvo, pgtype.UUID, string) error { return nil },
		TetoEstourado: func(context.Context, pgtype.UUID) bool { return false },
		SomarGasto:    func(context.Context, pgtype.UUID, float64) {},
		TetoNivel:     func(context.Context, pgtype.UUID) (int16, error) { return 3, nil },
	}}
	d := caco.Documento{Alvo: caco.Alvo{Tenant: tenant, Responsavel: admin}, Cliente: cliente, Processo: id(`SELECT uuidv7()`),
		Hash: "0123456789abcdef0123456789abcdef", Nome: "intimacao.pdf", Texto: "Intimação"}
	contar := func(quando string, acoes, tarefas int) {
		t.Helper()
		var a, n int
		if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM caco_acoes WHERE tenant_id = $1),
			(SELECT count(*) FROM tarefas WHERE tenant_id = $1)`, tenant).Scan(&a, &n); err != nil {
			t.Fatal(err)
		}
		if a != acoes || n != tarefas {
			t.Fatalf("%s: %d ações e %d tarefas; quer %d e %d", quando, a, n, acoes, tarefas)
		}
	}

	if err := w.Ler(t.Context(), d); err == nil { // o processo ainda não existe: a tarefa não grava
		t.Error("a leitura que não gravou terminou sem erro")
	}
	contar("gravação falhou", 0, 0)
	id(`INSERT INTO processos (tenant_id, id, numero_cnj) VALUES ($1, $2, '50012345620264047000') RETURNING id`, tenant, d.Processo)
	for range 2 {
		if err := w.Ler(t.Context(), d); err != nil {
			t.Fatal(err)
		}
		contar("depois que voltou", 3, 1) // a marca do documento, a tarefa e a pendência
	}
	var prazo string
	if err := pool.QueryRow(t.Context(), `SELECT to_char(prazo AT TIME ZONE 'America/Sao_Paulo', 'YYYY-MM-DD HH24:MI') FROM tarefas
		WHERE tenant_id = $1`, tenant).Scan(&prazo); err != nil || prazo != "2027-01-20 18:00" {
		t.Errorf("prazo da tarefa = %q, %v; quer o fim do expediente de 20/01/2027 em Brasília", prazo, err)
	}
}
