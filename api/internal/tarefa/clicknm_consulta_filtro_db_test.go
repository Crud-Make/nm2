package tarefa

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-D, decisão 025: cada operador de cada campo (fixo e personalizado) contra o Postgres, e o E e o OU.

var tiposDoCenario = []string{TipoCampoTexto, TipoCampoTextoLongo, TipoCampoEmail, TipoCampoTelefone, TipoCampoURL,
	TipoCampoNumero, TipoCampoMoeda, TipoCampoAvaliacao, TipoCampoProgresso, TipoCampoData, TipoCampoListaSuspensa,
	TipoCampoEtiquetas, TipoCampoPessoas, TipoCampoRelacao, TipoCampoCaixa, TipoCampoArquivos, TipoCampoLocal}

func (s *cenarioConsulta) semearCampos(t *testing.T) {
	t.Helper()
	s.op1, s.op2 = "0198a0f0-0000-7000-8000-000000000001", "0198a0f0-0000-7000-8000-000000000002"
	opcoes := fmt.Sprintf(`{"opcoes":[{"id":%q,"nome":"Um","cor":"#ff0000"},{"id":%q,"nome":"Dois","cor":"#00ff00"}]}`, s.op1, s.op2)
	for _, tipo := range tiposDoCenario {
		cfg := `{}`
		switch tipo {
		case TipoCampoListaSuspensa, TipoCampoEtiquetas:
			cfg = opcoes
		case TipoCampoPessoas:
			cfg = `{"varias":true}`
		case TipoCampoProgresso:
			cfg = `{"modo":"manual"}`
		}
		s.campos[tipo] = novoCampo(t, db.New(s.pool), s.c.escritorio, "Campo "+tipo, db.CriarCampoParams{Tipo: tipo,
			Config: []byte(cfg), EspacoID: s.c.espaco}).ID
	}
}

func (s *cenarioConsulta) semearValores(t *testing.T) {
	t.Helper()
	q, e := db.New(s.pool), s.c.escritorio
	dia := func(d int) string {
		return fmt.Sprintf(`{"data":%q,"comHora":false}`, diaSP(d).UTC().Format(time.RFC3339))
	}
	valores := map[string]map[string]string{
		"Alfa": {TipoCampoTexto: `"Contrato 'X'; --"`, TipoCampoTextoLongo: `"longo"`, TipoCampoEmail: `"a@b.com"`,
			TipoCampoTelefone: `"+5511999999999"`, TipoCampoURL: `"https://x.com"`, TipoCampoNumero: `10`,
			TipoCampoMoeda: `1500`, TipoCampoAvaliacao: `4`, TipoCampoProgresso: `50`, TipoCampoData: dia(0),
			TipoCampoListaSuspensa: `"` + s.op1 + `"`, TipoCampoEtiquetas: `["` + s.op1 + `","` + s.op2 + `"]`,
			TipoCampoPessoas: `["` + s.outra.UsuarioID.String() + `"]`, TipoCampoCaixa: `true`,
			TipoCampoRelacao: `["` + s.tarefas["Privada"].String() + `"]`, TipoCampoLocal: `{"endereco":"Rua A"}`,
			TipoCampoArquivos: `["0198a0f0-0000-7000-8000-0000000000aa"]`},
		"Bravo": {TipoCampoTexto: `"Outro"`, TipoCampoNumero: `5`, TipoCampoData: dia(-2),
			TipoCampoListaSuspensa: `"` + s.op2 + `"`, TipoCampoEtiquetas: `["` + s.op2 + `"]`, TipoCampoCaixa: `false`},
		"Delta": {TipoCampoNumero: `20`},
	}
	for nome, vs := range valores {
		for tipo, v := range vs {
			gravarValor(t, q, e, s.tarefas[nome], s.campos[tipo], v)
		}
	}
}

// filtroDe é a config com uma condição.
func filtroDe(campo, campoID, op string, valores ...string) string {
	id := ""
	if campoID != "" {
		id = fmt.Sprintf(`,"campoId":%q`, campoID)
	}
	return fmt.Sprintf(`{"filtros":{"ligacao":"e","condicoes":[{"campo":%q%s,"operador":%q,"valores":[%s]}]}}`,
		campo, id, op, strings.Join(valores, ","))
}

func q(s string) string { return fmt.Sprintf("%q", s) }

