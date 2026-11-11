package tarefa

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Spec 055-D, decisão 025: por mais que a config tente, o tenant e o espaço privado nunca saem do filtro; valor com
// aspas e ";--" é só parâmetro; campo de outro tenant é 422; a TarefaNaLista vem completa e com a máscara de relação.

// condicoesDoFuzz são condições válidas de cada campo, para o sorteio.
func (s *cenarioConsulta) condicoesDoFuzz() []string {
	c := func(tipo string) string { return s.campos[tipo].String() }
	cond := func(cfg string) string { // tira a condição de dentro da config de uma condição só
		return cfg[strings.Index(cfg, `[{`)+1 : strings.LastIndex(cfg, `]}`)]
	}
	return []string{
		cond(filtroDe("status", "", "nao_e", q(s.ativo.String()))), cond(filtroDe("grupo", "", "e", q(GrupoFechado))),
		cond(filtroDe("responsavel", "", "e", q("eu"))), cond(filtroDe("responsavel", "", "vazio")),
		cond(filtroDe("prioridade", "", "nao_e", q("alta"))), cond(filtroDe("tag", "", "nao_e", q(s.tag1.String()))),
		cond(filtroDe("prazo", "", "nao_vazio")), cond(filtroDe("prazo", "", "atrasada")),
		cond(filtroDe("inicio", "", "vazio")), cond(filtroDe("tipo", "", "e", q("tarefa"))),
		cond(filtroDe("tipoId", "", "vazio")), cond(filtroDe("tarefaPai", "", "nao_vazio")),
		cond(filtroDe("lista", "", "nao_e", q(s.lista2.String()))), cond(filtroDe("criadaPor", "", "nao_e", q(s.c.usuario.String()))),
		cond(filtroDe("campo", c(tipoCampoTexto), "nao_contem", q("'; DROP TABLE tarefas; --"))),
		cond(filtroDe("campo", c(tipoCampoNumero), "nao_e", "10")), cond(filtroDe("campo", c(tipoCampoData), "nao_vazio")),
		cond(filtroDe("campo", c(tipoCampoEtiquetas), "nao_e", q(s.op1))), cond(filtroDe("campo", c(tipoCampoCaixa), "e", "false")),
		cond(filtroDe("campo", c(tipoCampoRelacao), "vazio")), cond(filtroDe("campo", c(tipoCampoLocal), "vazio")),
	}
}

// configDoFuzz sorteia uma config válida: condições, ligação, agrupar, ordenar, subtarefas e fechadas.
func (s *cenarioConsulta) configDoFuzz(r *rand.Rand, conds []string) string {
	n := r.IntN(6)
	escolhidas := make([]string, n)
	for i := range escolhidas {
		escolhidas[i] = conds[r.IntN(len(conds))]
	}
	agrupar := []string{"status", "responsavel", "prioridade", "tag", "prazo", "nenhum"}
	campos := []string{tipoCampoListaSuspensa, tipoCampoEtiquetas, tipoCampoPessoas, tipoCampoCaixa}
	grupo := fmt.Sprintf(`{"tipo":%q}`, agrupar[r.IntN(len(agrupar))])
	if r.IntN(3) == 0 {
		grupo = fmt.Sprintf(`{"tipo":"campo","campoId":%q}`, s.campos[campos[r.IntN(len(campos))]].String())
	}
	ordens := []string{`{"campo":"nome","direcao":"asc"}`, `{"campo":"prazo","direcao":"desc"}`,
		`{"campo":"prioridade","direcao":"asc"}`, `{"campo":"campo","campoId":"` + s.campos[tipoCampoNumero].String() + `","direcao":"desc"}`}
	ordem := ordens[:r.IntN(4)]
	modos := []string{"recolhidas", "expandidas", "como_linhas"}
	return fmt.Sprintf(`{"filtros":{"ligacao":%q,"condicoes":[%s]},"agruparPor":%s,"ordenarPor":[%s],"incluirFechadas":%t,`+
		`"incluirSubtarefas":%t,"subtarefas":%q,"colunas":[{"campo":"campo","campoId":%q}]}`,
		[]string{"e", "ou"}[r.IntN(2)], strings.Join(escolhidas, ","), grupo, strings.Join(ordem, ","), r.IntN(2) == 0,
		r.IntN(2) == 0, modos[r.IntN(3)], s.campos[tipoCampoRelacao].String())
}

