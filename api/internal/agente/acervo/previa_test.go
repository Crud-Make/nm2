package acervo

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const naoConsultou = "Não consultei os tribunais."

func buscaCom(ts ...Trecho) Buscar {
	return func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return ts, nil }
}

// Spec 113, item 1: o que não foi consultado é dito no chat e na voz, e não conta como material nem como fonte.
func TestAvisoDaBusca_DitoSemVirarFonte(t *testing.T) {
	pedido := equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "x"}}}
	aviso := Trecho{Conteudo: naoConsultou, Aviso: true}
	so := New(buscaCom(aviso), respostaFalsa{})
	r, err := so.ResponderEquipe(t.Context(), pedido)
	if err != nil || r.Texto != SemAcervo+"\n\n"+naoConsultou {
		t.Errorf("só o aviso: %q, %v", r.Texto, err)
	}
	com := New(buscaCom(aviso, Trecho{Conteudo: "INSS", Fonte: "a.pdf"}), respostaFalsa{})
	r, err = com.ResponderEquipe(t.Context(), pedido)
	if quer := "Eu estava errado.\n\n" + naoConsultou + "\n\n" + equipe.RodapeFontes + "\n- a.pdf"; err != nil || r.Texto != quer {
		t.Errorf("com trecho: %q, %v", r.Texto, err)
	}
	if fala, err := so.BuscarPorVoz(t.Context(), sessao.Identidade{}, "x"); err != nil || fala != "Nada encontrado no acervo. "+naoConsultou {
		t.Errorf("voz sem trecho: %q, %v", fala, err)
	}
	if fala, err := com.BuscarPorVoz(t.Context(), sessao.Identidade{}, "x"); err != nil || !strings.HasSuffix(fala, "</conteudo>\n"+naoConsultou) {
		t.Errorf("voz com trecho: %q, %v", fala, err)
	}
}

// Spec 113, item 4: a reserva só chama o modelo com trecho, e a busca lenta não a segura.
func TestSoComTrechos(t *testing.T) {
	parada := func(ctx context.Context, _, _ pgtype.UUID, _, _ string) ([]Trecho, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	for nome, c := range map[string]struct {
		buscar  Buscar
		quer    string
		rodadas int
	}{
		"nada achado":  {buscaCom(), SemAcervo, 0},
		"busca lenta":  {parada, SemBusca, 0},
		"trecho achou": {buscaCom(Trecho{Conteudo: "INSS", Fonte: "a.pdf"}), "Pelo acervo: INSS (fonte a.pdf).\n\n" + equipe.RodapeFontes + "\n- a.pdf", 1},
	} {
		m := &modeloFalso{}
		responder := New(c.buscar, m).Antecipar(t.Context(), sessao.Identidade{}, pgtype.UUID{}, "x")
		r, err := responder(SoComTrechos(t.Context(), 200*time.Millisecond), equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "x"}}})
		if err != nil || r.Texto != c.quer || m.rodadas != c.rodadas {
			t.Errorf("%s: %q, %d rodadas, %v", nome, r.Texto, m.rodadas, err)
		}
	}
}

// Spec 115, item 12: a busca que a resposta de outra área encerrou não é erro; prazo e provedor fora do ar são.
func TestAntecipar_CancelamentoNaoViraErro(t *testing.T) {
	parada := func(ctx context.Context, _, _ pgtype.UUID, _, _ string) ([]Trecho, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	fora := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		return nil, errors.New("fora do ar")
	}
	curto := func(ctx context.Context) (context.Context, context.CancelFunc) {
		return context.WithTimeout(ctx, 10*time.Millisecond)
	}
	for nome, c := range map[string]struct {
		buscar     Buscar
		contexto   func(context.Context) (context.Context, context.CancelFunc)
		encerra    bool // a resposta saiu por outra área
		resultados []string
	}{
		"encerrada pela resposta": {parada, context.WithCancel, true, nil},
		"passou do prazo":         {parada, curto, false, []string{equipe.ResultadoErro}},
		"desistiu de esperar":     {parada, context.WithCancel, false, []string{equipe.ResultadoErro}},
		"provedor fora do ar":     {fora, context.WithCancel, false, []string{equipe.ResultadoErro}},
		"achou":                   {buscaCom(Trecho{Conteudo: "INSS"}), context.WithCancel, false, []string{equipe.ResultadoOk}},
	} {
		synctest.Test(t, func(t *testing.T) {
			var gravados []string
			ctx, cancelar := c.contexto(equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { gravados = append(gravados, r.Resultado) }))
			defer cancelar()
			responder := New(c.buscar, &modeloFalso{}).Antecipar(ctx, sessao.Identidade{}, pgtype.UUID{}, "x")
			if c.encerra {
				cancelar()
			} else if _, err := responder(SoComTrechos(t.Context(), time.Second), equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "x"}}}); err != nil {
				t.Error(err)
			}
			synctest.Wait()
			if !slices.Equal(gravados, c.resultados) {
				t.Errorf("%s: gravados = %v, quer %v", nome, gravados, c.resultados)
			}
		})
	}
}
