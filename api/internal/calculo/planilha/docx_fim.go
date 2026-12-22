package planilha

import (
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// paresPorLinha: os índices saem em 4 pares mês/valor por linha, para a série longa não ocupar páginas.
const paresPorLinha = 4

func indicesDocx(b *strings.Builder, indices []motor.Indice) {
	if len(indices) == 0 {
		return
	}
	titulo(b, "Índices utilizados")
	for _, ind := range indices {
		nome := ind.Nome
		if ind.Codigo != "" {
			nome += " (SGS " + ind.Codigo + ")"
		}
		if ind.Fonte != "" {
			nome += " — fonte: " + ind.Fonte
		}
		subtitulo(b, nome)
		t := tabelaDoc{largura: larguraRetrato}
		for range paresPorLinha {
			t.cab = append(t.cab, cabecalhoDoc("Mês", false, tamanhoTabela), cabecalhoDoc("Valor", true, tamanhoTabela))
		}
		for i, v := range ind.Valores {
			if i%paresPorLinha == 0 {
				t.linhas = append(t.linhas, make([]celulaDoc, 2*paresPorLinha))
			}
			k, j := len(t.linhas)-1, 2*(i%paresPorLinha)
			t.linhas[k][j] = celulaDoc{formatar(motor.ValorMes, v.Mes), estiloTexto{tamanho: tamanhoTabela}}
			t.linhas[k][j+1] = celulaDoc{valorDeIndice(v.Valor), estiloTexto{tamanho: tamanhoTabela, direita: true}}
		}
		tabelaWord(b, t)
	}
}

// valorDeIndice escreve o valor do índice com ao menos duas casas e ponto de milhar (0,60; 1.045,00).
func valorDeIndice(v string) string {
	s, _ := decimalBR(v, max(casasDecimais(v), 2), true)
	return s
}

// observacoesDocx só aparece quando há observação ou ajuste do Caco.
func observacoesDocx(b *strings.Builder, c motor.Calculo) {
	tem := c.Observacoes != nil && strings.TrimSpace(*c.Observacoes) != ""
	if !tem && len(c.AjustesDoCaco) == 0 {
		return
	}
	titulo(b, "Observações")
	if tem {
		for _, p := range strings.Split(*c.Observacoes, "\n") {
			paragrafo(b, p, estiloTexto{})
		}
	}
	if len(c.AjustesDoCaco) == 0 {
		return
	}
	subtitulo(b, "Ajustes feitos pelo Caco a partir das observações")
	t := tabelaDoc{largura: larguraRetrato}
	for _, r := range []string{"Campo", "De", "Para", "Trecho"} {
		t.cab = append(t.cab, cabecalhoDoc(r, false, tamanhoTabela))
	}
	e := estiloTexto{tamanho: tamanhoTabela}
	for _, aj := range c.AjustesDoCaco {
		t.linhas = append(t.linhas, []celulaDoc{{aj.Campo, e}, {textoDe(aj.De), e}, {textoDe(aj.Para), e},
			{aj.Trecho, estiloTexto{tamanho: tamanhoTabela, italico: true}}})
	}
	tabelaWord(b, t)
}

// avisosDocx fecha o documento com os avisos do motor e os fixos, sem repetir o que o motor já trouxe.
func avisosDocx(b *strings.Builder, lista []string) {
	vistos := map[string]bool{}
	var unicos []string
	for _, av := range lista {
		chave := strings.TrimSuffix(strings.TrimSpace(av), ".")
		if chave == "" || vistos[chave] {
			continue
		}
		vistos[chave] = true
		unicos = append(unicos, av)
	}
	if len(unicos) == 0 {
		return
	}
	titulo(b, "Avisos")
	for _, av := range unicos {
		paragrafo(b, "• "+av, estiloTexto{tamanho: tamanhoTexto - 1})
	}
}
