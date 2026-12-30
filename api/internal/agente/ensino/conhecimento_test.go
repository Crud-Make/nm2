package ensino

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type baseFalsa struct {
	sugeridas, anotadas int
	valem               *[]conhecimento.Parecido // o que Ensinados devolve como de mesma pergunta
}

func (b *baseFalsa) CitaCaso(_ context.Context, _ pgtype.UUID, textos ...string) (bool, error) {
	return strings.Contains(strings.Join(textos, " "), "Fulana"), nil
}

func (b *baseFalsa) Sugerir(context.Context, sessao.Identidade, conhecimento.Sugestao) (bool, error) {
	b.sugeridas++
	return true, nil
}

func (b *baseFalsa) Ensinados(context.Context, pgtype.UUID, string, string) (saem, parecidos []conhecimento.Parecido, err error) {
	if b.valem == nil {
		return nil, nil, nil
	}
	return *b.valem, *b.valem, nil
}

func (b *baseFalsa) AnotarCorrecao(context.Context, sessao.Identidade, conhecimento.Sugestao) error {
	b.anotadas++
	return nil
}

// Spec 112, item 2: a ferramenta só monta o cartão; no aceite, o da direção vale na hora e o dos outros espera por ela.
func TestProporConhecimento_SoOAceiteGuarda(t *testing.T) {
	for papel, quer := range map[sessao.Papel]baseFalsa{sessao.Atendente: {sugeridas: 1}, sessao.Admin: {anotadas: 1}} {
		b := &baseFalsa{}
		quem := sessao.Identidade{Papel: papel}
		c := ia.Chamada{Nome: ProporConhecimento.Nome, Entrada: json.RawMessage(`{"pergunta":"Quem assina?","resposta":"O sócio."}`)}
		ac, _ := ProporAprendizado(t.Context(), b, quem, c)
		if ac == nil || !strings.Contains(ac.Resumo, "O sócio.") || *b != (baseFalsa{}) {
			t.Fatalf("%s: cartão = %+v, base = %+v", papel, ac, b)
		}
		if _, err := New(nil, nil).ComBase(b).ExecutarAcao(t.Context(), quem, *ac); err != nil || *b != quer {
			t.Fatalf("%s: aceite = %+v (%v), quero %+v", papel, *b, err, quer)
		}
	}
}

func TestProporConhecimento_RecusaCasoEEntradaInvalida(t *testing.T) {
	for _, entrada := range []string{`{"pergunta":"Quem paga?","resposta":"A Fulana."}`, `{"pergunta":" ","resposta":"x"}`,
		`{"pergunta":"x","resposta":"` + strings.Repeat("a", respostaMax+1) + `"}`, `[]`} {
		ac, r := ProporAprendizado(t.Context(), &baseFalsa{}, sessao.Identidade{}, ia.Chamada{Nome: ProporConhecimento.Nome, Entrada: json.RawMessage(entrada)})
		if ac != nil || r.Conteudo == "" {
			t.Errorf("%.40s: cartão = %+v, resposta = %+v", entrada, ac, r)
		}
	}
	b := &baseFalsa{}
	msg, err := New(nil, nil).ComBase(b).ExecutarAcao(t.Context(), sessao.Identidade{Papel: sessao.Admin},
		equipe.Acao{Tipo: TipoProporConhecimento, Dados: json.RawMessage(`{"pergunta":"Quem paga?","resposta":"A Fulana."}`)})
	if err != nil || b.anotadas != 0 || msg != fraseDeCaso {
		t.Fatalf("aceite de caso = %q (%v), base = %+v", msg, err, b)
	}
}

// O cartão cabe na coluna (CHECK da 0153) e, cheio, corta a resposta nova, nunca a regra que sai.
func TestProporConhecimento_CartaoCheioMostraARegraQueSai(t *testing.T) {
	longa := strings.Repeat("ç", respostaMax)
	valem := []conhecimento.Parecido{{Pergunta: "Qual o prazo?", Conteudo: "São 48 horas. " + longa}, {Pergunta: "E no sábado?", Conteudo: longa}}
	c := ia.Chamada{Nome: ProporConhecimento.Nome, Entrada: json.RawMessage(`{"pergunta":"Em quanto tempo?","resposta":"` + longa + `","substitui":"Outro assunto"}`)}
	ac, r := ProporAprendizado(t.Context(), &baseFalsa{valem: &valem}, sessao.Identidade{Papel: sessao.Admin}, c)
	if ac == nil {
		t.Fatalf("sem cartão: %s", r.Conteudo)
	}
	if n := utf8.RuneCountInString(ac.Resumo); n > equipe.MaxResumo || !strings.Contains(ac.Resumo, "Sai do ar:\nQual o prazo?\nSão 48 horas.") {
		t.Errorf("%d caracteres: %.80s", n, ac.Resumo)
	}
	if e, ok := lerEnsinamento(ac.Dados); !ok || e.Resposta != longa || e.Substitui != "" {
		t.Error("o aceite não recebe a resposta inteira")
	}
}
