package processo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 055 sem banco: a IA falsa responde e o teto falso conta o gasto.

func assistenteFalso(temChave, estourado bool, passos ...iateste.Passo) (*Assistente, *iateste.Falso, *float64) {
	f, gasto := iateste.Novo(passos...), new(float64)
	return &Assistente{
		Modelo:   f,
		TemChave: func(context.Context) bool { return temChave },
		Teto: Teto{
			Estourado: func(context.Context, pgtype.UUID) bool { return estourado },
			Somar:     func(_ context.Context, _ pgtype.UUID, c float64) { *gasto += c },
		},
	}, f, gasto
}

func TestPedirJSONMotivos(t *testing.T) {
	casos := []struct {
		nome              string
		temChave, estouro bool
		passo             iateste.Passo
		motivo            string
	}{
		{"sem chave", false, false, iateste.Texto("{}"), MotivoSemChave},
		{"teto do mês", true, true, iateste.Texto("{}"), MotivoSemCredito},
		{"chave recusada", true, false, iateste.Falha(fmt.Errorf("status 401: %w", ia.ErrChaveRecusada)), MotivoChaveInvalida},
		{"sem crédito no provedor", true, false, iateste.Falha(fmt.Errorf("status 402: %w", ia.ErrChaveRecusada)), MotivoSemCredito},
		{"provedor sobrecarregado", true, false, iateste.Falha(ia.ErrIndisponivel), MotivoLimite},
		{"resposta sem JSON", true, false, iateste.Texto("não sei"), MotivoRespostaInvalida},
		{"erro qualquer", true, false, iateste.Falha(errors.New("x")), MotivoFalha},
	}
	for _, c := range casos {
		a, _, _ := assistenteFalso(c.temChave, c.estouro, c.passo)
		var d map[string]any
		err := a.PedirJSON(t.Context(), pgtype.UUID{}, Pedido{Instrucao: "i", Contexto: "c"}, &d)
		e, ok := errors.AsType[*ErroIA](err)
		if !ok || e.Motivo != c.motivo {
			t.Errorf("%s: erro %v, quer motivo %s", c.nome, err, c.motivo)
		}
	}
}

func TestPedirJSONLeJSONCercadoESomaGasto(t *testing.T) {
	passo := iateste.Passo{Resposta: ia.Resposta{Texto: "Aqui:\n```json\n{\"situacao\":\"ok\"}\n```", Uso: ia.Uso{CustoCentavos: 1.5}}}
	a, f, gasto := assistenteFalso(true, false, passo)
	var d insightsDaIA
	if err := a.PedirJSON(t.Context(), pgtype.UUID{}, Pedido{Instrucao: "i", Contexto: "c", MaxTokens: 10}, &d); err != nil {
		t.Fatal(err)
	}
	if d.Situacao != "ok" || *gasto != 1.5 {
		t.Errorf("situação %q, gasto %v", d.Situacao, *gasto)
	}
	p := f.Pedidos()[0]
	if p.Estavel != "i" || p.Mensagens[0].Texto != "c" || p.MaxTokens != 10 {
		t.Errorf("pedido %+v", p)
	}
}

func TestNormalizarInsights(t *testing.T) {
	sug := make([]Sugestao, 6)
	for i := range sug {
		sug[i] = Sugestao{Titulo: "s", Urgencia: "urgentissima", Tipo: "outro"}
	}
	agora := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	ins := normalizarInsights(insightsDaIA{NivelAtencao: "maxima", Sugestoes: sug}, 40, agora)
	if len(ins.Sugestoes) != maxSugestoes || ins.NivelAtencao != "baixa" || ins.Sugestoes[0].Urgencia != "baixa" ||
		ins.Sugestoes[0].Tipo != "acompanhamento" || ins.DiasParado != 40 || !ins.GeradoEm.Equal(agora) {
		t.Errorf("insights %+v", ins)
	}
}

func TestContextoDosInsights(t *testing.T) {
	f := Ficha{Processo: Processo{NumeroCNJ: "00000011220265050001", Situacao: Ativo, DiasParado: 3}}
	c := contextoDosInsights(f, time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC))
	for _, quer := range []string{"Nenhuma movimentação registrada no sistema.", "Data de hoje: 2026-11-05", "não tem acesso aos autos"} {
		if !strings.Contains(c, quer) {
			t.Errorf("contexto sem %q:\n%s", quer, c)
		}
	}
	f.LinhaDoTempo = make([]Movimentacao, 20)
	if n := strings.Count(ContextoDoProcesso(f, maxMovimentacoesIA), "| sem tipo |"); n != maxMovimentacoesIA {
		t.Errorf("movimentações no contexto: %d", n)
	}
}
