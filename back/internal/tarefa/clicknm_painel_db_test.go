package tarefa

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 055-I: cada tipo de card contra o Postgres, no cenário da consulta (055-D). A atendente vê no escritório Alfa,
// Bravo, Delta e Sub abertas e Charlie fechada; o admin vê também a Privada; a Arquivada e a Bê nunca.

const idCardTeste = "0198a0f0-0000-4000-8000-000000000001"

// card roda a consulta-card com o card em JSON (sem id, tipo e título, que entram aqui).
func (s *cenarioConsulta) card(t *testing.T, quem sessao.Identidade, dono DonoVisualizacao, tipo, resto, global string) (DadosCard, error) {
	t.Helper()
	corpo := `{"id":"` + idCardTeste + `","tipo":"` + tipo + `","titulo":"Card","largura":2` + resto + `}`
	var p PedidoCard
	if err := json.Unmarshal([]byte(corpo), &p.Card); err != nil {
		t.Fatalf("card %s: %v", corpo, err)
	}
	if global != "" {
		if err := json.Unmarshal([]byte(global), &p.FiltroGlobal); err != nil {
			t.Fatalf("filtro global %s: %v", global, err)
		}
	}
	p.No = dono
	return ConsultarCardPainel(t.Context(), s.pool, quem, p)
}

func (s *cenarioConsulta) dado(t *testing.T, quem sessao.Identidade, tipo, resto, global string) DadosCard {
	t.Helper()
	d, err := s.card(t, quem, escritorioDono, tipo, resto, global)
	if err != nil {
		t.Fatalf("card %s %s: %v", tipo, resto, err)
	}
	return d
}

// filtroCard é o "filtro" de um card com uma condição.
func filtroCard(campo, op string, valores ...string) string {
	return `,"filtro":` + strings.TrimSuffix(strings.TrimPrefix(filtroDe(campo, "", op, valores...), `{"filtros":`), "}")
}

func TestCardContador(t *testing.T) {
	s := novoCenarioConsulta(t)
	casos := []struct {
		quem        sessao.Identidade
		resto, glob string
		quer        float64
	}{
		{s.atendente, "", "", 4},
		{s.c.quem(), "", "", 5},
		{s.atendente, filtroCard("responsavel", "vazio"), "", 1},
		{s.atendente, filtroCard("grupo", "e", q(GrupoAtivo)), "", 1},
		{s.atendente, filtroCard("grupo", "e", q(GrupoFechado)), "", 1},
		{s.atendente, filtroCard("prioridade", "e", q("alta")), `{"ligacao":"e","condicoes":[{"campo":"responsavel","operador":"vazio"}]}`, 0},
		{s.atendente, filtroCard("prioridade", "e", q("media")), `{"ligacao":"e","condicoes":[{"campo":"responsavel","operador":"vazio"}]}`, 1},
	}
	for _, k := range casos {
		d := s.dado(t, k.quem, cardContador, k.resto, k.glob)
		if d.Tipo != dadoValor || d.Valor == nil || *d.Valor != k.quer || d.Unidade != "tarefas" {
			t.Errorf("contador %s %s: %+v, quero %v", k.resto, k.glob, d, k.quer)
		}
	}
}

func TestCardCargaEGraficoPorCategoria(t *testing.T) {
	s := novoCenarioConsulta(t)
	d := s.dado(t, s.atendente, cardCarga, `,"por":"prioridade"`, "")
	if len(d.Serie) != 4 || d.Serie[0].Chave != "urgente" || d.Serie[3].Chave != "baixa" || d.Serie[0].Valor != 1 {
		t.Errorf("carga por prioridade: %+v", d.Serie)
	}
	d = s.dado(t, s.atendente, cardGrafico, `,"forma":"pizza","por":"responsavel"`, "")
	porChave := map[string]float64{}
	for _, p := range d.Serie {
		porChave[p.Chave] = p.Valor
	}
	if d.Tipo != dadoSerie || porChave[s.outra.UsuarioID.String()] != 2 || porChave[s.c.usuario.String()] != 1 ||
		porChave[chaveVazio] != 1 || d.Serie[len(d.Serie)-1].Chave != chaveVazio {
		t.Errorf("gráfico por responsável: %+v", d.Serie)
	}
	d = s.dado(t, s.atendente, cardCarga, `,"por":"tag"`, "")
	if len(d.Serie) != 3 || d.Serie[0].Cor != "#112233" {
		t.Errorf("carga por tag (Urgente, Cliente e vazio): %+v", d.Serie)
	}
	if d = s.dado(t, s.atendente, cardCarga, `,"por":"status"`, ""); len(d.Serie) != 2 || d.Serie[0].Rotulo == "" {
		t.Errorf("carga por status (aberto e ativo, sem a fechada): %+v", d.Serie)
	}
}

