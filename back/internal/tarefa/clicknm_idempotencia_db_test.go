package tarefa

import (
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 055-A1, cenário 70 (decisão 003): o POST repetido com a mesma Idempotency-Key devolve o item já criado; chave
// diferente cria outro; a mesma chave em outro tenant é outra.

func novaChaveIdem(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var k pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&k); err != nil {
		t.Fatal(err)
	}
	return k
}

func contar(t *testing.T, pool *pgxpool.Pool, tabela string, tenant pgtype.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM `+tabela+` WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// criarIdem é um POST de cada item do ClickNM com a chave; devolve o id criado (ou o devolvido na repetição).
type criarIdem func(t *testing.T, g sessao.Identidade, chave pgtype.UUID) string

func TestClickNMIdempotencia(t *testing.T) {
	pool := testebanco.Pool(t)
	casos := map[string]struct {
		tabela string
		criar  func(t *testing.T, c clicknm) criarIdem
	}{
		"espaço": {"espacos", func(*testing.T, clicknm) criarIdem {
			return func(t *testing.T, g sessao.Identidade, k pgtype.UUID) string {
				e, err := CriarEspaco(t.Context(), pool, g, corpoEspaco{Nome: ptr("E"), Cor: ptr("#111111"), Privado: ptr(false), Chave: k})
				if err != nil {
					t.Fatal(err)
				}
				return e.ID
			}
		}},
		"pasta": {"pastas", func(_ *testing.T, c clicknm) criarIdem {
			return func(t *testing.T, g sessao.Identidade, k pgtype.UUID) string {
				p, err := CriarPasta(t.Context(), pool, g, c.espaco, corpoPasta{Nome: ptr("P"), Chave: k})
				if err != nil {
					t.Fatal(err)
				}
				return p.ID
			}
		}},
		"lista": {"listas", func(_ *testing.T, c clicknm) criarIdem {
			return func(t *testing.T, g sessao.Identidade, k pgtype.UUID) string {
				l, err := CriarLista(t.Context(), pool, g, c.espaco, pgtype.UUID{}, corpoLista{Nome: ptr("L"), Chave: k})
				if err != nil {
					t.Fatal(err)
				}
				return l.ID
			}
		}},
		// Nome diferente a cada POST: a repetição é pela chave, não pelo nome (que seria 422).
		"template": {"modelos_status", func(_ *testing.T, c clicknm) criarIdem {
			n := 0
			return func(t *testing.T, g sessao.Identidade, k pgtype.UUID) string {
				n++
				m, err := SalvarModelo(t.Context(), pool, g, "Fluxo "+strconv.Itoa(n), noEspaco, c.espaco, k)
				if err != nil {
					t.Fatal(err)
				}
				if len(m.Itens) == 0 {
					t.Fatal("template devolvido sem status")
				}
				return m.ID
			}
		}},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			a, b := novoClickNM(t, pool), novoClickNM(t, pool)
			criarA, criarB := caso.criar(t, a), caso.criar(t, b)
			ga, gb := gestorDe(a.escritorio), gestorDe(b.escritorio)
			antesA, antesB := contar(t, pool, caso.tabela, a.tenant), contar(t, pool, caso.tabela, b.tenant)
			k := novaChaveIdem(t, pool)
			primeiro := criarA(t, ga, k)
			if repetido := criarA(t, ga, k); repetido != primeiro {
				t.Fatalf("a mesma chave devolveu outro item: %s ≠ %s", repetido, primeiro)
			}
			if n := contar(t, pool, caso.tabela, a.tenant); n != antesA+1 {
				t.Fatalf("a mesma chave 2x: esperado 1 item novo, vieram %d", n-antesA)
			}
			if outro := criarA(t, ga, novaChaveIdem(t, pool)); outro == primeiro {
				t.Fatal("chave diferente devolveu o mesmo item")
			}
			if n := contar(t, pool, caso.tabela, a.tenant); n != antesA+2 {
				t.Fatalf("chaves diferentes: esperado 2 itens novos, vieram %d", n-antesA)
			}
			if deB := criarB(t, gb, k); deB == primeiro {
				t.Fatal("a mesma chave em outro tenant devolveu o item do primeiro")
			}
			if n := contar(t, pool, caso.tabela, b.tenant); n != antesB+1 {
				t.Fatalf("outro tenant: esperado 1 item novo, vieram %d", n-antesB)
			}
		})
	}
}
