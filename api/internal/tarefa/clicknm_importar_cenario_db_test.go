package tarefa

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// cenarioImportacao é o NM depois das fases de estrutura e campos sobre as fixtures do clickupteste: as listas 9101
// e 9102 no mapa, os status do ClickUp casados com os do espaço, a tag "urgente" e os 9 campos de t1 com as opções.
type cenarioImportacao struct {
	clicknm
	bruno, importacao pgtype.UUID
	srv               *clickupteste.Servidor
	arq               Arquivos
}

func novoCenarioImportacao(t *testing.T, pool *pgxpool.Pool, srv *clickupteste.Servidor) cenarioImportacao {
	t.Helper()
	q := db.New(pool)
	c := cenarioImportacao{clicknm: novoClickNM(t, pool), srv: srv}
	c.bruno = outroUsuario(t, pool, c.tenant)
	var err error
	if c.importacao, err = novaImportacao(t, q, c.tenant, pgtype.UUID{}); err != nil {
		t.Fatal(err)
	}
	arq, err := midia.New(pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-da-midia-32-bytes"), URLPublica: "http://teste"})
	if err != nil {
		t.Fatal(err)
	}
	c.arq = arq
	entrada, err := q.ImportarLista(t.Context(), db.ImportarListaParams{TenantID: c.tenant, Fonte: FonteClickUp, IDExterno: clickupteste.ListaSemPasta,
		Nome: "Entrada ClickUp", Cor: "#d3d3d3", EspacoID: c.espaco, Ordem: "b", ImportacaoID: c.importacao})
	if err != nil {
		t.Fatal(err)
	}
	c.mapa(t, pool, "lista", map[string]pgtype.UUID{clickupteste.ListaID: c.lista, clickupteste.ListaSemPasta: entrada.ID})
	c.mapearStatus(t, pool)
	if _, err := pool.Exec(t.Context(), `INSERT INTO tags_tarefa (tenant_id, espaco_id, nome, cor) VALUES ($1, $2, 'Urgente', '#e50000')`, c.tenant, c.espaco); err != nil {
		t.Fatal(err)
	}
	c.criarCampos(t, pool)
	return c
}

func (c cenarioImportacao) mapa(t *testing.T, pool *pgxpool.Pool, tipo string, m map[string]pgtype.UUID) {
	t.Helper()
	var ext []string
	var inte []pgtype.UUID
	for e, i := range m {
		ext, inte = append(ext, e), append(inte, i)
	}
	if err := db.New(pool).GravarMapa(t.Context(), db.GravarMapaParams{TenantID: c.tenant, Fonte: FonteClickUp, Tipo: tipo,
		ImportacaoID: c.importacao, IdsExternos: ext, IdsInternos: inte}); err != nil {
		t.Fatal(err)
	}
}

// mapearStatus casa cada status do ClickUp com o primeiro do mesmo grupo no espaço (o que a fase de estrutura faz).
func (c cenarioImportacao) mapearStatus(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ss, err := db.New(pool).StatusEmVigorDaLista(t.Context(), db.StatusEmVigorDaListaParams{TenantID: c.tenant, ListaID: c.lista})
	if err != nil {
		t.Fatal(err)
	}
	grupo := map[string]pgtype.UUID{}
	for _, s := range ss {
		if _, ok := grupo[s.Grupo]; !ok {
			grupo[s.Grupo] = s.ID
		}
	}
	c.mapa(t, pool, "status", map[string]pgtype.UUID{"p8001_nv": grupo[GrupoNaoIniciado], "p8001_ea": grupo[GrupoAtivo],
		"p8001_pr": grupo[GrupoFechado], "p8001_ar": grupo[GrupoFechado], "p9102_ab": grupo[GrupoNaoIniciado]})
}

// criarCampos cria os 9 campos que t1 preenche, na lista 9101, com as opções no mapa.
func (c cenarioImportacao) criarCampos(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	op := func() OpcaoCampo { return OpcaoCampo{ID: novoUUID(t, pool).String(), Nome: "Opção", Cor: "#ff7800"} }
	op1, op2, lb1, lb2 := op(), op(), op(), op()
	verdade := true
	campos := []struct {
		ext, tipo string
		cfg       ConfigCampo
	}{
		{"cf-texto", TipoCampoTexto, ConfigCampo{}}, {"cf-moeda", TipoCampoMoeda, ConfigCampo{Moeda: "BRL"}},
		{"cf-dropdown", TipoCampoListaSuspensa, ConfigCampo{Opcoes: []OpcaoCampo{op1, op2}}},
		{"cf-labels", TipoCampoEtiquetas, ConfigCampo{Opcoes: []OpcaoCampo{lb1, lb2}}}, {"cf-caixa", TipoCampoCaixa, ConfigCampo{}},
		{"cf-data", TipoCampoData, ConfigCampo{}}, {"cf-pessoas", TipoCampoPessoas, ConfigCampo{Varias: &verdade}},
		{"cf-progresso", TipoCampoProgresso, ConfigCampo{Modo: "manual"}}, {"cf-relacao", TipoCampoRelacao, ConfigCampo{}},
	}
	q := db.New(pool)
	for i, cp := range campos {
		cfg, _ := json.Marshal(cp.cfg)
		if _, err := q.ImportarCampo(t.Context(), db.ImportarCampoParams{TenantID: c.tenant, Fonte: FonteClickUp, IDExterno: cp.ext,
			Nome: cp.ext, Tipo: cp.tipo, Config: cfg, ListaID: c.lista, Ordem: string(rune('a' + i)), ImportacaoID: c.importacao}); err != nil {
			t.Fatalf("campo %s: %v", cp.ext, err)
		}
	}
	c.mapa(t, pool, "opcao", map[string]pgtype.UUID{"op-1": mustUUID(op1.ID), "op-2": mustUUID(op2.ID), "lb-1": mustUUID(lb1.ID), "lb-2": mustUUID(lb2.ID)})
}

func novoUUID(t *testing.T, pool *pgxpool.Pool) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := pool.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// execucao monta a rodada do job como o worker monta, com a equipe de Ana (o usuário do escritório) e Bruno.
func (c cenarioImportacao) execucao(pool *pgxpool.Pool) *execucao {
	return &execucao{tenant: c.tenant, id: c.importacao, workspaceID: clickupteste.WorkspaceID, cliente: mascarado(c.srv.Cliente(clickupteste.Token)),
		banco: pool, relatorio: novoRelatorio(), arquivos: c.arq,
		equipe: map[string]pgtype.UUID{"ana@escritorio.test": c.usuario, "bruno@escritorio.test": c.bruno}}
}

// rodarFase chama a fase até ela dizer que acabou, como o loop do job.
func rodarFase(t *testing.T, e *execucao, nome string, rodar func(context.Context, *execucao) (bool, error)) {
	t.Helper()
	e.cursor = cursorImportacao{Fase: nome}
	for range 50 {
		feito, err := rodar(t.Context(), e)
		if err != nil {
			t.Fatalf("fase %s: %v", nome, err)
		}
		if feito {
			return
		}
	}
	t.Fatalf("fase %s não acabou", nome)
}

// importarTudo roda as três fases de dados de tarefa.
func importarTudo(t *testing.T, e *execucao) {
	t.Helper()
	rodarFase(t, e, faseTarefas, importarTarefas)
	rodarFase(t, e, faseLigacoes, importarLigacoes)
	rodarFase(t, e, faseComentarios, importarComentarios)
}
