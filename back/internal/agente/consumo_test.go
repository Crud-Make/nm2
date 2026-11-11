package agente

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 023, cenários 1-12: o gasto do mês e o teto contra o Postgres, com o falso da IA e da Meta.

// gastoDoMes soma o consumo_ia do escritório em todos os meses.
func gastoDoMes(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) float64 {
	t.Helper()
	var centavos float64
	err := pool.QueryRow(t.Context(), `SELECT coalesce(sum(centavos), 0)::float8 FROM consumo_ia WHERE tenant_id = $1`, tenant).Scan(&centavos)
	if err != nil {
		t.Fatal(err)
	}
	return centavos
}

// avisosDoGasto são os títulos dos avisos de gasto do escritório (sem conversa), o mais antigo primeiro, com o status.
func avisosDoGasto(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) []string {
	t.Helper()
	linhas, err := pool.Query(t.Context(), `SELECT gravidade || ':' || status || ':' || titulo FROM avisos
		WHERE tenant_id = $1 AND tipo = 'agente_limite' AND ref_id IS NULL ORDER BY criado_em, id`, tenant)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var avisos []string
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		avisos = append(avisos, s)
	}
	return avisos
}

func definirTeto(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID, dolares float64) {
	t.Helper()
	if err := DefinirTeto(t.Context(), pool, tenant, dolares); err != nil {
		t.Fatal(err)
	}
}

func comFalha(err error, custo float64) iateste.Passo {
	p := iateste.Falha(err)
	p.Resposta.Uso = ia.Uso{CustoCentavos: custo}
	return p
}

// Cenário 1: o turno soma no mês o custo de todas as chamadas, inclusive a que falhou.
func TestConsumo_TurnoSomaInclusiveAFalha(t *testing.T) {
	c := novoCenario(t, comUso(iateste.Chamadas(enviarTexto("1", "Bom dia!")), 100, 10, 1.5), comFalha(ia.ErrIndisponivel, 0.5))
	conv := c.receber(t, "5511900000101", "oi")
	if err := c.rodar(t, conv, 1); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("rodar = %v, quero a falha do provedor para o River repetir", err)
	}
	if got := gastoDoMes(t, c.pool, c.tenant); got != 2 {
		t.Errorf("gasto do mês = %v, quero 2 (1,5 + 0,5 da chamada que falhou)", got)
	}
}

// Cenários 6 e 9: no teto, a conversa passa à equipe sem modelo, com o aviso ao cliente e um crítico por mês.
func TestConsumo_BloqueioPassaSemChamarOModelo(t *testing.T) {
	c := novoCenario(t)
	definirTeto(t, c.pool, c.tenant, 0.01)
	c.turno.consumo.somar(t.Context(), c.tenant, 5)
	for i, cliente := range []string{"5511900000102", "5511900000103"} {
		conv := c.receber(t, cliente, "oi")
		if err := c.rodar(t, conv, 1); err != nil {
			t.Fatal(err)
		}
		if at, m := c.atendimento(t, conv); at != "aguardando_humano" || m != motivoLimite {
			t.Errorf("conversa %d: atendimento %q motivo %q, quero com a equipe pelo limite", i, at, m)
		}
		if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoPassou || r[0].motivo != motivoLimite {
			t.Errorf("conversa %d: registro = %+v", i, r)
		}
	}
	if n := len(c.modelo.Pedidos()); n != 0 {
		t.Errorf("chamou o modelo %d vezes no teto", n)
	}
	if got := c.meta.enviados(); len(got) != 2 || got[0] != avisosLimite[0] {
		t.Errorf("enviados = %q, quero o aviso de passagem a cada cliente", got)
	}
	avisos := avisosDoGasto(t, c.pool, c.tenant)
	// O teto cruzado de uma vez manda só o crítico, sem o de 80% antes.
	quero := []string{"critico:aberto:" + motivoLimite}
	if !slices.Equal(avisos, quero) {
		t.Errorf("avisos = %q, quero %q", avisos, quero)
	}
	if !strings.Contains(corpoAvisoLimit, "não voltam sozinhas") || !strings.Contains(corpoAvisoLimit, "Devolver") {
		t.Errorf("aviso do teto promete volta sozinha: %q", corpoAvisoLimit)
	}
}

