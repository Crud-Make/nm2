package minutas

import (
	"context"
	"strings"
	"testing"
)

func docDe(paragrafos ...No) *No { return &No{Type: "doc", Content: paragrafos} }

// Spec 056, item 22: aceitar troca só o trecho, guardando a formatação do resto do parágrafo.
func TestTrocarNoBlocoGuardaFormatacao(t *testing.T) {
	doc := docDe(No{Type: "paragraph", Content: []No{
		{Type: "text", Text: "O réu "}, {Type: "text", Text: "deve pagar", Marks: []Marca{{Type: "bold"}}}, {Type: "text", Text: " o valor."},
	}})
	b := blocosDeTexto(doc)[0]
	if !trocarNoBloco(b, "deve pagar o", "pagará o") {
		t.Fatal("não achou o trecho")
	}
	if got := textoDoBloco(*b); got != "O réu pagará o valor." {
		t.Fatalf("texto = %q", got)
	}
	if b.Content[1].Text != "pagará o" || len(b.Content[1].Marks) != 1 || b.Content[0].Text != "O réu " {
		t.Errorf("formatação perdida: %+v", b.Content)
	}
	if trocarNoBloco(b, "não está aqui", "x") {
		t.Error("trocou trecho que não existe")
	}
	if trocarNoBloco(b, "", " Fim."); textoDoBloco(*b) != "O réu pagará o valor. Fim." {
		t.Errorf("inserção no fim = %q", textoDoBloco(*b))
	}
}

// Spec 056, item 22: a saída JSON é validada (o trecho tem de estar no parágrafo) e a tarja é desfeita antes de gravar.
func TestRespostaDocumentoValidaERestauraTarja(t *testing.T) {
	anon := novoAnonimizador(nomeCliente)
	doc := docDe(paragrafo("Título"), paragrafo("A autora "+nomeCliente+" foi lesada."))
	tarjado := anon.tarjar(paragrafosNumerados(doc))
	if strings.Contains(tarjado, nomeCliente) {
		t.Fatalf("o documento foi à IA sem tarja: %s", tarjado)
	}
	marcador := anon.tarjar(nomeCliente)
	saida := "```json\n{\"resposta\": \"Ajustei.\", \"alteracoes\": [" +
		"{\"paragrafo\": 2, \"antes\": \"A autora " + marcador + " foi lesada\", \"depois\": \"A autora " + marcador + " sofreu dano\"}," +
		"{\"paragrafo\": 1, \"antes\": \"inexistente\", \"depois\": \"x\"}]}\n```"
	resposta, alts := lerRespostaDocumento(anon, doc, saida)
	if len(alts) != 1 || alts[0].Antes != "A autora "+nomeCliente+" foi lesada" || alts[0].Depois != "A autora "+nomeCliente+" sofreu dano" {
		t.Fatalf("alterações = %+v", alts)
	}
	if !strings.HasPrefix(resposta, "Ajustei.") || !strings.Contains(resposta, "Não achei") {
		t.Errorf("resposta = %q", resposta)
	}
	if r, a := lerRespostaDocumento(anon, doc, "só texto"); r != "só texto" || a != nil {
		t.Errorf("sem JSON = %q %+v", r, a)
	}
}

func TestExtrairCitacoes(t *testing.T) {
	cs := extrairCitacoes(`Nos termos do art. 186 do Código Civil e do art. 85, § 2º, do CPC, e do art. 7º da Lei 9.999/2001; ver Súmula 297 do STJ e AgRg no REsp 1.234.567/SP.`)
	quero := []citacao{
		{tipo: CitacaoLei, norma: "Código Civil", numero: "Art. 186"},
		{tipo: CitacaoLei, norma: "CPC", numero: "Art. 85"},
		{tipo: CitacaoLei, norma: "Lei 9.999/2001", numero: "Art. 7"},
		{tipo: CitacaoJurisprudencia, texto: "Súmula 297 do STJ"},
		{tipo: CitacaoJurisprudencia, texto: "AgRg no REsp 1.234.567/SP"},
	}
	if len(cs) != len(quero) {
		t.Fatalf("citações = %+v", cs)
	}
	for i, q := range quero {
		c := cs[i]
		if c.tipo != q.tipo || c.norma != q.norma || c.numero != q.numero || (q.texto != "" && c.texto != q.texto) {
			t.Errorf("citação %d = %+v, quero %+v", i, c, q)
		}
	}
	if cs := extrairCitacoes(`conforme o art. 927 da Lei 10.406/2002`); len(cs) != 1 || cs[0].norma != "Código Civil" {
		t.Errorf("lei por número = %+v", cs)
	}
}

