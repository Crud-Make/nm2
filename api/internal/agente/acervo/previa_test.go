package acervo

import (
	"context"
	"strings"
	"testing"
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