// Cenário 7: o turno que começou abaixo do teto termina, vetos inclusive; o bloqueio vale do próximo.
func TestConsumo_TurnoEmCursoTermina(t *testing.T) {
	c := novoCenario(t,
		comUso(iateste.Chamadas(enviarTexto("1", "Seu tenant está ok")), 100, 10, 5),
		iateste.Chamadas(enviarTexto("2", "Olá! Como posso ajudar?")), iateste.Texto(""))
	definirTeto(t, c.pool, c.tenant, 0.01)
	conv := c.receber(t, "5511900000104", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Olá! Como posso ajudar?"}) {
		t.Errorf("enviados = %q, quero a resposta inteira do turno em curso", got)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoRespondeu || !strings.Contains(r[0].vetos, VetoTermoInterno) {
		t.Errorf("registro = %+v, quero respondeu com o veto que barrou a 1ª tentativa", r)
	}
	if got := gastoDoMes(t, c.pool, c.tenant); got != 5 {
		t.Errorf("gasto = %v, quero 5", got)
	}
	c.receber(t, "5511900000104", "e agora?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, m := c.atendimento(t, conv); at != "aguardando_humano" || m != motivoLimite {
		t.Errorf("próximo turno: atendimento %q motivo %q, quero passado pelo limite", at, m)
	}
}

// Cenário 10: custo desconhecido soma zero e nunca bloqueia.
func TestConsumo_CustoDesconhecidoNaoBloqueia(t *testing.T) {
	c := novoCenario(t, comUso(iateste.Chamadas(enviarTexto("1", "Bom dia!")), 100, 10, 0), iateste.Texto(""))
	definirTeto(t, c.pool, c.tenant, 0.01)
	conv := c.receber(t, "5511900000105", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := gastoDoMes(t, c.pool, c.tenant); got != 0 {
		t.Errorf("gasto = %v, quero 0 para custo desconhecido", got)
	}
	if c.turno.consumo.bloqueado(t.Context(), c.tenant) {
		t.Error("custo desconhecido bloqueou o escritório")
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoRespondeu {
		t.Errorf("registro = %+v", r)
	}
}

// Cenário 8: o teste da tela soma no mês e, no teto, devolve 409.
func TestConsumo_TestarSomaEParaNoTeto(t *testing.T) {
	c := novoCenario(t, comUso(iateste.Chamadas(enviarTexto("1", "Posso ajudar.")), 100, 20, 1.5), iateste.Texto(""))
	a := c.telaDeTeste(t, true)
	if code, _ := a.testar(t, "admin-a", "Oi", "publicada"); code != http.StatusOK {
		t.Fatalf("testar = %d", code)
	}
	if got := gastoDoMes(t, c.pool, c.tenant); got != 1.5 {
		t.Errorf("gasto depois do teste = %v, quero 1,5", got)
	}
	definirTeto(t, c.pool, c.tenant, 0.01)
	resp := a.chamar(t, http.MethodPost, "/v1/agentes/atendimento/testar", "admin-a", `{"mensagem":"Oi","versao":"publicada"}`)
	if resp.Code != http.StatusConflict || !strings.Contains(resp.Body.String(), "O limite do mês acabou") {
		t.Errorf("testar no teto = %d %s, quero 409 com o título", resp.Code, resp.Body)
	}
	if code, _ := a.testar(t, "admin-b", "Oi", "publicada"); code == http.StatusConflict {
		t.Error("o teto do escritório A bloqueou o teste do B")
	}
}

// Cenário 8: no teto, o fechamento do Operador não chama o modelo; abaixo dele, o custo soma.
func TestConsumo_FechamentoSomaEParaNoTeto(t *testing.T) {
	a := novoAmbiente(t)
	ligarOperador(t, a.m, a.tenantA)
	conv := novaConversa(t, a.pool, a.tenantA, "")
	m := iateste.Novo(comUso(iateste.Texto(`{"resumo":"Demissão.","compromissos":[],"nomeDoContato":""}`), 50, 10, 30))
	if err := fechar(t, NewFechador(a.pool, m, 0.5), conv); err != nil {
		t.Fatal(err)
	}
	if got := gastoDoMes(t, a.pool, a.tenantA); got != 30 {
		t.Errorf("gasto do fechamento = %v, quero 30", got)
	}
	parado := iateste.Novo()
	definirTeto(t, a.pool, a.tenantA, 0.3)
	if err := fechar(t, NewFechador(a.pool, parado, 0.5), conv); err != nil {
		t.Fatal(err)
	}
	if n := len(parado.Pedidos()); n != 0 {
		t.Errorf("fechamento no teto chamou o modelo %d vezes", n)
	}
}

// Cenários 5 e 12: dois turnos ao mesmo tempo cruzando 80% e 100% avisam uma vez cada.
func TestConsumo_AvisoUmaVezComConcorrencia(t *testing.T) {
	a := novoAmbiente(t)
	c := novoConsumo(a.pool, 1)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() { c.somar(t.Context(), a.tenantA, 9) })
	}
	wg.Wait()
	if got := avisosDoGasto(t, a.pool, a.tenantA); !slices.Equal(got, []string{"atencao:aberto:" + tituloAviso80}) {
		t.Errorf("avisos aos 90%% = %q, quero um de 80%%", got)
	}
	for range 4 {
		wg.Go(func() { c.somar(t.Context(), a.tenantA, 5) })
	}
	wg.Wait()
	quero := []string{"atencao:resolvido:" + tituloAviso80, "critico:aberto:" + motivoLimite}
	if got := avisosDoGasto(t, a.pool, a.tenantA); !slices.Equal(got, quero) {
		t.Errorf("avisos no teto = %q, quero %q", got, quero)
	}
	if got := avisosDoGasto(t, a.pool, a.tenantB); len(got) != 0 {
		t.Errorf("o escritório B recebeu aviso do A: %q", got)
	}
}

// Cenário 2: a virada do mês em São Paulo zera o gasto sem apagar o do mês anterior.
func TestConsumo_ViradaDoMes(t *testing.T) {
	a := novoAmbiente(t)
	c := novoConsumo(a.pool, 1)
	c.agora = func() time.Time { return time.Date(2026, 11, 1, 2, 30, 0, 0, time.UTC) } // 31/10 23:30 em São Paulo
	c.somar(t.Context(), a.tenantA, 100)
	if u, err := c.ler(t.Context(), a.tenantA); err != nil || !u.bloqueado() || u.mes.Format(time.DateOnly) != "2026-10-01" {
		t.Fatalf("outubro = %+v (%v), quero bloqueado em 2026-10-01", u, err)
	}
	c.agora = func() time.Time { return time.Date(2026, 11, 1, 3, 10, 0, 0, time.UTC) } // 01/11 00:10 em São Paulo
	if u, err := c.ler(t.Context(), a.tenantA); err != nil || u.bloqueado() || u.percentual() != 0 {
		t.Errorf("novembro = %+v (%v), quero zerado", u, err)
	}
	if got := gastoDoMes(t, a.pool, a.tenantA); got != 100 {
		t.Errorf("histórico = %v, quero outubro guardado", got)
	}
}

// Cenários 3 e 4: o teto próprio vale sobre o padrão; "padrao" volta; 0 é sem limite.
func TestConsumo_TetoProprioEPadrao(t *testing.T) {
	a := novoAmbiente(t)
	c := novoConsumo(a.pool, 1)
	c.somar(t.Context(), a.tenantA, 60)
	conferir := func(quando string, percentual float64, bloqueado bool) {
		t.Helper()
		u, err := c.ler(t.Context(), a.tenantA)
		if err != nil || u.percentual() != percentual || u.bloqueado() != bloqueado {
			t.Errorf("%s: %v%% bloqueado=%v (%v), quero %v%% %v", quando, u.percentual(), u.bloqueado(), err, percentual, bloqueado)
		}
	}
	conferir("padrão de US$ 1", 60, false)
	definirTeto(t, a.pool, a.tenantA, 0.5)
	conferir("teto próprio de US$ 0,50", 120, true)
	if err := VoltarTetoAoPadrao(t.Context(), a.pool, a.tenantA); err != nil {
		t.Fatal(err)
	}
	conferir("de volta ao padrão", 60, false)
	definirTeto(t, a.pool, a.tenantA, 0)
	conferir("teto próprio 0", 0, false)
	if u, err := novoConsumo(a.pool, 0).ler(t.Context(), a.tenantB); err != nil || u.percentual() != 0 || u.bloqueado() {
		t.Errorf("padrão 0 = %+v (%v), quero sem limite", u, err)
	}
	if err := DefinirTeto(t.Context(), a.pool, a.tenantA, -1); !errors.Is(err, ErrTetoInvalido) {
		t.Errorf("teto negativo = %v, quero ErrTetoInvalido", err)
	}
}

// Cenário 11: falha ao ler o gasto não bloqueia.
func TestConsumo_FalhaAoLerNaoBloqueia(t *testing.T) {
	a := novoAmbiente(t)
	c := novoConsumo(a.pool, 0.01)
	c.somar(t.Context(), a.tenantA, 5)
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	if c.bloqueado(ctx, a.tenantA) {
		t.Error("leitura que falhou bloqueou o turno, quero falha aberta")
	}
}

// A rota do uso do mês: sessão exigida, percentual do próprio escritório, sem dinheiro.
func TestConsumo_RotaUsoDoMes(t *testing.T) {
	a := novoAmbiente(t)
	a.m.consumo = novoConsumo(a.pool, 1)
	a.m.consumo.somar(t.Context(), a.tenantA, 63)
	if resp := a.chamar(t, http.MethodGet, "/v1/agentes/uso-do-mes", "", ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", resp.Code)
	}
	for cookie, quero := range map[string]float64{"atend-a": 63, "admin-b": 0} {
		resp := a.chamar(t, http.MethodGet, "/v1/agentes/uso-do-mes", cookie, "")
		var u map[string]any
		if err := json.Unmarshal(resp.Body.Bytes(), &u); err != nil || resp.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", cookie, resp.Code, resp.Body)
		}
		if u["percentual"] != quero || u["bloqueado"] != false || len(u) != 3 || u["mes"] == "" {
			t.Errorf("%s: %v, quero %v%% sem outro campo", cookie, u, quero)
		}
	}
}
