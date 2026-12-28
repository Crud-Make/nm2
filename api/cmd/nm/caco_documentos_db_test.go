package main

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

func baseComFila(t *testing.T, pool *pgxpool.Pool, dir string) *conhecimento.Servico {
	t.Helper()
	base, err := conhecimento.New(pool, nil, dir)
	if err != nil {
		t.Fatal(err)
	}
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	base.LigarFila(fila)
	return base
}

// O arquivo do ClickUp que a importação põe na pasta não vai ao modelo pelo job que lê documentos (084) sem o
// indexarNoCaco (spec 100, item 7), nem depois de apagada a tarefa. O que o Caco guardou e a mídia de conversa seguem.
func TestDocumentosPendentes_ImportadoSoComAutorizacao(t *testing.T) {
	pool, dir := testebanco.Pool(t), t.TempDir()
	midias, err := midia.New(pool, midia.Config{Dir: dir, ChaveURL: make([]byte, 32), URLPublica: "http://localhost"})
	if err != nil {
		t.Fatal(err)
	}
	base := baseComFila(t, pool, dir)
	id := func(sql string, args ...any) (id pgtype.UUID) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	tenant := id(`INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
	admin := id(`INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@teste.br', 'u', 'admin', 'x') RETURNING id`, tenant)
	cliente := id(`INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Ana') RETURNING id`, tenant)
	mensagem := id(`WITH ct AS (INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', uuidv7()::text) RETURNING id),
		cv AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM ct RETURNING id)
		INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		SELECT $1, id, 'whatsapp', uuidv7()::text, 'entrada', 'document', '{}', 'recebida', now() FROM cv RETURNING id`, tenant)
	guardar := func(nome string, mensagem pgtype.UUID) tarefa.AnexoDaPasta {
		t.Helper()
		x := tarefa.AnexoDaPasta{Nome: nome}
		if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) (err error) {
			x.MidiaID, err = midias.Guardar(t.Context(), tx, tenant, mensagem, midia.Pronta{Dados: []byte("texto de " + nome), Mime: "text/plain", NomeArquivo: nome}, "", false)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return x
	}
	importado, conversa := guardar("importado.txt", pgtype.UUID{}), guardar("conversa.txt", mensagem)
	id(`WITH t AS (INSERT INTO tarefas (tenant_id, descricao, origem, cliente_id) VALUES ($1, 'T', 'pessoa', $2) RETURNING id)
		INSERT INTO tarefas_anexos (tenant_id, tarefa_id, midia_id, nome) SELECT $1, id, $3, 'x' FROM t RETURNING id`, tenant, cliente, importado.MidiaID)

	pasta, autor := pastaDoCliente{pool: pool, midias: midias, base: base}, tarefa.AutorPasta{UsuarioID: admin}
	if n, err := pasta.AnexarNaPasta(t.Context(), tenant, cliente, autor, []tarefa.AnexoDaPasta{importado, conversa}); err != nil || n != 2 {
		t.Fatalf("anexou %d: %v", n, err)
	}
	if _, err := controladoria.GuardarDocumento(t.Context(), pool, midias, tenant, cliente, pgtype.UUID{}, controladoria.Autor{Caco: true},
		"agente.txt", []byte("texto do agente"), "agente"); err != nil {
		t.Fatal(err)
	}
	conferir := func(quando string, quer ...string) {
		t.Helper()
		ds, err := documentosPendentes(pool, midias)(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		var nomes []string
		for _, d := range ds {
			if d.Tenant == tenant {
				nomes = append(nomes, d.Nome)
			}
		}
		slices.Sort(nomes)
		if !slices.Equal(nomes, quer) {
			t.Errorf("%s: o Caco leria %v, quer %v", quando, nomes, quer)
		}
	}
	conferir("indexarNoCaco desligado", "agente.txt", "conversa.txt")
	if _, err := pool.Exec(t.Context(), `DELETE FROM tarefas WHERE tenant_id = $1`, tenant); err != nil {
		t.Fatal(err)
	}
	conferir("tarefa apagada", "agente.txt", "conversa.txt")
	if err := pasta.Memorizar(t.Context(), tenant, autor, tarefa.MemoriaDaPasta{ClienteID: cliente, Nome: importado.Nome, MidiaID: importado.MidiaID}); err != nil {
		t.Fatal(err)
	}
	conferir("indexarNoCaco ligado", "agente.txt", "conversa.txt", "importado.txt")
	novo := guardar("versão nova.txt", pgtype.UUID{})
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return pasta.TrocarNaPasta(t.Context(), tx, tenant, cliente, autor, map[pgtype.UUID]pgtype.UUID{importado.MidiaID: novo.MidiaID})
	}); err != nil {
		t.Fatal(err)
	}
	conferir("arquivo trocado, com o texto novo fora da memória", "agente.txt", "conversa.txt")
}
