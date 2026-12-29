package ensino

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func TestAplicar(t *testing.T) {
	e := entrada{Resumo: "x", Trocas: []struct{ De, Para string }{{"fala A", "fala B"}}, Acrescentar: "Consulta: R$ 300."}
	if got, f := aplicar("Oi.\nfala A.", e); f != "" || got != "Oi.\nfala B.\n\nConsulta: R$ 300." {
		t.Fatalf("aplicar = %q, %q", got, f)
	}
	if _, f := aplicar("fala A e fala A", e); f == "" {
		t.Fatal("trecho repetido deveria ser recusado")
	}
	if _, f := aplicar("Oi.", entrada{Resumo: "x"}); f == "" {
		t.Fatal("sem mudança deveria ser recusado")
	}
}

type manualFalso struct{ publicou int }

func (m *manualFalso) VerIdentidade(context.Context, pgtype.UUID) (agente.Identidade, error) {
	return agente.Identidade{}, nil
}

func (m *manualFalso) SalvarIdentidade(context.Context, pgtype.UUID, pgtype.UUID, string) (agente.Identidade, error) {
	m.publicou++
	return agente.Identidade{}, nil
}

// No teto padrão o ajuste vira cartão e nada publica; quem não administra o escritório é recusado antes do cartão, não
// no aceite. Um cartão por resposta: o segundo é recusado, em vez de tomar o lugar do primeiro.
func TestResponderEquipe_AjusteViraCartaoSoDeQuemAdministra(t *testing.T) {
	ajuste := ia.Chamada{ID: "a", Nome: ProporAjuste.Nome, Entrada: json.RawMessage(`{"resumo":"Preço","acrescentar":"Consulta: R$ 300."}`)}
	saber := ia.Chamada{ID: "b", Nome: ProporConhecimento.Nome, Entrada: json.RawMessage(`{"pergunta":"Quem assina?","resposta":"O sócio."}`)}
	for papel, administra := range map[sessao.Papel]bool{sessao.Atendente: false, sessao.Gestor: false, sessao.Admin: true} {
		m, pt := &manualFalso{}, &equipe.Portao{Dominio: "ensino", Teto: equipe.TetoPadrao}
		f := iateste.Novo(iateste.Chamadas(ajuste, saber), iateste.Texto("pronto"))
		_, err := New(m, f).ComBase(&baseFalsa{}).ResponderEquipe(equipe.ComPortao(t.Context(), pt), equipe.Pedido{
			Quem: sessao.Identidade{Papel: papel}, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "guarda isso"}}})
		if err != nil {
			t.Fatal(err)
		}
		ms := f.Pedidos()[1].Mensagens
		rs, quer := ms[len(ms)-1].Resultados, TipoProporConhecimento
		if administra {
			quer = "ensino.nivel." + ProporAjuste.Nome
		}
		if rs[0].Erro == administra || rs[1].Erro != administra || pt.Proposta == nil || pt.Proposta.Tipo != quer || m.publicou != 0 {
			t.Errorf("%s: cartão = %+v, resultados = %+v, publicou = %d", papel, pt.Proposta, rs, m.publicou)
		}
	}
}
