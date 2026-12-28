package tarefa

import (
	"slices"
	"testing"
	"time"
)

// Spec 055-G, "Importação": a fase tempo contra o ClickUp falso. Só a Ana tem par; o te1 e o te2 entram, o te3 (Bruno)
// fica sem par, o te4 roda, o te5 é de tarefa não importada, o te6 tem 20 s e o te7 é de antes da tarefa mais antiga.

type tempoImportado struct {
	externo   string
	duracao   int
	faturavel bool
	notas     string
	tags      []string
	origem    string
}

func (it *importacaoTeste) temposImportados(t *testing.T) []tempoImportado {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT m.id_externo, l.duracao_seg, l.faturavel, coalesce(l.notas, ''), l.tags,
		l.origem FROM tempo_lancamentos l JOIN importacoes_mapa m ON m.tenant_id = l.tenant_id AND m.id_interno = l.id
		AND m.tipo = 'tempo' WHERE l.tenant_id = $1 ORDER BY m.id_externo`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var r []tempoImportado
	for linhas.Next() {
		var x tempoImportado
		if err := linhas.Scan(&x.externo, &x.duracao, &x.faturavel, &x.notas, &x.tags, &x.origem); err != nil {
			t.Fatal(err)
		}
		r = append(r, x)
	}
	if err := linhas.Err(); err != nil {
		t.Fatal(err)
	}
	return r
}

func conferirTempo(t *testing.T, it *importacaoTeste, r relatorioImportacao, importados, atualizados int) {
	t.Helper()
	ts := it.temposImportados(t)
	if len(ts) != 2 || ts[0].externo != "te1" || ts[1].externo != "te2" {
		t.Fatalf("lançamentos importados = %+v, quer te1 e te2", ts)
	}
	te1 := ts[0]
	if te1.duracao != 3600 || !te1.faturavel || te1.notas != "Preparar audiência" || !slices.Equal(te1.tags, []string{"audiencia"}) ||
		te1.origem != "importacao" || ts[1].duracao != 1800 {
		t.Fatalf("te1 = %+v, te2 = %+v", te1, ts[1])
	}
	conferirRelatorioTempo(t, r, importados, atualizados)
}

func conferirRelatorioTempo(t *testing.T, r relatorioImportacao, importados, atualizados int) {
	t.Helper()
	if c := r.Contagens[tipoMapaTempo]; c == nil || c.Importados != importados || c.Atualizados != atualizados {
		t.Fatalf("contagem de tempo = %+v, quer %d importados e %d atualizados", c, importados, atualizados)
	}
	motivos := map[string]string{}
	for _, f := range r.Falhas {
		if f.Tipo == tipoMapaTempo {
			motivos[f.IDExterno] = f.Motivo
		}
	}
	quero := map[string]string{"te4": "cronômetro ainda rodando no ClickUp", "te5": "a tarefa do lançamento não foi importada",
		"te6": "lançamento com menos de 1 minuto"}
	if len(motivos) != len(quero) || motivos["te4"] != quero["te4"] || motivos["te5"] != quero["te5"] || motivos["te6"] != quero["te6"] {
		t.Fatalf("falhas de tempo = %v, quer %v", motivos, quero)
	}
	if !slices.ContainsFunc(r.PessoasSemPar, func(p pessoaSemPar) bool { return p.Email == "bruno@escritorio.test" }) {
		t.Fatalf("pessoas sem par = %+v, quer o Bruno", r.PessoasSemPar)
	}
}

func TestImportarTempoPorJanelasSemDuplicar(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	_, r := it.concluida(t)
	conferirTempo(t, it, r, 2, 0)
	janelas := it.t.pedidos("/time_entries")
	if janelas < 2 {
		t.Fatalf("pedidos a /time_entries = %d, quer uma janela de 30 dias por vez desde a tarefa mais antiga", janelas)
	}
	for _, a := range it.s.Assignees() {
		if a != "101,102,103" {
			t.Fatalf("assignee = %q, quer todos os membros do workspace", a)
		}
	}
	it.retomarImportacao(t, true)
	_, r = it.concluida(t)
	conferirTempo(t, it, r, 0, 2)
	if it.t.pedidos("/time_entries") != 2*janelas {
		t.Fatalf("segunda rodada leu %d janelas, quer %d", it.t.pedidos("/time_entries")-janelas, janelas)
	}
}

// Cursor na fase tempo sem a data da tarefa mais antiga (importação que já passara das tarefas): lê desde o piso e
// pega também o te7.
func TestImportarTempoSemDesdeLeDoPiso(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.concluida(t)
	it.retomarImportacao(t, true)
	piso := inicioDoClickUp
	inicioDoClickUp = time.Date(2023, 11, 1, 0, 0, 0, 0, time.UTC) // 2017 daria 120 janelas e esperaria o limite de taxa
	t.Cleanup(func() { inicioDoClickUp = piso })
	if _, err := it.pool.Exec(t.Context(), `UPDATE importacoes SET cursor = '{"fase":"tempo"}' WHERE tenant_id = $1 AND id = $2`,
		it.e.tenant, it.id); err != nil {
		t.Fatal(err)
	}
	it.pularPrevia(t)
	_, r := it.concluida(t)
	ts := it.temposImportados(t)
	if len(ts) != 3 || ts[2].externo != "te7" {
		t.Fatalf("lançamentos = %+v, quer te1, te2 e te7", ts)
	}
	if c := r.Contagens[tipoMapaTempo]; c == nil || c.Importados != 1 || c.Atualizados != 2 {
		t.Fatalf("contagem de tempo = %+v, quer 1 importado (te7) e 2 atualizados", c)
	}
}
