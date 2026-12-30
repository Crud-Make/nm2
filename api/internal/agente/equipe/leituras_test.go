package equipe

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func leituraDeTeste(nome string, leu *[]sessao.Papel) LeituraComum {
	return LeituraComum{Ferramenta: ia.Ferramenta{Nome: nome, Nivel: NivelConsultivo}, Ler: func(_ context.Context, _ ia.Chamada, p Pedido) Lida {
		*leu = append(*leu, p.Quem.Papel)
		return Lida{Resultado: ia.Resultado{Conteudo: "comum:" + nome}, Achou: true}
	}}
}

func nomesDadas(fs []ia.Ferramenta) (nomes []string) {
	for _, f := range fs {
		nomes = append(nomes, f.Nome)
	}
	return nomes
}

// Spec 117, item 3: a área ganha só a leitura que não tem, a dela segue com ela, e a comum lê com quem pergunta e fica entre as usadas.
func TestComLeituras_SoAsQueFaltam(t *testing.T) {
	var leu []sessao.Papel
	p := Pedido{Quem: sessao.Identidade{Papel: sessao.Atendente}, Leituras: []LeituraComum{leituraDeTeste("ver_a", &leu), leituraDeTeste("ver_b", &leu)}}
	daArea := []ia.Ferramenta{{Nome: "ver_a", Nivel: 1}, {Nome: "da_area", Nivel: 1}}
	ped, chamar := p.ComLeituras(Pedir("PROMPT", daArea, p), func(_ context.Context, c ia.Chamada) ia.Resultado {
		return ia.Resultado{Conteudo: "area:" + c.Nome}
	})
	if nomes := nomesDadas(ped.Ferramentas); !slices.Equal(nomes, []string{"ver_a", "da_area", "ver_b"}) || len(daArea) != 2 {
		t.Fatalf("ferramentas = %v", nomes)
	}
	m := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "1", Nome: "ver_a"}, ia.Chamada{ID: "2", Nome: "ver_b"}), iateste.Texto("fim"))
	r, err := Rodar(t.Context(), m, ped, chamar)
	if err != nil || !slices.Equal(r.Ferramentas, []string{"ver_a", "ver_b"}) || !slices.Equal(leu, []sessao.Papel{sessao.Atendente}) {
		t.Fatalf("usadas = %v, leu = %v, %v", r.Ferramentas, leu, err)
	}
	ms := m.Pedidos()[1].Mensagens
	if rs := ms[len(ms)-1].Resultados; rs[0].Conteudo != "area:ver_a" || rs[1].Conteudo != "comum:ver_b" {
		t.Errorf("resultados = %+v", rs)
	}
}

// A instrução só vai com as ferramentas.
func TestComLeituras_InstrucaoSoComElas(t *testing.T) {
	var leu []sessao.Papel
	for _, p := range []Pedido{{}, {Leituras: []LeituraComum{leituraDeTeste("ver_a", &leu)}}} {
		ped, _ := p.ComLeituras(Pedir("PROMPT", nil, p), nil)
		if tem := strings.Contains(ped.Estavel, instrucoesDasLeituras); tem != (len(p.Leituras) > 0) || len(ped.Ferramentas) != len(p.Leituras) {
			t.Errorf("com %d leituras: instrução = %v, ferramentas = %v", len(p.Leituras), tem, nomesDadas(ped.Ferramentas))
		}
	}
}

// O último passo é só para responder: a busca a mais deixaria a pessoa sem resposta.
func TestLaco_UltimoPassoSoResponde(t *testing.T) {
	c := ia.Chamada{ID: "1", Nome: "x"}
	m := iateste.Novo(iateste.Chamadas(c), iateste.Chamadas(c), iateste.Texto("com o que li"))
	texto, _, _, err := Laco(t.Context(), m, ia.Pedido{Ferramentas: []ia.Ferramenta{{Nome: "x", Nivel: 1}}},
		func(context.Context, ia.Chamada) ia.Resultado { return ia.Resultado{Conteudo: "{}"} }, 3)
	ps := m.Pedidos()
	if err != nil || texto != "com o que li" || len(ps[1].Ferramentas) != 1 || len(ps[2].Ferramentas) != 0 || !strings.Contains(ps[2].Volatil, semMaisPassos) {
		t.Errorf("texto = %q, %v; pedidos = %+v", texto, err, ps)
	}
}