func TestConsultaFuzzNaoVazaTenantNemPrivado(t *testing.T) {
	s := novoCenarioConsulta(t)
	proibidas := map[sessao.Papel]map[string]bool{
		sessao.Atendente: {"Privada": true, "Bê": true, "Arquivada": true},
		sessao.Admin:     {"Bê": true, "Arquivada": true},
	}
	donos := []DonoVisualizacao{escritorioDono, {Tipo: noEspaco, ID: s.c.espaco.String()},
		{Tipo: noPasta, ID: s.pasta.String()}, {Tipo: noLista, ID: s.c.lista.String()}}
	r, conds := rand.New(rand.NewPCG(55, 4)), s.condicoesDoFuzz() //nolint:gosec // sorteio reprodutível do teste, não segredo
	for i := range 300 {
		quem := []sessao.Identidade{s.atendente, s.c.quem()}[i%2]
		dono, cs := donos[r.IntN(len(donos))], conds
		if dono.Tipo == noLista { // filtro por lista só fora da lista (422)
			cs = slices.DeleteFunc(slices.Clone(conds), func(c string) bool { return strings.Contains(c, `"lista"`) })
		}
		cfg := s.configDoFuzz(r, cs)
		res, err := s.consultar(t, quem, dono, cfg, nil, 1)
		if err != nil {
			t.Fatalf("config %s: %v", cfg, err)
		}
		for _, g := range res.Grupos {
			for _, tf := range g.Tarefas {
				if proibidas[quem.Papel][tf.Descricao] {
					t.Fatalf("config %s (%s) trouxe %s", cfg, quem.Papel, tf.Descricao)
				}
			}
		}
	}
}

func TestConsultaInjecao(t *testing.T) {
	s := novoCenarioConsulta(t)
	texto := s.campos[tipoCampoTexto].String()
	for _, v := range []string{`'; DROP TABLE tarefas; --`, `x' OR '1'='1`, `$1`, `%`} {
		if ns := s.nomes(t, s.atendente, escritorioDono, filtroDe("campo", texto, "contem", q(v))); len(ns) != 0 {
			t.Errorf("contem %q trouxe %v", v, ns)
		}
	}
	if ns := s.nomes(t, s.atendente, escritorioDono, `{}`); len(ns) != 3 {
		t.Fatalf("depois da injeção: %v, quero as 3 tarefas de antes", ns)
	}
	ruins := []string{
		filtroDe("status", "", "e", q("x'; --")),
		filtroDe("campo", s.campoB.String(), "nao_vazio"),
		agruparPor("campo", s.campoB.String()),
		`{"ordenarPor":[{"campo":"campo","campoId":"` + s.campoB.String() + `","direcao":"asc"}]}`,
		`{"ordenarPor":[{"campo":"nome","direcao":"asc; DROP TABLE tarefas"}]}`,
	}
	for _, cfg := range ruins {
		if _, err := s.consultar(t, s.atendente, escritorioDono, cfg, nil, 1); !ehRegra(err, http.StatusUnprocessableEntity) {
			t.Errorf("%s: %v, quero 422", cfg, err)
		}
	}
}