func diaRFC(d int) string { return q(diaSP(d).UTC().Format(time.RFC3339)) }

type casoFiltro struct {
	cfg  string
	quer []string
}

func conferirFiltros(t *testing.T, s *cenarioConsulta, casos []casoFiltro) {
	t.Helper()
	for _, k := range casos {
		if got := s.nomes(t, s.c.quem(), escritorioDono, k.cfg); !slices.Equal(got, k.quer) {
			t.Errorf("%s: %v, quero %v", k.cfg, got, k.quer)
		}
	}
}

func TestConsultaFiltrosFixos(t *testing.T) {
	s := novoCenarioConsulta(t)
	id := func(u pgtype.UUID) string { return q(u.String()) }
	todos := []string{"Alfa", "Bravo", "Delta", "Privada"}
	conferirFiltros(t, s, []casoFiltro{
		{filtroDe("status", "", "e", id(s.ativo)), []string{"Bravo"}},
		{filtroDe("status", "", "nao_e", id(s.ativo)), []string{"Alfa", "Delta", "Privada"}},
		{filtroDe("grupo", "", "e", q(GrupoAtivo)), []string{"Bravo"}},
		{filtroDe("grupo", "", "nao_e", q(GrupoAtivo)), []string{"Alfa", "Delta", "Privada"}},
		{filtroDe("responsavel", "", "e", q("eu")), []string{"Alfa"}},
		{filtroDe("responsavel", "", "nao_e", id(s.outra.UsuarioID)), []string{"Alfa", "Delta", "Privada"}},
		{filtroDe("responsavel", "", "vazio"), []string{"Delta", "Privada"}},
		{filtroDe("responsavel", "", "nao_vazio"), []string{"Alfa", "Bravo"}},
		{filtroDe("prioridade", "", "e", q("urgente"), q("alta")), []string{"Alfa", "Bravo"}},
		{filtroDe("prioridade", "", "nao_e", q("media")), []string{"Alfa", "Bravo"}},
		{filtroDe("tag", "", "e", id(s.tag1)), []string{"Alfa"}},
		{filtroDe("tag", "", "nao_e", id(s.tag1)), []string{"Bravo", "Delta", "Privada"}},
		{filtroDe("tag", "", "vazio"), []string{"Delta", "Privada"}},
		{filtroDe("tag", "", "nao_vazio"), []string{"Alfa", "Bravo"}},
		{filtroDe("prazo", "", "antes", diaRFC(-1)), []string{}},
		{filtroDe("prazo", "", "antes", diaRFC(0)), []string{"Alfa"}},
		{filtroDe("prazo", "", "depois", diaRFC(0)), []string{"Delta"}},
		{filtroDe("prazo", "", "entre", diaRFC(1), diaRFC(-1)), []string{"Alfa", "Bravo"}},
		{filtroDe("prazo", "", "hoje"), []string{"Bravo"}},
		{filtroDe("prazo", "", "atrasada"), []string{"Alfa"}},
		{filtroDe("prazo", "", "vazio"), []string{"Privada"}},
		{filtroDe("prazo", "", "nao_vazio"), []string{"Alfa", "Bravo", "Delta"}},
		{filtroDe("inicio", "", "antes", diaRFC(0)), []string{"Alfa"}},
		{filtroDe("inicio", "", "vazio"), []string{"Bravo", "Delta", "Privada"}},
		{filtroDe("tipo", "", "e", q("tarefa")), todos},
		{filtroDe("tipo", "", "nao_e", q("tarefa")), []string{}},
		{filtroDe("tipoId", "", "vazio"), todos},
		{filtroDe("criadaPor", "", "e", id(s.c.usuario)), todos},
		{filtroDe("criadaPor", "", "nao_e", id(s.c.usuario)), []string{}},
		{filtroDe("tarefaPai", "", "vazio"), todos},
		{filtroDe("lista", "", "e", id(s.lista2)), []string{"Delta"}},
		{filtroDe("lista", "", "nao_e", id(s.lista2)), []string{"Alfa", "Bravo", "Privada"}},
	})
	esta := s.nomes(t, s.c.quem(), escritorioDono, filtroDe("prazo", "", "esta_semana"))
	if !slices.Contains(esta, "Bravo") || slices.Contains(esta, "Delta") {
		t.Errorf("prazo esta_semana: %v, quero com Bravo e sem Delta", esta)
	}
}

