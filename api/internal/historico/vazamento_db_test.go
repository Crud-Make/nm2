package historico

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// motivoRestrito é um registro que a equipe não pode ver, por um motivo só (spec 094, Fase 2, itens 1 e 3).
type motivoRestrito struct {
	nome                          string
	espEstado, areaEst, cliEstado string
	espID, cliID                  func(a *ambienteConsulta) pgtype.UUID
	areas                         []string
	direcao, revisar, semLinha    bool
}

func novoID(t *testing.T, a *ambienteConsulta) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := a.pool.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// motivosRestritos: espaço apagado e de outro escritório chegam ao historico como espaço fora de EspacosVisiveis
// (a regra do espaço vivo e do tenant é do tarefa.EspacosVisiveis, testada lá); cliente excluído, inexistente e de
// outro escritório chegam como cliente fora de ClientesValidos (todos os clientes que existem no escritório).
func motivosRestritos(t *testing.T) []motivoRestrito {
	livre := "liberada_admin"
	fora := func(a *ambienteConsulta) pgtype.UUID { return novoID(t, a) }
	nada := func(*ambienteConsulta) pgtype.UUID { return pgtype.UUID{} }
	e2 := func(a *ambienteConsulta) pgtype.UUID { return a.e2 }
	c1 := func(a *ambienteConsulta) pgtype.UUID { return a.c1 }
	base := motivoRestrito{espEstado: livre, areaEst: livre, cliEstado: livre, espID: nada, cliID: nada, areas: []string{}}
	com := func(nome string, f func(*motivoRestrito)) motivoRestrito {
		m := base
		m.nome = nome
		f(&m)
		return m
	}
	return []motivoRestrito{
		com("espaco_nao_visivel", func(m *motivoRestrito) { m.espEstado, m.espID = "identificada", e2 }),
		com("espaco_apagado", func(m *motivoRestrito) { m.espEstado, m.espID = "identificada", fora }),
		com("espaco_outro_escritorio", func(m *motivoRestrito) { m.espEstado, m.espID = "identificada", fora }),
		com("cliente_excluido", func(m *motivoRestrito) { m.cliEstado, m.cliID = "identificada", fora }),
		com("cliente_inexistente", func(m *motivoRestrito) { m.cliEstado, m.cliID = "identificada", fora }),
		com("cliente_outro_escritorio", func(m *motivoRestrito) { m.cliEstado, m.cliID = "identificada", fora }),
		com("cliente_travado", func(m *motivoRestrito) { m.cliEstado, m.cliID = "identificada", c1 }),
		// liberada_admin guarda o cliente do registro: a trava continua valendo (Fase 2, falha 2).
		com("cliente_travado_liberado", func(m *motivoRestrito) { m.cliID = c1 }),
		com("area", func(m *motivoRestrito) { m.areaEst, m.areas = "identificada", []string{"comercial"} }),
		com("direcao", func(m *motivoRestrito) { m.direcao = true }),
		com("a_revisar", func(m *motivoRestrito) { m.revisar = true }),
		com("nao_identificada", func(m *motivoRestrito) { m.areaEst = "nao_identificada" }),
		com("sem_linha", func(m *motivoRestrito) { m.semLinha = true }),
	}
}

// gravarRestrito põe o registro "zqx-<motivo>" com valor próprio ("Zqx <motivo>") em todo campo agrupável.
func (a *ambienteConsulta) gravarRestrito(t *testing.T, m motivoRestrito, linha int) {
	t.Helper()
	ctx := t.Context()
	id, marca := "zqx-"+m.nome, "Zqx "+m.nome
	_, err := a.pool.Exec(ctx, `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha,
		dados, hash_linha_original, hash_linha, espaco, pasta, lista, status_historico, prioridade_historica, responsaveis,
		validacao_operacional, prazo_texto, prazo_em)
		VALUES ($1,$2,$3::text,$4,'{}',encode(sha256(convert_to($3::text, 'UTF8')),'hex'),encode(sha256(convert_to($3::text, 'UTF8')),'hex'),$5,$5,$5,$5,$5,ARRAY[$5::text],$5,$5,'2031-07-01T12:00:00Z')`,
		a.tenant, a.foto, id, linha, marca)
	if err != nil {
		t.Fatal(err)
	}
	if m.semLinha {
		return
	}
	_, err = a.pool.Exec(ctx, `INSERT INTO permissoes_registros_historicos (tenant_id, fotografia_id, id_externo,
		espaco_estado, espaco_id, area_estado, areas, cliente_estado, cliente_id, direcao_estado, restrita_direcao, a_revisar)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'identificada',$10,$11)`, a.tenant, a.foto, id, m.espEstado, m.espID(a),
		m.areaEst, m.areas, m.cliEstado, m.cliID(a), m.direcao, m.revisar)
	if err != nil {
		t.Fatal(err)
	}
}

// semrestritos falha se o JSON do caminho cita algum registro "zqx-*" ou valor "Zqx *".
func semRestritos(t *testing.T, caminho string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(b)), "zqx") {
		t.Errorf("%s vazou registro restrito: %s", caminho, b)
	}
}

// semearRestritos grava um restrito por motivo; o mapa e o acervo falsos citam todos (o filtro é do historico).
func semearRestritos(t *testing.T, a *ambienteConsulta) int {
	t.Helper()
	motivos := motivosRestritos(t)
	mapa := map[string]TarefaDoMapa{}
	fontes := map[string][]FonteAcervo{}
	for i, m := range motivos {
		a.gravarRestrito(t, m, 100+i)
		mapa["zqx-"+m.nome] = TarefaDoMapa{TarefaID: novoID(t, a), EspacoID: a.e1}
		fontes["zqx-"+m.nome] = []FonteAcervo{{Nome: "Zqx fonte " + m.nome}}
	}
	a.m.fontes.TarefasDoMapa = func(context.Context, pgtype.UUID, []string) (map[string]TarefaDoMapa, error) {
		return mapa, nil
	}
	a.m.fontes.FontesDasTarefas = func(context.Context, sessao.Identidade, []string) (map[string][]FonteAcervo, error) {
		return fontes, nil
	}
	return len(motivos)
}

