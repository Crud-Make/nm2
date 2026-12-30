package tarefa

import (
	"net/http"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Espaço privado (055-A1) nos caminhos da spec 100: a pasta do cliente é aberta a toda a equipe, a tarefa privada não.

// A aba Tarefas da pasta lê GET /v1/tarefas?clienteId: a página, o total e a soma das páginas só têm o que a pessoa vê.
func TestAbaTarefasDaPastaRespeitaEspacoPrivado(t *testing.T) {
	s := novoCenarioPrivado(t)
	for range porPagina + 1 {
		s.nova(t, "Aberta", s.c.lista, db.CriarTarefaParams{ClienteID: s.c.cliente})
	}
	for range 3 {
		s.nova(t, "Sigilo", s.listaPriv, db.CriarTarefaParams{ClienteID: s.c.cliente})
	}
	sess := sessoesFalsas{"outro": gestorDe(novoEscritorio(t, s.pool))}
	for nome, quem := range s.leitores {
		sess[nome] = quem
	}
	m := mesa{pool: s.pool, h: servidor.New(s.pool, "teste", Rotas(sess, s.pool, Donos{})...)}
	quer := map[string]int{"admin": porPagina + 4, "gestor": porPagina + 4, "membro": porPagina + 4, "fora": porPagina + 1, "outro": 0}
	for nome, total := range quer {
		lidas, privadas := 0, 0
		for _, pagina := range []string{"1", "2"} {
			st, d := m.pedir(t, nome, http.MethodGet, "/v1/tarefas?clienteId="+s.c.cliente.String()+"&pagina="+pagina, "")
			if st != http.StatusOK || d["total"] != float64(total) {
				t.Fatalf("%s, página %s: %d total %v, quer %d", nome, pagina, st, d["total"], total)
			}
			for _, x := range d["itens"].([]any) {
				lidas++
				if x.(map[string]any)["descricao"] == "Sigilo" {
					privadas++
				}
			}
		}
		if lidas != total || (privadas > 0) != vePrivado[nome] {
			t.Errorf("%s leu %d tarefas (%d privadas), quer %d", nome, lidas, privadas, total)
		}
	}
}

func mudarPrivacidade(t *testing.T, pool *pgxpool.Pool, espaco pgtype.UUID, privado bool) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE espacos SET privado = $2 WHERE id = $1`, espaco, privado); err != nil {
		t.Fatal(err)
	}
}

// Fase vinculos com o espaço privado: a tarefa é ligada, mas o anexo não vai à pasta (o relatório só conta, sem falha), a do
// tipo Cliente não vira pasta com o nome dela e nada vai à memória; aberto o espaço, tudo vai.
func TestVinculosNaoLevamTarefaPrivadaParaAPasta(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioImportacao(t, pool, clickupteste.Novo(t))
	importarTudo(t, c.execucao(pool))
	t4 := tarefaDoClickUp(t, pool, c.tenant, "t4")
	if _, err := pool.Exec(t.Context(), `WITH tt AS (INSERT INTO tipos_tarefa (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id)
		UPDATE tarefas SET tipo_id = tt.id FROM tt WHERE tarefas.id = $2`, c.tenant, t4.ID); err != nil {
		t.Fatal(err)
	}
	p := novaPastaFalsa(t, c.tenant)
	for _, privado := range []bool{true, false} {
		mudarPrivacidade(t, pool, c.espaco, privado)
		e := c.execucao(pool)
		e.pasta, e.indexar = p, true
		rodarFase(t, e, faseVinculos, importarVinculos)
		if tarefaDoClickUp(t, pool, c.tenant, "t1").ClienteID != p.silva {
			t.Fatalf("privado = %v: t1 devia estar ligada", privado)
		}
		if foi := !privado; (len(p.naPasta) > 0) != foi || (len(p.criar) > 0) != foi || (p.memorias > 0) != foi || (e.relatorio.Vinculos.AnexosNaPasta > 0) != foi {
			t.Errorf("privado = %v: %d anexos na pasta, pastas pedidas %v, %d memórias", privado, len(p.naPasta), p.criar, p.memorias)
		}
		if n := e.relatorio.Vinculos.AnexosRetidos; (n == 1) != privado || (n == 0) == privado || len(e.relatorio.Falhas) != 0 {
			t.Errorf("privado = %v: %d anexos retidos e falhas %+v", privado, n, e.relatorio.Falhas)
		}
	}
}

// Fase docs com o espaço fechado no NM: nenhuma página é guardada, vai à pasta ou à memória, e os Docs só contam como
// retidos, sem falha; aberto o espaço, a rodada seguinte traz todos.
func TestDocsDeEspacoPrivadoNaoEntram(t *testing.T) {
	pool := testebanco.Pool(t)
	c, _, p := cenarioDocs(t, pool, clickupteste.Novo(t))
	for _, privado := range []bool{true, false} {
		mudarPrivacidade(t, pool, c.espaco, privado)
		e := c.execucao(pool)
		e.pasta, e.indexar = p, true
		rodarFase(t, e, faseDocs, importarDocs)
		retidos, midias := 3, 0
		if !privado {
			retidos, midias = 0, 4
		}
		if n := contarSQL(t, pool, `SELECT count(*) FROM midias WHERE tenant_id = $1`, c.tenant); n != midias || len(p.memorias) != midias ||
			(len(p.anexos) > 0) == privado || contarMapa(t, pool, c.tenant, tipoMapaPaginaDoc) != midias {
			t.Errorf("privado = %v: %d mídias, %d memórias, pasta %v; quer %d", privado, n, len(p.memorias), p.anexos, midias)
		}
		if r := e.relatorio; r.Vinculos.DocsRetidos != retidos || len(r.Falhas) != 0 {
			t.Errorf("privado = %v: %d retidos e falhas %+v, quer %d e nenhuma", privado, r.Vinculos.DocsRetidos, r.Falhas, retidos)
		}
	}
}

// O Doc de um lugar que não está no NM não entra: não se sabe se o lugar é privado. Sem o espaço, nem o da lista que está no NM,
// que pode ter vindo de outro (cenário 26).
func TestDocDeLugarNaoImportadoNaoEntra(t *testing.T) {
	pool := testebanco.Pool(t)
	c, e, p := cenarioDocs(t, pool, clickupteste.Novo(t))
	if _, err := pool.Exec(t.Context(), `DELETE FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'espaco'`, c.tenant); err != nil {
		t.Fatal(err)
	}
	e.indexar = true
	rodarFase(t, e, faseDocs, importarDocs)
	if fs := e.relatorio.Falhas; len(fs) != 3 || len(p.memorias) != 0 ||
		slices.ContainsFunc(fs, func(f falhaImportacao) bool { return f.Tipo != tipoMapaDoc || f.Nome != "" }) {
		t.Fatalf("falhas %+v e %d memórias, quer os 3 Docs sem o nome e nenhuma memória", fs, len(p.memorias))
	}
}
