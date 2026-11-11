package tarefa

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 055-I: o filtro do card não fura tenant nem privado (fuzz como o da 025), o modelo simples nasce, os cards são
// conferidos ao salvar a config do painel e a rota responde 401, 400 e 422.

// restosDoFuzz são cards de cada tipo que consulta, sem o filtro.
func (s *cenarioConsulta) restosDoFuzz() map[string][]string {
	return map[string][]string{
		cardContador: {""},
		cardCarga:    {`,"por":"status"`, `,"por":"tag"`, `,"por":"responsavel"`},
		cardCalculo:  {`,"operacao":"soma","campo":"campo","campoId":"` + s.campos[tipoCampoNumero].String() + `"`, `,"operacao":"media","campo":"tempoLancado"`},
		cardGrafico:  {`,"forma":"barras","por":"prioridade"`, `,"forma":"linhas","por":"tempo","tempo":{"medida":"criadas","periodo":"dia","periodos":7}`},
		cardTempo:    {`,"por":"pessoa","periodo":"semana"`, `,"por":"dia","periodo":"mes"`},
	}
}

// filtroDoFuzz sorteia de 0 a 4 condições válidas ligadas por E ou OU.
func filtroDoFuzz(r *rand.Rand, conds []string) string {
	escolhidas := make([]string, r.IntN(5))
	for i := range escolhidas {
		escolhidas[i] = conds[r.IntN(len(conds))]
	}
	return fmt.Sprintf(`{"ligacao":%q,"condicoes":[%s]}`, []string{"e", "ou"}[r.IntN(2)], strings.Join(escolhidas, ","))
}

func TestCardFuzzNaoVazaTenantNemPrivado(t *testing.T) {
	s := novoCenarioConsulta(t)
	s.exec(t, `INSERT INTO tempo_lancamentos (tenant_id, tarefa_id, usuario_id, inicio, fim, duracao_seg)
		VALUES ($1, $2, $3, now() - interval '3 minutes', now() - interval '1 minute', 120)`, s.c.tenant, s.tarefas["Privada"], s.c.usuario)
	visiveis := map[sessao.Papel]float64{sessao.Atendente: 5, sessao.Admin: 6} // abertas e fechadas que cada um vê
	proibidas := map[sessao.Papel]map[string]bool{
		sessao.Atendente: {"Privada": true, "Bê": true, "Arquivada": true}, sessao.Admin: {"Bê": true, "Arquivada": true},
	}
	r, conds := rand.New(rand.NewPCG(55, 9)), s.condicoesDoFuzz() //nolint:gosec // sorteio reprodutível do teste, não segredo
	restos := s.restosDoFuzz()
	tipos := []string{cardContador, cardCarga, cardCalculo, cardGrafico, cardTempo}
	for i := range 200 {
		quem := []sessao.Identidade{s.atendente, s.c.quem()}[i%2]
		filtro, glob := `,"filtro":`+filtroDoFuzz(r, conds), filtroDoFuzz(r, conds)
		lista := s.dado(t, quem, cardLista, `,"limite":20`+filtro, glob)
		for _, tf := range lista.Tarefas {
			if proibidas[quem.Papel][tf.Descricao] {
				t.Fatalf("filtro %s / %s (%s) trouxe %s", filtro, glob, quem.Papel, tf.Descricao)
			}
		}
		cont := s.dado(t, quem, cardContador, filtro, glob)
		if *cont.Valor != float64(*lista.Total) || *cont.Valor > visiveis[quem.Papel] {
			t.Fatalf("filtro %s / %s (%s): contador %v, lista %d", filtro, glob, quem.Papel, *cont.Valor, *lista.Total)
		}
		tipo := tipos[r.IntN(len(tipos))]
		d := s.dado(t, quem, tipo, restos[tipo][r.IntN(len(restos[tipo]))]+filtro, glob)
		if tipo == cardTempo && quem.Papel == sessao.Atendente {
			conferirTempoDaAtendente(t, d, s.c.usuario.String(), filtro+" / "+glob)
		}
	}
}

