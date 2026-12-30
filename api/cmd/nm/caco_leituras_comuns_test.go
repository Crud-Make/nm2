package main

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// soOferecidas responde sem chamar nada e guarda o nome das ferramentas que recebeu.
type soOferecidas struct{ nomes []string }

func (m *soOferecidas) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.nomes = nil
	for _, f := range p.Ferramentas {
		m.nomes = append(m.nomes, f.Nome)
	}
	return ia.Resposta{Texto: "ok"}, nil
}

// Spec 117, item 3: toda área que atende pergunta sobre a operação oferece as três leituras, cada uma uma vez só, e a que pergunta
// a servidor de fora não oferece nenhuma.
func TestCaco_LeiturasComunsEmCadaArea(t *testing.T) {
	modelo := &soOferecidas{}
	d, quem := cacoMontado(t, modelo)
	a := agentesDoCaco(d.cfg, d.pool, d.m)
	comuns := []string{analise.VerOperacao.Nome, acervo.VerHistoricoDoCliente.Nome, acervo.VerTarefaClickUp.Nome}
	for nome, c := range map[string]struct {
		area orquestrador.AgenteDeDominio
		quer int
	}{
		"tarefas": {a.Tarefas, 1}, "processos": {a.Processos, 1}, "agenda": {a.Agenda, 1}, "acervo": {a.Acervo, 1},
		"atendimento": {a.Atendimento, 1}, "controladoria": {a.Controladoria, 1}, "analise": {a.Analise, 1},
		"leis": {a.Leis, 0}, "jurisprudencia": {a.Jurisprudencia, 0},
	} {
		if _, err := c.area.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(), Leituras: a.Leituras,
			Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "honorários"}}}); err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		for _, f := range comuns {
			vezes := len(slices.DeleteFunc(slices.Clone(modelo.nomes), func(n string) bool { return n != f }))
			if vezes != c.quer {
				t.Errorf("%s oferece %s %d vezes, quer %d", nome, f, vezes, c.quer)
			}
		}
	}
}