// TestMatrizDeVazamento: cada motivo de restrição × cada caminho da consulta. Quem não é admin nunca vê o registro
// restrito como número, grupo, valor de filtro, candidato, item, fonte, tarefa, assinatura ou reconciliação.
func TestMatrizDeVazamento(t *testing.T) {
	a := novoAmbiente(t, 1) // t001: perfil 1, visível à equipe (espaço e1)
	eq, ctx := a.equipe(), t.Context()
	antes, err := a.m.Contar(ctx, eq, Consulta{Entidade: EntidadeTarefa})
	if err != nil || antes.Total != 1 {
		t.Fatalf("base: %+v %v", antes, err)
	}
	n := semearRestritos(t, a)
	depois, err := a.m.Contar(ctx, eq, Consulta{Entidade: EntidadeTarefa})
	if err != nil || depois.Total != 1 {
		t.Fatalf("total da contagem: %+v %v", depois, err)
	}
	if depois.Assinatura != antes.Assinatura {
		t.Errorf("assinatura mudou com %d restritos a mais", n)
	}
	conferirGruposEValores(t, a)
	conferirFiltrosSemRestritos(t, a)
	p, err := a.m.Listar(ctx, eq, Consulta{Entidade: EntidadeTarefa})
	if err != nil || len(p.Itens) != 1 || p.Itens[0].IDExterno != "t001" || p.Total != 1 {
		t.Fatalf("lista: %+v %v", p, err)
	}
	semRestritos(t, "itens, fontesAcervo e tarefaNm", p.Itens)
	if _, err := a.m.Reconciliar(ctx, eq, a.foto, "", "", 10); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("reconciliação para a equipe: %v, quero 404", err)
	}
	conferirAdminVeTudo(t, a, 1+n)
}

// conferirGruposEValores: nenhum grupo de nenhuma dimensão e nenhum valor de filtro cita o restrito.
func conferirGruposEValores(t *testing.T, a *ambienteConsulta) {
	t.Helper()
	for _, g := range agrupamentos {
		c, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa, AgruparPor: g})
		if err != nil {
			t.Fatalf("agrupar %s: %v", g, err)
		}
		semRestritos(t, "agrupamento "+g, c.Grupos)
	}
	v, err := a.m.ValoresDosFiltros(t.Context(), a.equipe(), EntidadeTarefa, "", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	semRestritos(t, "valores dos filtros", v)
}

// conferirAdminVeTudo: o admin conta e lista todos os registros, restritos inclusive.
func conferirAdminVeTudo(t *testing.T, a *ambienteConsulta, total int) {
	t.Helper()
	adm, err := a.m.Contar(t.Context(), a.admin(), Consulta{Entidade: EntidadeTarefa})
	if err != nil || adm.Total != total {
		t.Fatalf("admin vê tudo: %+v %v", adm, err)
	}
	pa, err := a.m.Listar(t.Context(), a.admin(), Consulta{Entidade: EntidadeTarefa})
	if err != nil || len(pa.Itens) != total {
		t.Fatalf("admin lista tudo: %d %v", len(pa.Itens), err)
	}
}

// conferirFiltrosSemRestritos: filtro pelo valor do restrito não conta nada nem o oferece como candidato do 422.
func conferirFiltrosSemRestritos(t *testing.T, a *ambienteConsulta) {
	t.Helper()
	for _, f := range []Filtros{{Espacos: []string{"zqx"}}, {Listas: []string{"zqx"}}, {Status: []string{"zqx"}},
		{Responsaveis: []string{"zqx"}}, {Prioridades: []string{"zqx"}}, {Pastas: []string{"zqx"}}} {
		c, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa, Filtros: f})
		if amb, ok := errors.AsType[ErrFiltroAmbiguo](err); ok {
			semRestritos(t, "candidatos do 422", amb.Candidatos)
		} else if err == nil && c.Total != 0 {
			t.Errorf("filtro %+v contou restrito: %d", f, c.Total)
		}
	}
}

// Fonte de clientes válidos nil ou com erro: a consulta de quem não é admin falha fechada, sem número.
func TestClientesValidosFalhaFechada(t *testing.T) {
	a := novoAmbiente(t, 10)
	a.m.fontes.ClientesValidos = nil
	if c, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa}); err == nil || c.Total != 0 {
		t.Fatalf("fonte nil liberou: %+v %v", c, err)
	}
	a.m.fontes.ClientesValidos = func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) {
		return nil, errors.New("fora do ar")
	}
	if c, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa}); err == nil || c.Total != 0 {
		t.Fatalf("fonte com erro liberou: %+v %v", c, err)
	}
	if _, err := a.m.Contar(t.Context(), a.admin(), Consulta{Entidade: EntidadeTarefa}); err != nil {
		t.Fatalf("admin não depende da fonte: %v", err)
	}
	a.validos = []pgtype.UUID{}
	a.m.fontes = a.fontes()
	// sem cliente válido, o perfil 9 (cliente c2) some; ficam 0 e 1, sem cliente.
	if c, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa}); err != nil || c.Total != 2 {
		t.Fatalf("sem cliente válido: %+v %v", c, err)
	}
}