// conferirTempoDaAtendente: em nenhum ponto da série vem a chave de quem só lançou na Privada, nem segundo algum dela.
func conferirTempoDaAtendente(t *testing.T, d DadosCard, oculto, filtros string) {
	t.Helper()
	pontos := slices.Clone(d.Serie)
	for _, sr := range d.Series {
		pontos = append(pontos, sr.Pontos...)
	}
	for _, p := range pontos {
		if p.Chave == oculto || p.Valor != 0 {
			t.Fatalf("filtro %s: a atendente viu o tempo da Privada em %+v", filtros, p)
		}
	}
}

func TestPainelNasceComModeloSimples(t *testing.T) {
	s := novoCenarioConsulta(t)
	dono := DonoVisualizacao{Tipo: noLista, ID: s.c.lista.String()}
	v, err := CriarVisualizacao(t.Context(), s.pool, equipeDoPool(s.pool), s.atendente, NovaVisualizacao{Tipo: tipoPainel, Nome: "Painel", Dono: &dono}, pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	var tipos []string
	for _, c := range v.Config.Cards {
		tipos = append(tipos, c.Tipo)
		if !c.consulta() {
			continue
		}
		if _, err := ConsultarCardPainel(t.Context(), s.pool, s.atendente, PedidoCard{No: dono, Card: c}); err != nil {
			t.Errorf("card %s do modelo: %v", c.Titulo, err)
		}
	}
	quer := []string{cardResumoIA, cardContador, cardContador, cardGrafico, cardCarga, cardCarga, cardLista, cardLista}
	if !slices.Equal(tipos, quer) || v.Tipo != tipoPainel {
		t.Fatalf("modelo simples: %v", tipos)
	}
	cfg := ConfigVisualizacao{Cards: []CardPainel{{ID: idCardTeste, Tipo: cardTexto, Titulo: "Nota", Largura: 1, Texto: "Oi"}}}
	v, err = CriarVisualizacao(t.Context(), s.pool, equipeDoPool(s.pool), s.atendente, NovaVisualizacao{Tipo: tipoPainel, Nome: "Meu", Dono: &dono, Config: &cfg}, pgtype.UUID{})
	if err != nil || len(v.Config.Cards) != 1 || v.Config.Cards[0].Texto != "Oi" {
		t.Fatalf("painel com cards fica com os dele: %+v, %v", v.Config.Cards, err)
	}
	if um, outro := ModeloSimplesPainel(), ModeloSimplesPainel(); um[0].ID == outro[0].ID {
		t.Error("o modelo gera ids novos a cada painel")
	}
}

func TestCardsValidadosAoSalvar(t *testing.T) {
	s := novoCenarioConsulta(t)
	dono := DonoVisualizacao{Tipo: noLista, ID: s.c.lista.String()}
	card := func(resto string) string {
		return `{"id":"` + idCardTeste + `","titulo":"Card","largura":1` + resto + `}`
	}
	muitos := make([]string, 25)
	for i := range muitos {
		muitos[i] = strings.Replace(card(`,"tipo":"contador"`), "001\"", fmt.Sprintf("%03d\"", i+100), 1)
	}
	casos := map[string]string{
		"cards":                                 strings.Join(muitos, ","),
		"cards[1].id":                           card(`,"tipo":"contador"`) + "," + card(`,"tipo":"contador"`),
		"cards[0].tipo":                         card(`,"tipo":"relatorio"`),
		"cards[0].largura":                      strings.Replace(card(`,"tipo":"contador"`), `"largura":1`, `"largura":5`, 1),
		"cards[0].titulo":                       strings.Replace(card(`,"tipo":"contador"`), `"Card"`, `"`+strings.Repeat("a", 81)+`"`, 1),
		"cards[0].por":                          card(`,"tipo":"contador","por":"status"`),
		"cards[0].limite":                       card(`,"tipo":"lista","limite":21`),
		"cards[0].url":                          card(`,"tipo":"link","url":"http://x.com","rotulo":"X"`),
		"cards[0].texto":                        card(`,"tipo":"texto","texto":"` + strings.Repeat("a", 2001) + `"`),
		"cards[0].campoId":                      card(`,"tipo":"calculo","operacao":"soma","campo":"campo","campoId":"` + s.campoB.String() + `"`),
		"cards[0].tempo":                        card(`,"tipo":"grafico","forma":"barras","por":"tempo"`),
		"cards[0].tempo.periodos":               card(`,"tipo":"grafico","forma":"barras","por":"tempo","tempo":{"medida":"criadas","periodo":"dia","periodos":13}`),
		"cards[0].filtro.condicoes[0].operador": card(`,"tipo":"contador","filtro":{"ligacao":"e","condicoes":[{"campo":"prazo","operador":"contem","valores":["x"]}]}`),
	}
	casos["cards[0].campoId "] = card(`,"tipo":"calculo","operacao":"soma","campo":"campo","campoId":"` + s.campos[tipoCampoTexto].String() + `"`)
	for caminho, cards := range casos {
		var cfg ConfigVisualizacao
		if err := json.Unmarshal([]byte(`{"cards":[`+cards+`]}`), &cfg); err != nil {
			t.Fatalf("%s: %v", caminho, err)
		}
		_, err := CriarVisualizacao(t.Context(), s.pool, equipeDoPool(s.pool), s.atendente, NovaVisualizacao{Tipo: tipoPainel, Nome: "P", Dono: &dono, Config: &cfg}, pgtype.UUID{})
		if e, ok := errors.AsType[*ErrRegraClickNM](err); !ok || e.Status != 422 || e.Detalhe != strings.TrimSpace(caminho) {
			t.Errorf("%s: %v, quero 422 com o caminho", caminho, err)
		}
	}
}

func TestRotaConsultaCard(t *testing.T) {
	s := novoCenarioConsulta(t)
	h := servidor.New(s.pool, "teste", RotasClickNMCards(sessoesFalsas{"a": s.atendente}, s.pool)...)
	pedir := func(token, corpo string) (int, string) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/clicknm/consulta-card", strings.NewReader(corpo))
		if token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	contador := `{"no":{"tipo":"escritorio"},"card":{"id":"` + idCardTeste + `","tipo":"contador","titulo":"C","largura":1}}`
	if st, _ := pedir("", contador); st != http.StatusUnauthorized {
		t.Errorf("sem sessão: %d, quero 401", st)
	}
	if st, corpo := pedir("a", contador); st != http.StatusOK || corpo != `{"tipo":"valor","valor":4,"unidade":"tarefas","total":4}`+"\n" {
		t.Errorf("contador: %d %s", st, corpo)
	}
	if st, _ := pedir("a", strings.Replace(contador, `"largura":1`, `"largura":1,"extra":1`, 1)); st != http.StatusBadRequest {
		t.Errorf("campo fora do contrato: %d, quero 400", st)
	}
	if st, corpo := pedir("a", strings.Replace(contador, `"contador"`, `"resumo_ia"`, 1)); st != http.StatusUnprocessableEntity || !strings.Contains(corpo, "card.tipo") {
		t.Errorf("resumo_ia: %d %s, quero 422", st, corpo)
	}
	if st, corpo := pedir("a", strings.Replace(contador, `"largura":1`, `"largura":0`, 1)); st != http.StatusUnprocessableEntity || !strings.Contains(corpo, "card.largura") {
		t.Errorf("largura 0: %d %s, quero 422 em card.largura", st, corpo)
	}
	if st, _ := pedir("a", `{"no":{"tipo":"lista","id":"`+s.listaB.String()+`"},"card":{"id":"`+idCardTeste+`","tipo":"contador","titulo":"C","largura":1}}`); st != http.StatusNotFound {
		t.Errorf("lista do tenant B: %d, quero 404", st)
	}
}
