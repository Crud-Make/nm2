package meta

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Ajudantes dos testes das metas; os do núcleo ficam nos _test.go de lá, que outro pacote não importa.

type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

// clicknm é um escritório com o espaço padrão, a lista Entrada e os status do modelo Simples.
type clicknm struct {
	tenant, usuario, espaco, lista pgtype.UUID
}

func (c clicknm) quem() sessao.Identidade {
	return sessao.Identidade{TenantID: c.tenant, UsuarioID: c.usuario, Papel: sessao.Admin}
}

func novoClickNM(t *testing.T, pool *pgxpool.Pool) clicknm {
	t.Helper()
	ctx := t.Context()
	var c clicknm
	if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&c.tenant); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'u' || uuidv7() || '@teste.br', 'Dra. Ana', 'admin', 'x') RETURNING id`, c.tenant).Scan(&c.usuario); err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	if err := q.SemearModelosStatus(ctx, c.tenant); err != nil {
		t.Fatal(err)
	}
	var err error
	if c.espaco, err = q.CriarEspacoPadrao(ctx, db.CriarEspacoPadraoParams{TenantID: c.tenant, Nome: "Equipe", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	if c.lista, err = q.CriarListaEntrada(ctx, db.CriarListaEntradaParams{TenantID: c.tenant, EspacoID: c.espaco, Nome: "Entrada", Ordem: "a"}); err != nil {
		t.Fatal(err)
	}
	statusSimples(t, q, c)
	return c
}

// statusSimples copia o modelo Simples para o espaço.
func statusSimples(t *testing.T, q *db.Queries, c clicknm) {
	t.Helper()
	todos, err := q.ListarModelosStatus(t.Context(), c.tenant)
	if err != nil {
		t.Fatal(err)
	}
	p := db.GravarStatusDoDonoParams{TenantID: c.tenant, EspacoID: c.espaco}
	for _, s := range todos {
		if s.ModeloNome != "Simples" {
			continue
		}
		p.Ids, p.Nomes, p.Cores = append(p.Ids, pgtype.UUID{}), append(p.Nomes, s.Nome), append(p.Cores, s.Cor)
		p.Grupos, p.Ordens = append(p.Grupos, s.Grupo), append(p.Ordens, s.Ordem)
	}
	if _, err := q.GravarStatusDoDono(t.Context(), p); err != nil {
		t.Fatal(err)
	}
}

func pessoa(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, papel sessao.Papel) sessao.Identidade {
	t.Helper()
	q := sessao.Identidade{TenantID: tenant, Papel: papel}
	if err := pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, 'p' || uuidv7() || '@teste.br', 'Pessoa', $2, 'x') RETURNING id`, tenant, string(papel)).Scan(&q.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return q
}

func equipeDoPool(pool *pgxpool.Pool) tarefa.Donos {
	return tarefa.Donos{Nomes: func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		out := map[pgtype.UUID]string{}
		for _, id := range ids {
			var nome string
			if pool.QueryRow(ctx, `SELECT nome FROM usuarios WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&nome) == nil {
				out[id] = nome
			}
		}
		return out, nil
	}}
}

// naEntrada cria a tarefa na lista Entrada.
func naEntrada(t *testing.T, pool *pgxpool.Pool, c clicknm, descricao string) pgtype.UUID {
	t.Helper()
	q := db.New(pool)
	tf, err := q.CriarTarefa(t.Context(), db.CriarTarefaParams{TenantID: c.tenant, Descricao: descricao, Prioridade: "media", Origem: "pessoa"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.MoverTarefasSemListaParaEntrada(t.Context(), db.MoverTarefasSemListaParaEntradaParams{TenantID: c.tenant, ListaID: c.lista, TarefaID: tf.ID}); err != nil {
		t.Fatal(err)
	}
	return tf.ID
}

func uuidDe(t *testing.T, s string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		t.Fatalf("uuid %q: %v", s, err)
	}
	return id
}

func pedirCampos(t *testing.T, h http.Handler, token, metodo, caminho, corpo string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
	r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var saida map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &saida)
	return w.Code, saida
}
