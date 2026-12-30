package acervo

import (
	"context"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 117, item 3: o dado que veio da leitura comum vale como material achado, a que falhou não vira "não encontrei" e a vazia não
// deixa o modelo responder de cabeça.
func TestAcervo_LeituraComumContaComoMaterial(t *testing.T) {
	for nome, c := range map[string]struct {
		lida equipe.Lida
		quer string
	}{
		"achou":  {equipe.Lida{Achou: true}, "Está com a Lia."},
		"falhou": {equipe.Lida{NaoLeu: true}, SemBusca},
		"vazia":  {equipe.Lida{}, SemAcervo},
	} {
		t.Run(nome, func(t *testing.T) {
			p := perguntaSobreMaria()
			p.Leituras = []equipe.LeituraComum{{Ferramenta: ia.Ferramenta{Nome: "ver_comum", Nivel: 1},
				Ler: func(context.Context, ia.Chamada, equipe.Pedido) equipe.Lida { return c.lida }}}
			m := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: "ver_comum"}), iateste.Texto("Está com a Lia."))
			if r, err := New(buscaCom(), m).ResponderEquipe(t.Context(), p); err != nil || r.Texto != c.quer {
				t.Errorf("texto = %q, %v; quer %q", r.Texto, err, c.quer)
			}
		})
	}
}

// Spec 117: o trecho que não responde não prova que o escritório não sabe; a nota vai com a prévia e com a busca, só se há leitura a fazer.
func TestAcervo_TrechoMandaLerOEscritorio(t *testing.T) {
	comum := equipe.LeituraComum{Ferramenta: ia.Ferramenta{Nome: "ver_comum", Nivel: 1}}
	for _, leituras := range [][]equipe.LeituraComum{nil, {comum}} {
		p := perguntaSobreMaria()
		p.Leituras = leituras
		m := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: ConsultarAcervo.Nome, Entrada: []byte(`{"pergunta":"x"}`)}), iateste.Texto("ok"))
		if _, err := New(buscaCom(), m).ResponderEquipe(t.Context(), p); err != nil {
			t.Fatal(err)
		}
		ms, quer := m.Pedidos()[1].Mensagens, len(leituras) > 0
		if r := ms[len(ms)-1].Resultados[0].Conteudo; strings.Contains(m.Pedidos()[0].Volatil, notaDasLeituras(equipe.Pedido{Leituras: []equipe.LeituraComum{comum}})) != quer ||
			strings.Contains(r, "Estes trechos são só") != quer {
			t.Errorf("com %d leituras: resultado %q", len(leituras), r)
		}
	}
}

// Spec 117: a leitura que falhou não é esquecida pela vazia que veio depois.
func TestAcervo_FalhaSeguidaDeVazia(t *testing.T) {
	lidas := []equipe.Lida{{NaoLeu: true}, {}}
	p := perguntaSobreMaria()
	p.Leituras = []equipe.LeituraComum{{Ferramenta: ia.Ferramenta{Nome: "ver_comum", Nivel: 1}, Ler: func(context.Context, ia.Chamada, equipe.Pedido) equipe.Lida {
		l := lidas[0]
		lidas = lidas[1:]
		return l
	}}}
	m := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: "ver_comum"}), iateste.Chamadas(ia.Chamada{ID: "2", Nome: "ver_comum", Entrada: []byte(`{"assunto":"outro"}`)}), iateste.Texto("Não há nada."))
	if r, err := New(buscaCom(), m).ResponderEquipe(t.Context(), p); err != nil || r.Texto != SemBusca {
		t.Errorf("texto = %q, %v; quer %q", r.Texto, err, SemBusca)
	}
}