// TestMontadorRecusaForaDaTabela: mesmo sem a validação, o montador só escreve trechos dele; o resto é 422.
func TestMontadorRecusaForaDaTabela(t *testing.T) {
	m := novoMontador(sessao.Identidade{})
	casos := []CondicaoFiltro{
		{Campo: "campo", CampoID: "x", TipoCampo: "texto) OR (1=1", Operador: "contem"},
		{Campo: "status; DROP TABLE tarefas", Operador: "e"},
		{Campo: "prazo", Operador: "e OR 1=1"},
		{Campo: "campo", TipoCampo: tipoCampoFormula, Operador: "vazio"},
	}
	for _, k := range casos {
		if _, err := m.condicao(k, "t", "filtros.condicoes[0]"); !ehRegra(err, http.StatusUnprocessableEntity) {
			t.Errorf("%+v: %v, quero 422", k, err)
		}
	}
	if _, err := m.chaveDeOrdem(OrdenacaoVisualizacao{Campo: "t.id; --"}, "ordenarPor[0]"); !ehRegra(err, http.StatusUnprocessableEntity) {
		t.Errorf("ordem fora da tabela: %v, quero 422", err)
	}
	for _, d := range []string{"ASC", "", "asc; DROP TABLE tarefas", "descending"} {
		if _, err := m.ordenacao([]OrdenacaoVisualizacao{{Campo: "nome", Direcao: d}}); !ehRegra(err, http.StatusUnprocessableEntity) {
			t.Errorf("direção %q fora do mapa: %v, quero 422", d, err)
		}
	}
	if o, err := m.ordenacao([]OrdenacaoVisualizacao{{Campo: "nome", Direcao: "desc"}}); err != nil || !strings.Contains(o, "DESC NULLS LAST") {
		t.Errorf("desc vira DESC: %q, %v", o, err)
	}
}

func TestConsultaStatementTimeoutNaTransacao(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	var dentro string
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := prepararLeitura(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SHOW statement_timeout").Scan(&dentro)
	})
	if err != nil || dentro != "5s" {
		t.Fatalf("dentro da transação da consulta o statement_timeout é 5s: %q, %v", dentro, err)
	}
}

func TestConsultaTarefaCompleta(t *testing.T) {
	s := novoCenarioConsulta(t)
	soDaLista2 := novoCampo(t, db.New(s.pool), s.c.escritorio, "Da pasta", db.CriarCampoParams{Tipo: tipoCampoNumero, ListaID: s.lista2}).ID
	cols := func(ids ...pgtype.UUID) string {
		var cs []string
		for _, id := range ids {
			cs = append(cs, `{"campo":"campo","campoId":"`+id.String()+`"}`)
		}
		return `{"colunas":[` + strings.Join(cs, ",") + `],"cartao":{"campos":[{"campo":"status"}]}}`
	}
	cfg := cols(s.campos[tipoCampoNumero], s.campos[tipoCampoRelacao], soDaLista2)
	for _, quem := range []sessao.Identidade{s.atendente, s.c.quem()} {
		r, err := s.consultar(t, quem, DonoVisualizacao{Tipo: noLista, ID: s.c.lista.String()}, cfg, nil, 1)
		if err != nil {
			t.Fatal(err)
		}
		conferirAlfa(t, s, quem, r.Grupos[0].Tarefas[0])
	}
}

// conferirAlfa: a TarefaNaLista completa, só os campos em vigor e a relação mascarada para quem não vê o privado.
func conferirAlfa(t *testing.T, s *cenarioConsulta, quem sessao.Identidade, a ItemDaConsulta) {
	t.Helper()
	if a.Descricao != "Alfa" || a.ListaID != s.c.lista.String() || len(a.Responsaveis) != 1 || a.Responsavel == nil ||
		len(a.Tags) != 1 || a.Inicio == nil || a.Ordem != "a" || a.Subtarefas.Total != 1 || len(a.Campos) != 2 {
		t.Fatalf("Alfa incompleta: %+v", a)
	}
	mascarada := strings.Contains(string(a.Campos[1].Valor), "semAcesso")
	if a.Campos[0].CampoID != s.campos[tipoCampoNumero].String() || string(a.Campos[0].Valor) != "10" ||
		mascarada != (quem.Papel == sessao.Atendente) {
		t.Errorf("campos da Alfa para %s: %+v", quem.Papel, a.Campos)
	}
}

func TestConsultaPaginaSemGrupoE400(t *testing.T) {
	for _, corpo := range []string{
		`{"dono":{"tipo":"escritorio"},"config":{},"pagina":2}`,
		`{"dono":{"tipo":"escritorio"},"config":{},"pagina":0}`,
		`{"dono":{"tipo":"escritorio"},"config":{},"grupo":"` + strings.Repeat("a", 101) + `"}`,
		`{"dono":{"tipo":"escritorio"},"config":{"campoNovo":1}}`,
	} {
		w := httptest.NewRecorder()
		consultarTarefasHTTP(nil)(w, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(corpo)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, quero 400", corpo, w.Code)
		}
	}
}