func TestCardLista(t *testing.T) {
	s := novoCenarioConsulta(t)
	glob := `{"ligacao":"ou","condicoes":[{"campo":"prazo","operador":"atrasada"},{"campo":"prazo","operador":"hoje"}]}`
	d := s.dado(t, s.atendente, cardLista, `,"limite":1,"ordenar":[{"campo":"prazo","direcao":"asc"}]`, glob)
	if d.Tipo != dadoTarefas || d.Total == nil || *d.Total != 2 || len(d.Tarefas) != 1 || d.Tarefas[0].Descricao != "Alfa" ||
		d.Tarefas[0].Responsavel == nil || len(d.Tarefas[0].Tags) != 1 {
		t.Fatalf("lista vencendo e atrasadas: %+v", d)
	}
	vazio := s.dado(t, s.atendente, cardLista, `,"limite":5`+filtroCard("prioridade", "e", q("alta")), `{"ligacao":"e","condicoes":[{"campo":"prioridade","operador":"e","valores":["baixa"]}]}`)
	b, _ := json.Marshal(vazio)
	if string(b) != `{"tipo":"tarefas","total":0,"tarefas":[]}` {
		t.Errorf("lista vazia no JSON: %s", b)
	}
}

func TestCardCalculo(t *testing.T) {
	s := novoCenarioConsulta(t)
	s.exec(t, `UPDATE tarefas SET estimativa_min = 30, pontos = 3 WHERE id = $1`, s.tarefas["Alfa"])
	s.exec(t, `UPDATE tarefas SET estimativa_min = 90 WHERE id = $1`, s.tarefas["Bravo"])
	s.exec(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg)
		VALUES ($1, $2, $3, now() - interval '3 minutes', now() - interval '1 minute', 120)`, s.c.tenant, s.tarefas["Alfa"], s.c.usuario)
	num, moeda := s.campos[tipoCampoNumero].String(), s.campos[tipoCampoMoeda].String()
	casos := []struct {
		resto, unidade string
		valor          float64
		total          int64
	}{
		{`,"operacao":"soma","campo":"estimativa"`, "minutos", 120, 2},
		{`,"operacao":"media","campo":"estimativa"`, "minutos", 60, 2},
		{`,"operacao":"maximo","campo":"pontos"`, "pontos", 3, 1},
		{`,"operacao":"soma","campo":"tempoLancado"`, "segundos", 120, 1},
		{`,"operacao":"soma","campo":"campo","campoId":"` + num + `"`, "numero", 35, 3},
		{`,"operacao":"minimo","campo":"campo","campoId":"` + num + `"`, "numero", 5, 3},
		{`,"operacao":"soma","campo":"campo","campoId":"` + moeda + `"`, "moeda", 1500, 1},
		{`,"operacao":"media","campo":"pontos"` + filtroCard("prioridade", "e", q("baixa")), "pontos", 0, 0},
	}
	for _, k := range casos {
		d := s.dado(t, s.atendente, cardCalculo, k.resto, "")
		if d.Valor == nil || *d.Valor != k.valor || d.Unidade != k.unidade || d.Total == nil || *d.Total != k.total {
			t.Errorf("cálculo %s: %+v (valor %v), quero %v de %d", k.resto, d, d.Valor, k.valor, k.total)
		}
		if (k.unidade == "moeda") != (d.Moeda == "BRL") {
			t.Errorf("cálculo %s: moeda %q", k.resto, d.Moeda)
		}
	}
}

func TestCardGraficoNoTempo(t *testing.T) {
	s := novoCenarioConsulta(t)
	d := s.dado(t, s.atendente, cardGrafico, `,"forma":"linhas","por":"tempo","tempo":{"medida":"criadas","periodo":"dia","periodos":3}`, "")
	if d.Tipo != dadoSeries || len(d.Series) != 1 || len(d.Series[0].Pontos) != 3 || d.Series[0].Chave != "criadas" {
		t.Fatalf("criadas por dia: %+v", d)
	}
	if p := d.Series[0].Pontos; p[0].Valor != 0 || p[2].Valor != 5 || len(p[2].Chave) != 10 {
		t.Errorf("criadas: hoje 5 (com a fechada), antes 0: %+v", p)
	}
	d = s.dado(t, s.c.quem(), cardGrafico, `,"forma":"bateria","por":"tempo","tempo":{"medida":"concluidas","periodo":"semana","periodos":12}`, "")
	if p := d.Series[0].Pontos; len(p) != 12 || p[11].Valor != 1 || p[10].Valor != 0 {
		t.Errorf("concluídas por semana: %+v", p)
	}
}

func TestCardTempo(t *testing.T) {
	s := novoCenarioConsulta(t)
	lancar := func(tarefa string, quem sessao.Identidade, seg int) {
		s.exec(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg)
			VALUES ($1, $2, $3, now() - make_interval(secs => $4 + 60), now() - interval '1 minute', $4)`,
			s.c.tenant, s.tarefas[tarefa], quem.UsuarioID, seg)
	}
	lancar("Alfa", s.atendente, 120)
	lancar("Charlie", s.atendente, 60)
	lancar("Privada", s.c.quem(), 600)
	d := s.dado(t, s.atendente, cardTempo, `,"por":"pessoa","periodo":"semana"`, "")
	if len(d.Serie) != 1 || d.Serie[0].Chave != s.atendente.UsuarioID.String() || d.Serie[0].Valor != 180 || d.Serie[0].Rotulo != "Bia" {
		t.Errorf("tempo por pessoa (sem a Privada): %+v", d.Serie)
	}
	if d = s.dado(t, s.c.quem(), cardTempo, `,"por":"pessoa","periodo":"mes"`, ""); len(d.Serie) != 2 || d.Serie[0].Valor != 600 {
		t.Errorf("tempo por pessoa do admin: %+v", d.Serie)
	}
	d = s.dado(t, s.atendente, cardTempo, `,"por":"dia","periodo":"semana"`, "")
	soma := 0.0
	for _, p := range d.Serie {
		soma += p.Valor
	}
	if len(d.Serie) != 7 || soma != 180 {
		t.Errorf("tempo por dia na semana: %+v", d.Serie)
	}
	if d = s.dado(t, s.atendente, cardTempo, `,"por":"dia","periodo":"mes"`, ""); len(d.Serie) < 28 || len(d.Serie) > 31 {
		t.Errorf("tempo por dia no mês: %d dias", len(d.Serie))
	}
}

