package tarefa

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 055-D2: periodo, bloqueadaPor, os campos novos da TarefaNaLista e os tipos novos de visualização.

func diaD2(d int) string { return diaSP(d).Format(time.DateOnly) }

func (s *cenarioConsulta) consultarD2(t *testing.T, quem sessao.Identidade, cfg string, p PedidoConsulta) (ResultadoConsulta, error) {
	t.Helper()
	if err := json.Unmarshal([]byte(cfg), &p.Config); err != nil {
		t.Fatal(err)
	}
	if p.Dono.Tipo == "" {
		p.Dono = escritorioDono
	}
	p.Pagina = 1
	return ConsultarTarefasClickNM(t.Context(), s.pool, quem, p)
}

func TestConsultaPeriodo(t *testing.T) {
	s := novoCenarioConsulta(t)
	s.semear(t, s.c.tenant, semente{nome: "SoInicio", lista: s.c.lista, status: s.aberto, inicio: diaSP(5)})
	s.semear(t, s.c.tenant, semente{nome: "SemData", lista: s.c.lista, status: s.aberto})
	casos := []struct {
		nome    string
		de, ate int
		quer    []string
	}{
		{"intervalo que toca no meio", -2, -2, []string{"Alfa"}},
		{"intervalo que toca na ponta", -5, -3, []string{"Alfa"}},
		{"só prazo", 0, 0, []string{"Bravo"}},
		{"só início", 5, 5, []string{"SoInicio"}},
		{"tudo, sem data fica fora", -10, 40, []string{"Alfa", "Bravo", "Delta", "SoInicio"}},
		{"nada", 31, 40, nil},
	}
	for _, k := range casos {
		r, err := s.consultarD2(t, s.atendente, `{"agruparPor":{"tipo":"status"}}`,
			PedidoConsulta{Periodo: &PeriodoConsulta{De: diaD2(k.de), Ate: diaD2(k.ate)}})
		if err != nil {
			t.Fatalf("%s: %v", k.nome, err)
		}
		if len(r.Grupos) != 1 || r.Grupos[0].Chave != chaveTodas {
			t.Errorf("%s: grupos %+v, quero um grupo só", k.nome, r.Grupos)
		}
		if got := nomesDe(r); !slices.Equal(got, k.quer) || r.Total != int64(len(k.quer)) {
			t.Errorf("%s: %v (total %d), quero %v", k.nome, got, r.Total, k.quer)
		}
	}
	for _, p := range []PeriodoConsulta{{De: diaD2(2), Ate: diaD2(1)}, {De: "ontem", Ate: diaD2(1)}, {De: diaD2(1), Ate: "2026-13-01"},
		{De: "2026-01-01", Ate: "2029-01-02"}} {
		if _, err := s.consultarD2(t, s.atendente, `{}`, PedidoConsulta{Periodo: &p}); !ehRegra(err, 422) {
			t.Errorf("periodo %+v: %v, quero 422", p, err)
		}
	}
	if _, err := s.consultarD2(t, s.atendente, `{}`, PedidoConsulta{Periodo: &PeriodoConsulta{De: "2026-01-01", Ate: "2029-01-01"}}); err != nil {
		t.Errorf("3 anos exatos: %v", err)
	}
}

func TestConsultaPeriodoFuzzNaoVaza(t *testing.T) {
	s := novoCenarioConsulta(t)
	// as proibidas ganham data no período, para só a base fixa as segurar
	for _, n := range []string{"Privada", "Bê", "Arquivada"} {
		s.exec(t, `UPDATE tarefas SET prazo = $2 WHERE id = $1`, s.tarefas[n], diaSP(0))
	}
	proibidas := map[sessao.Papel]map[string]bool{
		sessao.Atendente: {"Privada": true, "Bê": true, "Arquivada": true},
		sessao.Admin:     {"Bê": true, "Arquivada": true},
	}
	r, conds := rand.New(rand.NewPCG(552, 7)), s.condicoesDoFuzz() //nolint:gosec // sorteio reprodutível do teste, não segredo
	viuPrivada := false
	for i := range 150 {
		quem := []sessao.Identidade{s.atendente, s.c.quem()}[i%2]
		cfg := s.configDoFuzz(r, conds)
		de := -r.IntN(5)
		res, err := s.consultarD2(t, quem, cfg, PedidoConsulta{ComDependencias: true,
			Periodo: &PeriodoConsulta{De: diaD2(de), Ate: diaD2(de + r.IntN(40))}})
		if err != nil {
			t.Fatalf("config %s: %v", cfg, err)
		}
		for _, g := range res.Grupos {
			for _, tf := range g.Tarefas {
				if proibidas[quem.Papel][tf.Descricao] {
					t.Fatalf("config %s (%s) trouxe %s", cfg, quem.Papel, tf.Descricao)
				}
				viuPrivada = viuPrivada || tf.Descricao == "Privada"
			}
		}
	}
	if !viuPrivada {
		t.Error("o admin nunca viu a Privada: o fuzz não exercita o período")
	}
}