// Spec 056, item 23: lei achada (e texto entre aspas que bate) é conferida; não achada, texto que não bate e
// jurisprudência fora do contexto viram conferir com [CONFERIR] no texto.
func TestConferirCitacoesMarcaOQueNaoConfere(t *testing.T) {
	ler := func(_ context.Context, es []ArtigoEscolhido) ([]ArtigoLido, error) {
		var lidos []ArtigoLido
		for _, e := range es {
			if e.Norma == "Código Civil" && e.Numero == "Art. 186" {
				lidos = append(lidos, ArtigoLido{Norma: e.Norma, Numero: e.Numero, Texto: "Aquele que, por ação ou omissão voluntária, comete ato ilícito."})
			}
		}
		return lidos, nil
	}
	doc := docDe(
		paragrafo(`O art. 186 do Código Civil diz: "por ação ou omissão voluntária".`),
		paragrafo(`O art. 999 do Código Civil e a Súmula 297 do STJ e a Súmula 1 do STF.`),
		paragrafo(`Já o art. 186 do CC: "texto inventado que não existe".`),
	)
	cs, err := conferirCitacoes(t.Context(), ler, doc, "documento do processo cita a súmula 1 do stf")
	if err != nil {
		t.Fatal(err)
	}
	estados := map[string]string{}
	for _, c := range cs {
		estados[c.texto] = c.estado + ":" + c.motivo
	}
	quero := map[string]string{
		"art. 186 do Código Civil": "conferida:", "art. 999 do Código Civil": "conferir:" + motivoForaDoAcervo,
		"Súmula 297 do STJ": "conferir:" + motivoJurisprudencia, "Súmula 1 do STF": "conferida:",
		"art. 186 do CC": "conferir:" + motivoTextoNaoBate,
	}
	for texto, q := range quero {
		if estados[texto] != q {
			t.Errorf("%s = %q, quero %q", texto, estados[texto], q)
		}
	}
	b := blocosDeTexto(doc)
	if !strings.Contains(textoDoBloco(*b[1]), "art. 999 do Código Civil [CONFERIR]") || strings.Contains(textoDoBloco(*b[0]), marcaConferir) {
		t.Errorf("marcação errada: %q / %q", textoDoBloco(*b[0]), textoDoBloco(*b[1]))
	}
	if _, err := conferirCitacoes(t.Context(), ler, doc, "documento do processo cita a súmula 1 do stf"); err != nil || strings.Count(textoDoBloco(*b[1]), marcaConferir) != 2 {
		t.Errorf("conferir de novo duplicou a marca: %q", textoDoBloco(*b[1]))
	}
}

// Regressão: a citação a conferir repetida em outro parágrafo ganha [CONFERIR] nos dois e entra uma vez na lista.
func TestConferirCitacoesMarcaARepetidaEmTodoBloco(t *testing.T) {
	doc := docDe(paragrafo(`Viola o art. 999 do Código Civil.`), paragrafo(`De novo, o art. 999 do Código Civil.`))
	cs, err := conferirCitacoes(t.Context(), nil, doc, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].estado != CitacaoConferir {
		t.Errorf("citações = %+v, quero uma a conferir", cs)
	}
	for i, b := range blocosDeTexto(doc) {
		if !strings.Contains(textoDoBloco(*b), "art. 999 do Código Civil "+marcaConferir) {
			t.Errorf("bloco %d sem a marca: %q", i, textoDoBloco(*b))
		}
	}
}