func TestCardQueNaoConsultaETenant(t *testing.T) {
	s := novoCenarioConsulta(t)
	for tipo, resto := range map[string]string{cardTexto: `,"texto":"Oi"`, cardLink: `,"url":"https://x.com","rotulo":"X"`, cardResumoIA: ""} {
		if _, err := s.card(t, s.atendente, escritorioDono, tipo, resto, ""); !ehRegra(err, http.StatusUnprocessableEntity) {
			t.Errorf("%s: %v, quero 422", tipo, err)
		}
	}
	for _, d := range []DonoVisualizacao{{Tipo: noLista, ID: s.listaB.String()}, {Tipo: noLista, ID: s.listaPriv.String()}} {
		if _, err := s.card(t, s.atendente, d, cardContador, "", ""); !errors.Is(err, ErrNoNaoEncontrado) {
			t.Errorf("nó %v: %v, quero 404", d, err)
		}
	}
	_, err := s.card(t, s.atendente, escritorioDono, cardCalculo, `,"operacao":"soma","campo":"campo","campoId":"`+s.campoB.String()+`"`, "")
	if e, ok := errors.AsType[*ErrRegraClickNM](err); !ok || e.Status != 422 || e.Detalhe != "card.campoId" {
		t.Errorf("campo do tenant B: %v, quero 422 em card.campoId", err)
	}
	d := s.dado(t, s.atendente, cardContador, "", "")
	if *d.Valor != 4 {
		t.Errorf("a lista do card só traz o tenant A: %v", *d.Valor)
	}
}

// O card tempo compara l.inicio cru com o começo do período já em instante (São Paulo), o que deixa o índice
// (tenant_id, inicio) servir: o lançamento no primeiro segundo do mês entra, o do último segundo do anterior não.
func TestCardTempoLimiteDoPeriodoEIndice(t *testing.T) {
	s := novoCenarioConsulta(t)
	inicioMes := `(date_trunc('month', now() AT TIME ZONE '` + fusoClickNM + `') AT TIME ZONE '` + fusoClickNM + `')`
	for _, desloc := range []string{"interval '0'", "interval '-1 second'"} {
		s.exec(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg)
			VALUES ($1, $2, $3, `+inicioMes+` + `+desloc+`, `+inicioMes+` + `+desloc+` + interval '1 minute', 60)`,
			s.c.tenant, s.tarefas["Alfa"], s.atendente.UsuarioID)
	}
	d := s.dado(t, s.atendente, cardTempo, `,"por":"pessoa","periodo":"mes"`, "")
	if len(d.Serie) != 1 || d.Serie[0].Valor != 60 {
		t.Fatalf("limite do mês em São Paulo: %+v", d.Serie)
	}
	var plano strings.Builder
	linhas, err := s.pool.Query(t.Context(), `EXPLAIN SELECT sum(l.duracao_seg) FROM `+lancamentosDoCard("true", "month"), s.c.tenant)
	if err != nil {
		t.Fatal(err)
	}
	for linhas.Next() {
		var l string
		if err := linhas.Scan(&l); err != nil {
			t.Fatal(err)
		}
		plano.WriteString(l + "\n")
	}
	// a coluna crua no predicado é o que deixa o índice servir; com poucas linhas o planejador escolhe o que quiser
	cru := strings.Contains(plano.String(), "(inicio >= (") && strings.Contains(plano.String(), "(inicio < (") &&
		!strings.Contains(plano.String(), "inicio AT TIME ZONE")
	if linhas.Err() != nil || !cru {
		t.Fatalf("o card tempo embrulha l.inicio e não pode usar o índice do período (%v):\n%s", linhas.Err(), plano.String())
	}
}