func TestConsultaBloqueadaPorSoVisiveis(t *testing.T) {
	s := novoCenarioConsulta(t)
	alfa := s.tarefas["Alfa"]
	for _, n := range []string{"Bravo", "Privada", "Arquivada"} {
		s.exec(t, `INSERT INTO tarefas_dependencias (tenant_id, tarefa_id, espera_por_id) VALUES ($1, $2, $3)`,
			s.c.tenant, alfa, s.tarefas[n])
	}
	bloqueios := func(quem sessao.Identidade, com bool) (map[string][]string, []byte) {
		r, err := s.consultarD2(t, quem, `{}`, PedidoConsulta{ComDependencias: com})
		if err != nil {
			t.Fatal(err)
		}
		m := map[string][]string{}
		for _, tf := range r.Grupos[0].Tarefas {
			m[tf.Descricao] = tf.BloqueadaPor
		}
		js, _ := json.Marshal(r)
		return m, js
	}
	ids := func(ns ...string) []string {
		out := []string{}
		for _, n := range ns {
			out = append(out, s.tarefas[n].String())
		}
		slices.Sort(out)
		return out
	}
	ordenado := func(v []string) []string { v = slices.Clone(v); slices.Sort(v); return v }
	m, _ := bloqueios(s.atendente, true)
	if got := ordenado(m["Alfa"]); !slices.Equal(got, ids("Bravo")) {
		t.Errorf("atendente: %v, quero só a Bravo", got)
	}
	if m["Bravo"] == nil || len(m["Bravo"]) != 0 {
		t.Errorf("Bravo sem dependência: %v, quero []", m["Bravo"])
	}
	m, _ = bloqueios(s.c.quem(), true)
	if got := ordenado(m["Alfa"]); !slices.Equal(got, ids("Bravo", "Privada")) {
		t.Errorf("admin: %v, quero Bravo e Privada", got)
	}
	if _, js := bloqueios(s.atendente, false); strings.Contains(string(js), `"bloqueadaPor"`) {
		t.Error("sem comDependencias não vem bloqueadaPor")
	}
}

func TestConsultaCamposNovosD2(t *testing.T) {
	s := novoCenarioConsulta(t)
	s.exec(t, `UPDATE tarefas SET estimativa_min = 90, pontos = 5 WHERE id = $1`, s.tarefas["Alfa"])
	r, err := s.consultarD2(t, s.atendente, `{}`, PedidoConsulta{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tf := range r.Grupos[0].Tarefas {
		if tf.CriadaEm.IsZero() || tf.AtualizadaEm.IsZero() {
			t.Errorf("%s sem criadaEm/atualizadaEm", tf.Descricao)
		}
		switch tf.Descricao {
		case "Alfa":
			if tf.EstimativaMin == nil || *tf.EstimativaMin != 90 || tf.Pontos == nil || *tf.Pontos != 5 {
				t.Errorf("Alfa: estimativa %v pontos %v", tf.EstimativaMin, tf.Pontos)
			}
		default:
			if tf.EstimativaMin != nil || tf.Pontos != nil {
				t.Errorf("%s: estimativa e pontos deviam vir vazios", tf.Descricao)
			}
		}
	}
}

func TestCriarVisualizacaoTiposD2(t *testing.T) {
	s := novoCenarioConsulta(t)
	dono := donoLista(s.c.lista)
	cfgs := map[string]string{
		"calendario": `{"datas":{"inicio":"inicio","fim":"prazo"},"escala":"mes"}`,
		"gantt":      `{"escala":"semana","datas":{"fim":"prazo"}}`,
		"tabela":     `{"colunas":[{"campo":"pontos"}],"calculos":{"pontos":"soma","estimativa":"media","nome":"contagem"}}`,
	}
	for tipo, js := range cfgs {
		var cfg ConfigVisualizacao
		if err := json.Unmarshal([]byte(js), &cfg); err != nil {
			t.Fatal(err)
		}
		v := criarVis(t, s.pool, s.atendente, NovaVisualizacao{Tipo: tipo, Nome: tipo, Dono: &dono, Config: &cfg})
		if v.Tipo != tipo {
			t.Errorf("tipo %s, quero %s", v.Tipo, tipo)
		}
		got, _ := json.Marshal(v.Config)
		var a, b map[string]any
		_ = json.Unmarshal(got, &a)
		_ = json.Unmarshal([]byte(js), &b)
		for k := range b {
			ga, _ := json.Marshal(a[k])
			gb, _ := json.Marshal(b[k])
			if string(ga) != string(gb) {
				t.Errorf("%s.%s: %s, quero %s", tipo, k, ga, gb)
			}
		}
	}
	ruins := []string{`{"escala":"ano"}`, `{"datas":{"inicio":"prazo"}}`, `{"datas":{"fim":"inicio"}}`,
		`{"calculos":{"pontos":"mediana"}}`, `{"calculos":{"":"soma"}}`}
	for _, js := range ruins {
		var cfg ConfigVisualizacao
		if err := json.Unmarshal([]byte(js), &cfg); err != nil {
			t.Fatal(err)
		}
		_, err := CriarVisualizacao(t.Context(), s.pool, equipeDoPool(s.pool), s.atendente,
			NovaVisualizacao{Tipo: "tabela", Nome: "Ruim", Dono: &dono, Config: &cfg}, pgtype.UUID{})
		if !ehRegra(err, 422) {
			t.Errorf("config %s: %v, quero 422", js, err)
		}
	}
}
