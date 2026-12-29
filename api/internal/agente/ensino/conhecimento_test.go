package ensino

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type baseFalsa struct{ sugeridas, anotadas int }

func (b *baseFalsa) CitaCaso(_ context.Context, _ pgtype.UUID, textos ...string) (bool, error) {
	return strings.Contains(strings.Join(textos, " "), "Fulana"), nil
}

func (b *baseFalsa) Sugerir(context.Context, sessao.Identidade, conhecimento.Sugestao) (bool, error) {
	b.sugeridas++
	return true, nil
}

func (b *baseFalsa) AnotarCorrecao(context.Context, sessao.Identidade, string, string) error {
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
