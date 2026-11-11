package automacao

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// arvore é um espaço com uma pasta, uma lista na pasta e outra solta no espaço.
type arvore struct{ espaco, pasta, lista, solta pgtype.UUID }

func (a *motor) novaArvore(t *testing.T, tenant pgtype.UUID) arvore {
	t.Helper()
	var r arvore
	ins := func(sql string, dst *pgtype.UUID, args ...any) {
		if err := a.pool.QueryRow(t.Context(), sql, args...).Scan(dst); err != nil {
			t.Fatal(err)
		}
	}
	ins(`INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'Jurídico', 'a') RETURNING id`, &r.espaco, tenant)
	ins(`INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Casos', 'a') RETURNING id`, &r.pasta, tenant, r.espaco)
	ins(`INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem) VALUES ($1, $2, $3, 'Prazos', 'a') RETURNING id`,
		&r.lista, tenant, r.espaco, r.pasta)
	ins(`INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Avulsas', 'b') RETURNING id`, &r.solta, tenant, r.espaco)
	return r
}

// novaTarefa cria a tarefa na lista; pai válido faz dela subtarefa.
func (a *motor) novaTarefa(t *testing.T, tenant, lista, pai pgtype.UUID, nome, prioridade string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO tarefas (tenant_id, descricao, prioridade, origem, lista_id, tarefa_pai_id)
		VALUES ($1, $2, $3, 'pessoa', $4, $5) RETURNING id`, tenant, nome, prioridade, lista, pai).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func regraTarefa(g gatilho.Gatilho, escopo, condicoes string) string {
	return fmt.Sprintf(`{"nome":"t","gatilho":%q,"escopo":%s,"condicoes":%s,"acoes":[{"tipo":"avisar_sistema","destinoId":"019a0000-0000-7000-8000-000000000009"}]}`,
		g, escopo, condicoes)
}

func fatoTarefa(id pgtype.UUID, chave, fonte string) gatilho.Fato {
	return gatilho.Fato{Chave: chave, AlvoTipo: gatilho.AlvoTarefa, TarefaID: id, Fonte: fonte}
}

// Cada gatilho de tarefa vira execução com tarefa_id e fonte; o mesmo evento duas vezes, uma só.
func TestCadaGatilhoDeTarefaViraExecucao(t *testing.T) {
	a := novoMotor(t)
	arv := a.novaArvore(t, a.tenantA)
	tarefa := a.novaTarefa(t, a.tenantA, arv.lista, pgtype.UUID{}, "Contestação", "alta")
	for _, g := range gatilho.Todos {
		if gatilho.AlvoDe(g) != gatilho.AlvoTarefa {
			continue
		}
		regra := a.criar(t, regraTarefa(g, `{}`, `[]`))
		f := fatoTarefa(tarefa, "ev-"+string(g), "pessoa")
		a.emitir(t, g, f)
		a.emitir(t, g, f)
		ids := a.execucoes(t, regra)
		if len(ids) != 1 {
			t.Fatalf("%s: execuções = %d", g, len(ids))
		}
		got := a.campo(t, "SELECT alvo_tipo || ' ' || tarefa_id::text || ' ' || fonte || ' ' || (conversa_id IS NULL)::text FROM execucoes_automacao WHERE id = $1", ids[0])
		if got != "tarefa "+tarefa.String()+" pessoa true" {
			t.Errorf("%s: execução = %s", g, got)
		}
	}
}

// O nó (lista, pasta, espaço) e o aplicaA filtram; a lista solta não está na pasta.
func TestEscopoDeNoEAplicaAFiltram(t *testing.T) {
	a := novoMotor(t)
	arv := a.novaArvore(t, a.tenantA)
	naPasta := a.novaTarefa(t, a.tenantA, arv.lista, pgtype.UUID{}, "Na pasta", "media")
	solta := a.novaTarefa(t, a.tenantA, arv.solta, pgtype.UUID{}, "Solta", "media")
	sub := a.novaTarefa(t, a.tenantA, arv.lista, naPasta, "Sub", "media")
	casos := []struct {
		escopo string
		quero  map[pgtype.UUID]bool
	}{
		{`{"noTipo":"lista","noId":"` + arv.lista.String() + `"}`, map[pgtype.UUID]bool{naPasta: true}},
		{`{"noTipo":"pasta","noId":"` + arv.pasta.String() + `","aplicaA":"ambas"}`, map[pgtype.UUID]bool{naPasta: true, sub: true}},
		{`{"noTipo":"espaco","noId":"` + arv.espaco.String() + `"}`, map[pgtype.UUID]bool{naPasta: true, solta: true}},
		{`{"aplicaA":"subtarefas"}`, map[pgtype.UUID]bool{sub: true}},
	}
	for i, c := range casos {
		regra := a.criar(t, regraTarefa(gatilho.TarefaCriada, c.escopo, `[]`))
		for _, id := range []pgtype.UUID{naPasta, solta, sub} {
			a.emitir(t, gatilho.TarefaCriada, fatoTarefa(id, fmt.Sprintf("c%d-%s", i, id), "pessoa"))
		}
		if n := len(a.execucoes(t, regra)); n != len(c.quero) {
			t.Errorf("escopo %s: execuções = %d, quero %d", c.escopo, n, len(c.quero))
		}
		a.desligar(t, regra)
	}
}

func (a *motor) desligar(t *testing.T, regra pgtype.UUID) {
	t.Helper()
	if _, err := a.pool.Exec(t.Context(), "UPDATE regras_automacao SET ativa = false WHERE id = $1", regra); err != nil {
		t.Fatal(err)
	}
}

// Fonte fora da lista não dispara, importação fica fora do padrão e automação nunca dispara.
func TestFontesDoEscopo(t *testing.T) {
	a := novoMotor(t)
	arv := a.novaArvore(t, a.tenantA)
	tarefa := a.novaTarefa(t, a.tenantA, arv.lista, pgtype.UUID{}, "x", "media")
	padrao := a.criar(t, regraTarefa(gatilho.TarefaCriada, `{}`, `[]`))
	soAgente := a.criar(t, regraTarefa(gatilho.TarefaCriada, `{"fontes":["agente"]}`, `[]`))
	for _, f := range []string{"importacao", "automacao", "pessoa", "agente"} {
		a.emitir(t, gatilho.TarefaCriada, fatoTarefa(tarefa, "f-"+f, f))
	}
	if n := len(a.execucoes(t, padrao)); n != 2 {
		t.Errorf("padrão: execuções = %d, quero pessoa e agente", n)
	}
	if n := len(a.execucoes(t, soAgente)); n != 1 {
		t.Errorf("só agente: execuções = %d", n)
	}
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", regraTarefa(gatilho.TarefaCriada, `{"fontes":["automacao"]}`, `[]`))
	if resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("fonte automacao = %d", resp.Code)
	}
}

// O tenant A não dispara a regra do B, e o nó de outro escritório é 422 ao salvar.
func TestTarefaIsolamentoDeTenant(t *testing.T) {
	a := novoMotor(t)
	arvB := a.novaArvore(t, a.tenantB)
	resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a",
		regraTarefa(gatilho.TarefaCriada, `{"noTipo":"lista","noId":"`+arvB.lista.String()+`"}`, `[]`))
	if resp.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Body.String(), "Escopo") {
		t.Errorf("nó do B = %d %s", resp.Code, resp.Body)
	}
	resp = a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-b", regraTarefa(gatilho.TarefaCriada, `{}`, `[]`))
	if resp.Code != http.StatusCreated {
		t.Fatalf("regra do B = %d %s", resp.Code, resp.Body)
	}
	_, err := a.pool.Exec(t.Context(), "UPDATE regras_automacao SET ativa = true WHERE tenant_id = $1", a.tenantB)
	if err != nil {
		t.Fatal(err)
	}
	regraA := a.criar(t, regraTarefa(gatilho.TarefaCriada, `{}`, `[]`))
	tarefaB := a.novaTarefa(t, a.tenantB, arvB.lista, pgtype.UUID{}, "x", "media")
	tarefaA := a.novaTarefa(t, a.tenantA, a.novaArvore(t, a.tenantA).lista, pgtype.UUID{}, "x", "media")
	a.emitir(t, gatilho.TarefaCriada, fatoTarefa(tarefaB, "b", "pessoa")) // fato no tenant A com a tarefa do B
	a.emitir(t, gatilho.TarefaCriada, fatoTarefa(tarefaA, "a", "pessoa"))
	if n := a.campo(t, "SELECT count(*)::text FROM execucoes_automacao WHERE tenant_id = $1", a.tenantB); n != "0" {
		t.Errorf("execuções do B = %s", n)
	}
	if n := len(a.execucoes(t, regraA)); n != 1 {
		t.Errorf("execuções do A = %d, quero só a da tarefa do A", n)
	}
}

// Ação de conversa em regra de tarefa é recusada ao salvar (spec 055-E2).
func TestRegraDeTarefaSoAvisaSistema(t *testing.T) {
	a := novoMotor(t)
	corpo := `{"nome":"t","gatilho":"tarefa.criada","condicoes":[],"acoes":[{"tipo":"deixar_nota","nota":"x"}]}`
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", corpo); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("deixar_nota em tarefa = %d %s", resp.Code, resp.Body)
	}
}

// Grupo OU com campos de tarefa: prioridade urgente ou nome com "prazo", e sem responsável.
func TestCondicoesOuDeTarefa(t *testing.T) {
	a := novoMotor(t)
	arv := a.novaArvore(t, a.tenantA)
	cond := `[{"ou":[{"campo":"prioridade","operador":"e","valor":"urgente"},{"campo":"nome","operador":"contem","valor":"PRAZO"}]},
		{"campo":"responsavel","operador":"vazio","valor":""},{"campo":"criada_via","operador":"e","valor":"pessoa"}]`
	regra := a.criar(t, regraTarefa(gatilho.TarefaCriada, `{"aplicaA":"ambas"}`, cond))
	nomes := map[string]string{"Ver prazo": "media", "Urgente": "urgente", "Outra": "alta"}
	for nome, p := range nomes {
		a.emitir(t, gatilho.TarefaCriada, fatoTarefa(a.novaTarefa(t, a.tenantA, arv.lista, pgtype.UUID{}, nome, p), nome, "pessoa"))
	}
	if n := len(a.execucoes(t, regra)); n != 2 {
		t.Errorf("execuções = %d, quero 2", n)
	}
	ruim := `[{"campo":"prazo","operador":"e","valor":"x"}]`
	if resp := a.chamar(t, http.MethodPost, "/v1/automacoes", "admin-a", regraTarefa(gatilho.TarefaCriada, `{}`, ruim)); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("operador fora do campo = %d", resp.Code)
	}
}

// Tarefa arquivada até executar fica pulada com tarefa_sumiu; o nó apagado, com no_sumiu.
func TestTarefaOuNoSumiuAteExecutar(t *testing.T) {
	a := novoMotor(t)
	arv := a.novaArvore(t, a.tenantA)
	tarefa := a.novaTarefa(t, a.tenantA, arv.solta, pgtype.UUID{}, "x", "media")
	regra := a.criar(t, regraTarefa(gatilho.TarefaCriada, `{}`, `[]`))
	a.emitir(t, gatilho.TarefaCriada, fatoTarefa(tarefa, "s", "pessoa"))
	if _, err := a.pool.Exec(t.Context(), "UPDATE tarefas SET arquivada_em = now() WHERE id = $1", tarefa); err != nil {
		t.Fatal(err)
	}
	a.rodarEConferir(t, a.execucoes(t, regra)[0], motivoTarefaSumiu)

	porNo := a.criar(t, regraTarefa(gatilho.TarefaCriada, `{"noTipo":"pasta","noId":"`+arv.pasta.String()+`"}`, `[]`))
	outra := a.novaTarefa(t, a.tenantA, arv.lista, pgtype.UUID{}, "y", "media")
	a.emitir(t, gatilho.TarefaCriada, fatoTarefa(outra, "n", "pessoa"))
	if _, err := a.pool.Exec(t.Context(), "UPDATE listas SET pasta_id = NULL WHERE id = $1", arv.lista); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(t.Context(), "DELETE FROM pastas WHERE id = $1", arv.pasta); err != nil {
		t.Fatal(err)
	}
	a.rodarEConferir(t, a.execucoes(t, porNo)[0], motivoNoSumiu)
}

func (a *motor) rodarEConferir(t *testing.T, exec pgtype.UUID, motivo string) {
	t.Helper()
	if _, err := a.m.executar(t.Context(), a.tenantA, exec, a.meioDia); err != nil {
		t.Fatal(err)
	}
	got := a.campo(t, "SELECT resultado || ' ' || (acoes->0->>'motivo') FROM execucoes_automacao WHERE id = $1", exec)
	if got != acao.Pulada+" "+motivo || a.acoes.quantas() != 0 {
		t.Errorf("execução = %s, ações feitas = %d", got, a.acoes.quantas())
	}
}