func TestConsultaFiltrosDeCampo(t *testing.T) {
	s := novoCenarioConsulta(t)
	c := func(tipo string) string { return s.campos[tipo].String() }
	sem := func(nomes ...string) []string {
		return slices.DeleteFunc([]string{"Alfa", "Bravo", "Delta", "Privada"}, func(n string) bool { return slices.Contains(nomes, n) })
	}
	casos := []casoFiltro{
		{filtroDe("campo", c(TipoCampoTexto), "contem", q("'x'; --")), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoTexto), "nao_contem", q("contrato")), sem("Alfa")},
		{filtroDe("campo", c(TipoCampoTexto), "vazio"), []string{"Delta", "Privada"}},
		{filtroDe("campo", c(TipoCampoTexto), "nao_vazio"), []string{"Alfa", "Bravo"}},
		{filtroDe("campo", c(TipoCampoNumero), "e", "10", "20"), []string{"Alfa", "Delta"}},
		{filtroDe("campo", c(TipoCampoNumero), "nao_e", "10"), sem("Alfa")},
		{filtroDe("campo", c(TipoCampoNumero), "maior", "5"), []string{"Alfa", "Delta"}},
		{filtroDe("campo", c(TipoCampoNumero), "menor", "10"), []string{"Bravo"}},
		{filtroDe("campo", c(TipoCampoNumero), "entre", "20", "6"), []string{"Alfa", "Delta"}},
		{filtroDe("campo", c(TipoCampoNumero), "vazio"), []string{"Privada"}},
		{filtroDe("campo", c(TipoCampoData), "hoje"), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoData), "atrasada"), []string{"Bravo"}},
		{filtroDe("campo", c(TipoCampoData), "antes", diaRFC(-1)), []string{"Bravo"}},
		{filtroDe("campo", c(TipoCampoData), "depois", diaRFC(-1)), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoData), "entre", diaRFC(-3), diaRFC(-1)), []string{"Bravo"}},
		{filtroDe("campo", c(TipoCampoListaSuspensa), "e", q(s.op1)), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoListaSuspensa), "nao_e", q(s.op1)), sem("Alfa")},
		{filtroDe("campo", c(TipoCampoEtiquetas), "e", q(s.op2)), []string{"Alfa", "Bravo"}},
		{filtroDe("campo", c(TipoCampoEtiquetas), "nao_e", q(s.op1)), sem("Alfa")},
		{filtroDe("campo", c(TipoCampoPessoas), "e", q(s.outra.UsuarioID.String())), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoRelacao), "nao_vazio"), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoCaixa), "e", "true"), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoCaixa), "e", "false"), sem("Alfa")},
		{filtroDe("campo", c(TipoCampoArquivos), "nao_vazio"), []string{"Alfa"}},
		{filtroDe("campo", c(TipoCampoLocal), "vazio"), sem("Alfa")},
	}
	for _, tipo := range []string{TipoCampoTextoLongo, TipoCampoEmail, TipoCampoTelefone, TipoCampoURL} {
		casos = append(casos, casoFiltro{filtroDe("campo", c(tipo), "nao_vazio"), []string{"Alfa"}})
	}
	for _, tipo := range []string{TipoCampoMoeda, TipoCampoAvaliacao, TipoCampoProgresso} {
		casos = append(casos, casoFiltro{filtroDe("campo", c(tipo), "maior", "1"), []string{"Alfa"}})
	}
	conferirFiltros(t, s, casos)
}

func TestConsultaFiltrosEOu(t *testing.T) {
	s := novoCenarioConsulta(t)
	duas := func(ligacao string) string {
		return `{"filtros":{"ligacao":"` + ligacao + `","condicoes":[{"campo":"prioridade","operador":"e","valores":["urgente","alta"]},` +
			`{"campo":"tag","operador":"e","valores":["` + s.tag1.String() + `"]}]}}`
	}
	conferirFiltros(t, s, []casoFiltro{
		{duas("e"), []string{"Alfa"}},
		{duas("ou"), []string{"Alfa", "Bravo"}},
		{`{"filtros":{"ligacao":"ou","condicoes":[]}}`, []string{"Alfa", "Bravo", "Delta", "Privada"}},
	})
}
