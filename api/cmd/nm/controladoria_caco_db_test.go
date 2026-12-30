package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// O Caco recebe até 20 pastas e a marca de que há mais; a arquivada só vem quando não há ativa, e sem o id.
func TestPortaControladoria_BuscarPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	if _, err := pool.Exec(t.Context(), `INSERT INTO clientes (tenant_id, nome, arquivado_em)
		SELECT $1::uuid, 'Maria ' || n, CASE WHEN n = 1 THEN now() END FROM generate_series(1, 22) n
		UNION ALL SELECT $1::uuid, 'Rosália Prado', now()`, tenant); err != nil {
		t.Fatal(err)
	}
	p := portaControladoria{pool: pool}
	if a, err := p.BuscarPasta(t.Context(), tenant, "maria"); err != nil || len(a.Pastas) != 20 || !a.TemMais || len(a.Arquivadas) != 0 {
		t.Errorf("21 ativas = %d, temMais = %v, arquivadas = %v (%v)", len(a.Pastas), a.TemMais, a.Arquivadas, err)
	}
	a, err := p.BuscarPasta(t.Context(), tenant, "rosalia")
	if err != nil || len(a.Pastas) != 0 || a.TemMais || len(a.Arquivadas) != 1 || a.Arquivadas[0].Nome != "Rosália Prado" || a.Arquivadas[0].ID.Valid {
		t.Errorf("só arquivada = %+v (%v)", a, err)
	}
}

// Spec 115, item 13b: o nome exato vence o parecido e os dois nunca vêm juntos; o parecido vem sem id, e as ações, que passam por
// AcharCliente, continuam sem achar.
func TestPortaControladoria_NomeParecido(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	outro, _ := escritorioDoClickUp(t, pool)
	if _, err := pool.Exec(t.Context(), `INSERT INTO clientes (tenant_id, nome, arquivado_em) VALUES ($1, 'Bras Fictício', NULL),
		($1, 'Braz Fictício', NULL), ($1, 'Maria Umbuzeiro', NULL), ($1, 'Elisabete Quixaba', now()), ($2, 'Rui Umbuzeiro', NULL)`, tenant, outro); err != nil {
		t.Fatal(err)
	}
	for termo, quer := range map[string]string{
		"Bras":      `{"pastas":[{"nome":"Bras Fictício"}]}`,
		"Umbuseiro": `{"pastas":[],"parecidas":[{"nome":"Maria Umbuzeiro"}]}`,
		"Elizabeth": `{"pastas":[],"parecidas":[{"nome":"Elisabete Quixaba","arquivada":true}]}`,
		"Umbuzeira": `{"pastas":[]}`,
	} {
		a, err := portaControladoria{pool: pool}.BuscarPasta(t.Context(), tenant, termo)
		for i := range a.Pastas {
			a.Pastas[i].ID = pgtype.UUID{}
		}
		if tem, _ := json.Marshal(a); err != nil || string(tem) != quer {
			t.Errorf("%s = %s (%v), quer %s", termo, tem, err, quer)
		}
	}
	if c, recusa, err := processos.AcharCliente(t.Context(), pool, tenant, "Umbuseiro"); err != nil || recusa == "" || c.ID.Valid {
		t.Errorf("a ação escolheu a parecida: %+v, recusa %q (%v)", c, recusa, err)
	}
}

// Spec 115, item 13b: a leitura do acervo usa a pasta de nome parecido quando é uma só, procura pelo nome certo e diz qual usou;
// duas viram pergunta e o nome exato não traz aviso.
func TestBuscaHibrida_NomeParecido(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, _ := escritorioDoClickUp(t, pool)
	var maria pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH l AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Luiz Quixaba'), ($1, 'Luiz Facheiro'))
		INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Umbuzeiro') RETURNING id`, tenant).Scan(&maria); err != nil {
		t.Fatal(err)
	}
	var pasta pgtype.UUID
	var busca string
	base := func(_ context.Context, _, p pgtype.UUID, pergunta string, _ int) (conhecimento.Resultado, error) {
		pasta, busca = p, pergunta
		return conhecimento.Resultado{Itens: []conhecimento.Trecho{{Conteudo: "laudo"}}}, nil
	}
	buscar := buscaHibrida(pool, modulos{}, nil, nil, base)
	for _, c := range []struct {
		cliente, busca, aviso string
		pasta                 pgtype.UUID
	}{
		{"Umbuseiro", "laudo do Umbuseiro Maria Umbuzeiro", `Não achei "Umbuseiro"; o nome mais parecido é Maria Umbuzeiro.`, maria},
		{"Luis", "laudo do Luis", `Não achei "Luis"; os nomes mais parecidos são Luiz Facheiro e Luiz Quixaba. Qual deles é o certo?`, pgtype.UUID{}},
		{"Umbuzeiro", "laudo do Umbuzeiro", "", maria},
		{"Mandacaru", "laudo do Mandacaru", "", pgtype.UUID{}},
	} {
		ts, err := buscar(t.Context(), tenant, pgtype.UUID{}, c.cliente, "laudo do "+c.cliente)
		var aviso string
		for _, x := range ts {
			if x.Aviso {
				aviso += x.Conteudo
			}
		}
		if err != nil || pasta != c.pasta || busca != c.busca || aviso != c.aviso {
			t.Errorf("%s: pasta %v, busca %q, aviso %q (%v)", c.cliente, pasta, busca, aviso, err)
		}
	}
}

// O acervo mostra um aviso só: o do nome vai junto com o que já houver.
func TestComAviso(t *testing.T) {
	ts := comAviso([]acervo.Trecho{{Conteudo: "laudo"}, {Conteudo: avisoSemTema, Aviso: true}}, "nome")
	if len(ts) != 2 || ts[0].Conteudo != "laudo" || ts[1].Conteudo != "nome\n\n"+avisoSemTema {
		t.Errorf("com os dois avisos = %+v", ts)
	}
}
