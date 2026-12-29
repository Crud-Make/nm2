package orquestrador

import (
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 109, item 8: o que não foi lido na pergunta sai na lista; o que foi lido, ou a pessoa escreveu, não.
func TestSemFonteLida(t *testing.T) {
	artigoCPC := equipe.Lido{Ferramenta: "ler_artigo", Entrada: `{"norma":"CPC","artigo":"335"}`,
		Texto: `"{\"titulo\": \"Lei n\\u00ba 13.105, de 16 de mar\\u00e7o de 2015\", \"texto\": \"\\nArt. 335. O r\\u00e9u poder\\u00e1 oferecer contesta\\u00e7\\u00e3o, no prazo de 15 (quinze) dias\", \"fonte\": \"https://normas.leg.br/?urn=urn:lex:br:federal:lei:2015-03-16;13105\"}"`}
	sumulas := equipe.Lido{Ferramenta: "buscar_sumulas", Entrada: `{"query":"súmula 9999"}`, Texto: `"| 473 | A administração pode anular seus próprios atos |"`}
	julgado := equipe.Lido{Ferramenta: "buscar_jurisprudencia", Entrada: `{"tribunal":"stj"}`, Texto: `"REsp 1.234.567/BA, Tema 1.046 do STF, Súmula nº 7"`}
	acervo := equipe.Lido{Ferramenta: "consultar_acervo", Texto: "O art. 10 do CDC e a CLT são citados no manual."}
	casos := []struct {
		nome, resposta, dito string
		lidos                []equipe.Lido
		quer                 []string
	}{
		{"artigo lido, norma pela sigla", "Pelo art. 335 do CPC, 15 dias.", "", []equipe.Lido{artigoCPC}, nil},
		{"artigo lido, norma por extenso e pelo número", "CPC, **art. 335**. O artigo 335 da Lei nº 13.105/2015 diz.", "", []equipe.Lido{artigoCPC}, nil},
		{"artigo inventado na norma lida", "Pelo **art. 999** do CPC, cabe.", "", []equipe.Lido{artigoCPC}, []string{"art. 999 do CPC"}},
		{"artigo lido em outra norma", "Pelo art. 335 da CLT, cabe.", "", []equipe.Lido{artigoCPC}, []string{"art. 335 da CLT"}},
		{"artigo da norma vizinha", "O art. 10 da CLT manda.", "", []equipe.Lido{acervo}, []string{"art. 10 da CLT"}},
		{"nada lido", "O art. 5º, LV, da Constituição e a Lei 9.099/95 valem.", "", nil, []string{"art. 5º, LV, da Constituição", "Lei 9.099/95"}},
		{"dois artigos, um lido", "Os arts. 335 e 336 do CPC.", "", []equipe.Lido{artigoCPC}, []string{"art. 336 do CPC"}},
		{"pessoa escreveu", "O art. 477 da CLT fala disso.", "o que diz o artigo 477 da CLT?", nil, nil},
		{"lei só pela sigla lida", "A Lei 13.105/2015 prevê.", "", []equipe.Lido{artigoCPC}, nil},
		{"súmula na tabela e inventada", "Súmula 473 do STF e Súmula 9999 do STF.", "", []equipe.Lido{sumulas}, []string{"Súmula 9999 do STF"}},
		{"julgados lidos", "REsp 1234567, Súmula 7 do STJ e Tema 1046 do STF.", "", []equipe.Lido{julgado}, nil},
		{"julgados inventados", "REsp 7.654.321/SP, Tema 5 do STJ, processo 1234567-89.2024.8.05.0001.", "", []equipe.Lido{julgado},
			[]string{"Tema 5 do STJ", "processo 1234567-89.2024.8.05.0001", "REsp 7.654.321"}},
		{"não encontrado não prova", "O art. 999 do CPC existe.", "", []equipe.Lido{{Ferramenta: "ler_artigo", Texto: `"Art. 999 do CPC não encontrado"`}}, []string{"art. 999 do CPC"}},
		{"tema de lista", "Tema 1: captação. Tema 2: vendas.", "", nil, nil},
		{"prazo de cabeça", "O recurso é em 15 (quinze) dias úteis.", "", nil, []string{"prazo de 15 (quinze) dias úteis"}},
		{"cálculo não confirma os dias", "O prazo é de 15 dias.", "", []equipe.Lido{{Ferramenta: "calcular_prazo", Texto: `{"passos":"15 dias úteis"}`}}, []string{"prazo de 15 dias"}},
		{"prazo com lei lida", "O prazo é de 15 dias.", "", []equipe.Lido{artigoCPC}, nil},
		{"prazo do sistema", "O prazo da tarefa é de 3 dias; faltam 2 dias para o prazo.", "", []equipe.Lido{{Ferramenta: "ver_tarefa", Texto: "prazo: 3 dias"}}, nil},
		{"dias sem prazo", "Viajo por 10 dias.", "", nil, nil},
	}
	for _, c := range casos {
		if got := semFonteLida(dominioNenhum, c.resposta, c.dito, c.lidos); !slices.Equal(got, c.quer) {
			t.Errorf("%s: %q, quer %q", c.nome, got, c.quer)
		}
	}
}

// O aviso fica antes do rodapé das fontes, que a tela separa; a fala antiga do Caco não vale como fonte; sem nada a dizer, o
// texto não muda.
func TestConferir_NaoQuebraOTexto(t *testing.T) {
	rodape := equipe.RodapeFontes + "\n- Lei 1.234.pdf"
	conversa := []ia.Mensagem{{Papel: ia.PapelAssistente, Texto: "Veja o art. 999 do CPC."}, {Papel: ia.PapelUsuario, Texto: "e aí?"}}
	got := conferir(dominioNenhum, "Cabe pelo art. 999 do CPC.\n\n"+rodape, conversa, nil)
	if quer := "Cabe pelo art. 999 do CPC.\n\n" + avisoNaoConfirmado + "art. 999 do CPC. Confira antes de usar.\n\n" + rodape; got != quer {
		t.Errorf("texto = %q", got)
	}
	if limpo := "Tudo certo.\n\n" + rodape; conferir(dominioNenhum, limpo, conversa, nil) != limpo {
		t.Error("mudou o texto sem citação")
	}
	if strings.Contains(conferir(dominioNenhum, "", nil, nil), avisoNaoConfirmado) {
		t.Error("avisou em texto vazio")
	}
}
