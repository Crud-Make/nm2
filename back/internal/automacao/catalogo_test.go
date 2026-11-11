package automacao

import (
	"context"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

type esquemaDoContrato struct {
	Enum       []string `yaml:"enum"`
	Properties map[string]struct {
		Enum []string `yaml:"enum"`
	} `yaml:"properties"`
}

func esquemasDoContrato(t *testing.T) map[string]esquemaDoContrato {
	t.Helper()
	var doc struct {
		Components struct {
			Schemas map[string]esquemaDoContrato `yaml:"schemas"`
		} `yaml:"components"`
	}
	corpo, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err == nil {
		err = yaml.Unmarshal(corpo, &doc)
	}
	if err != nil {
		t.Fatal(err)
	}
	return doc.Components.Schemas
}

func chaves[T any](itens []T, chave func(T) string) []string {
	out := make([]string, len(itens))
	for i, it := range itens {
		out[i] = chave(it)
	}
	return out
}

// TestCatalogoBateComRegistrosEContrato substitui a comparação à mão com o enum (spec 055-E3): o catálogo lista
// exatamente os registros do Go, e os registros são os enums do contrato, na mesma ordem.
func TestCatalogoBateComRegistrosEContrato(t *testing.T) {
	c, s := MontarCatalogo(), esquemasDoContrato(t)
	listas := []struct {
		esquema       string
		catalogo, gos []string
	}{
		{"GatilhoAutomacao", chaves(c.Gatilhos, func(g GatilhoDoCatalogo) string { return g.Chave }),
			chaves(gatilho.Todos, func(g gatilho.Gatilho) string { return string(g) })},
		{"CampoCondicaoAutomacao", chaves(c.Condicoes, func(d CondicaoDoCatalogo) string { return d.Campo }),
			chaves(camposDeCondicao, func(d CampoDeCondicao) string { return d.Campo })},
		{"TipoAcaoAutomacao", chaves(c.Acoes, func(d AcaoDoCatalogo) string { return d.Tipo }),
			chaves(acao.Definicoes(), func(d acao.Definicao) string { return d.Tipo })},
		{"FonteAutomacao", chaves(c.Fontes, func(f FonteDoCatalogo) string { return f.Chave }), fontesAceitas},
	}
	for _, l := range listas {
		if !slices.Equal(l.catalogo, l.gos) || !slices.Equal(l.gos, s[l.esquema].Enum) {
			t.Errorf("%s: catálogo %v, Go %v, contrato %v", l.esquema, l.catalogo, l.gos, s[l.esquema].Enum)
		}
	}
	padrao := chaves(slices.DeleteFunc(slices.Clone(c.Fontes), func(f FonteDoCatalogo) bool { return !f.Padrao }),
		func(f FonteDoCatalogo) string { return f.Chave })
	if !slices.Equal(padrao, fontesPadrao) {
		t.Errorf("fontes padrão = %v, quero %v", padrao, fontesPadrao)
	}
}

// TestCondicoesDoCatalogoCoerentes confere que tudo o que o catálogo oferece o motor aceita: campo do gatilho no
// registro de condições com o mesmo alvo, e operador e seletor do enum.
func TestCondicoesDoCatalogoCoerentes(t *testing.T) {
	c, s := MontarCatalogo(), esquemasDoContrato(t)
	usados := map[string]bool{}
	for _, g := range c.Gatilhos {
		if g.Rotulo == "" || !slices.Equal(g.Condicoes, CamposDoGatilho(gatilho.Gatilho(g.Chave))) {
			t.Errorf("gatilho %s: rótulo %q, condições %v", g.Chave, g.Rotulo, g.Condicoes)
		}
		for _, campo := range g.Condicoes {
			usados[campo] = true
			i := slices.IndexFunc(c.Condicoes, func(d CondicaoDoCatalogo) bool { return d.Campo == campo })
			if i < 0 || c.Condicoes[i].Alvo != g.Alvo {
				t.Errorf("gatilho %s oferece %s fora do registro ou de outro alvo", g.Chave, campo)
			}
		}
	}
	for _, d := range c.Condicoes {
		ops := slices.ContainsFunc(d.Operadores, func(op string) bool { return !slices.Contains(s["OperadorCondicaoAutomacao"].Enum, op) })
		if !usados[d.Campo] || d.Rotulo == "" || ops || !slices.Contains(s["CondicaoCatalogoAutomacao"].Properties["valor"].Enum, d.Valor) {
			t.Errorf("condição %+v: sem gatilho, sem rótulo, operador ou valor fora do contrato", d)
		}
	}
}

// TestAcoesDoCatalogoCoerentes: o campo da ação existe na config e o alvo e o seletor são do contrato.
func TestAcoesDoCatalogoCoerentes(t *testing.T) {
	c, s := MontarCatalogo(), esquemasDoContrato(t)
	config := propriedadesDaConfig()
	for _, a := range c.Acoes {
		if a.Rotulo == "" || len(a.Campos) == 0 || !slices.Contains(s["AcaoCatalogoAutomacao"].Properties["alvo"].Enum, a.Alvo) {
			t.Errorf("ação %+v: sem rótulo, sem campo ou alvo fora do contrato", a)
		}
		for _, f := range a.Campos {
			if !config[f.Nome] || !slices.Contains(s["CampoAcaoCatalogoAutomacao"].Properties["tipo"].Enum, f.Tipo) {
				t.Errorf("ação %s: campo %+v fora da config ou do contrato", a.Tipo, f)
			}
		}
	}
}

// propriedadesDaConfig são os nomes JSON de acao.Config, a forma de AcaoAutomacao.
func propriedadesDaConfig() map[string]bool {
	nomes := map[string]bool{}
	for f := range reflect.TypeFor[acao.Config]().Fields() {
		nome, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		nomes[nome] = true
	}
	return nomes
}

// TestAcoesDoRegistroTemValidacao: tipo do registro nunca cai em "ação desconhecida", e o alvo do registro é o que
// a regra aceita ao salvar.
func TestAcoesDoRegistroTemValidacao(t *testing.T) {
	var e acao.Executor
	for _, d := range acao.Definicoes() {
		err := e.Validar(context.Background(), pgtype.UUID{}, acao.Config{Tipo: d.Tipo})
		if invalida, ok := errors.AsType[*acao.ErrInvalida](err); !ok || invalida.Campo == "tipo" {
			t.Errorf("%s sem validação: %v", d.Tipo, err)
		}
		for _, alvo := range []gatilho.Alvo{gatilho.AlvoConversa, gatilho.AlvoTarefa} {
			if quero := d.Alvo == acao.AlvoAmbos || d.Alvo == alvo; acao.CabeNoAlvo(d.Tipo, alvo) != quero {
				t.Errorf("%s em regra de %s = %v", d.Tipo, alvo, !quero)
			}
		}
	}
}
