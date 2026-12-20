package planilha

import (
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// colunasEmPaisagem: tabela com mais colunas que isto gira a página.
const colunasEmPaisagem = 8

// tamanhoTabela é a fonte das tabelas (9 pt) e tamanhoTitulo a dos títulos de seção (13 pt), em meios-pontos.
const (
	tamanhoTabela = 18
	tamanhoTitulo = 26
)

// corpoDocx escreve o corpo do Word do cálculo e diz se a página vai em paisagem.
func corpoDocx(c motor.Calculo) (string, bool) {
	r := c.Resultado
	largura, paisagem := larguraRetrato, false
	for _, t := range r.Tabelas {
		if len(t.Colunas) > colunasEmPaisagem {
			largura, paisagem = larguraPaisagem, true
		}
	}
	var b strings.Builder
	paragrafo(&b, r.Titulo, estiloTexto{negrito: true, centro: true, tamanho: 32})
	for _, it := range cabecalho(c) {
		rotuloValor(&b, it.Rotulo, formatar(it.Tipo, it.Valor))
	}
	titulo(&b, "Quadro-resumo", tamanhoTitulo)
	quadroResumo(&b, r.Resumo, largura)
	for _, t := range r.Tabelas {
		titulo(&b, t.Titulo, tamanhoTitulo)
		tabelaDoMotor(&b, t, largura)
	}
	criteriosDocx(&b, r, largura)
	indicesDocx(&b, r.Indices, largura)
	observacoesDocx(&b, c)
	for _, av := range avisos(c.Tipo) {
		paragrafo(&b, av, estiloTexto{negrito: true})
	}
	return b.String(), paisagem
}

func quadroResumo(b *strings.Builder, itens []motor.Item, largura int) {
	linhas := make([][]celulaDoc, len(itens))
	for i, it := range itens {
		e := estiloTexto{negrito: it.Destaque}
		d := e
		d.direita = it.Tipo != motor.ValorTexto
		linhas[i] = []celulaDoc{{it.Rotulo, e}, {formatar(it.Tipo, it.Valor), d}}
	}
	tabelaWord(b, cabDoc("Item", "Valor"), linhas, largura)
}

// tabelaDoMotor escreve a tabela do resultado: números à direita, prescrita em itálico cinza e a linha de total.
func tabelaDoMotor(b *strings.Builder, t motor.Tabela, largura int) {
	cab := make([]celulaDoc, len(t.Colunas))
	for i, col := range t.Colunas {
		cab[i] = celulaDoc{col.Rotulo, estiloTexto{negrito: true, tamanho: tamanhoTabela, direita: aDireita(col.Tipo)}}
	}
	linhas := make([][]celulaDoc, 0, len(t.Linhas)+1)
	for _, l := range t.Linhas {
		e := estiloTexto{tamanho: tamanhoTabela, negrito: l.Marca == motor.MarcaSubtotal || l.Marca == motor.MarcaTotal}
		if l.Marca == motor.MarcaPrescrita {
			e.italico, e.cinza = true, true
		}
		linha := make([]celulaDoc, len(t.Colunas))
		for i, col := range t.Colunas {
			ec := e
			ec.direita = aDireita(col.Tipo)
			linha[i] = celulaDoc{formatar(col.Tipo, valor(l, col.Chave)), ec}
		}
		linhas = append(linhas, linha)
	}
	if temTotal(t) {
		linhas = append(linhas, totalDoc(t))
	}
	tabelaWord(b, cab, linhas, largura)
}

func totalDoc(t motor.Tabela) []celulaDoc {
	linha := make([]celulaDoc, len(t.Colunas))
	rotulo := false
	for i, col := range t.Colunas {
		e := estiloTexto{negrito: true, tamanho: tamanhoTabela, direita: aDireita(col.Tipo)}
		switch {
		case col.Somar:
			linha[i] = celulaDoc{formatar(col.Tipo, total(t, col.Chave)), e}
		case !rotulo:
			linha[i], rotulo = celulaDoc{"Total", e}, true
		default:
			linha[i] = celulaDoc{"", e}
		}
	}
	return linha
}

func aDireita(tipo string) bool {
	return tipo != motor.ValorTexto && tipo != ""
}

func cabDoc(rotulos ...string) []celulaDoc {
	c := make([]celulaDoc, len(rotulos))
	for i, r := range rotulos {
		c[i] = celulaDoc{r, estiloTexto{negrito: true}}
	}
	return c
}

func criteriosDocx(b *strings.Builder, r motor.Resultado, largura int) {
	titulo(b, "Critérios adotados", tamanhoTitulo)
	linhas := make([][]celulaDoc, len(r.Criterios))
	for i, cr := range r.Criterios {
		escolha := cr.Escolha
		if cr.PorForcaDoTitulo {
			escolha += " (por força do título)"
		}
		linhas[i] = []celulaDoc{{cr.Rotulo, estiloTexto{}}, {escolha, estiloTexto{}}, {cr.Fonte, estiloTexto{}}, {simNao(cr.Padrao), estiloTexto{centro: true}}}
	}
	tabelaWord(b, cabDoc("Critério", "Escolha", "Fonte", "Padrão"), linhas, largura)
	if len(r.Fundamentos) > 0 {
		titulo(b, "Fundamentos", 22)
		for _, f := range r.Fundamentos {
			paragrafo(b, "• "+f, estiloTexto{})
		}
	}
}

// paresPorLinha: os índices saem em 4 pares mês/valor por linha, para a série longa não ocupar páginas.
const paresPorLinha = 4

func indicesDocx(b *strings.Builder, indices []motor.Indice, largura int) {
	titulo(b, "Índices utilizados", tamanhoTitulo)
	for _, ind := range indices {
		nome := ind.Nome
		if ind.Codigo != "" {
			nome += " (SGS " + ind.Codigo + ")"
		}
		paragrafo(b, nome+" — fonte: "+ind.Fonte, estiloTexto{negrito: true})
		var cab []celulaDoc
		for range paresPorLinha {
			cab = append(cab, celulaDoc{"Mês", estiloTexto{negrito: true, tamanho: tamanhoTabela}}, celulaDoc{"Valor", estiloTexto{negrito: true, tamanho: tamanhoTabela, direita: true}})
		}
		var linhas [][]celulaDoc
		for i, v := range ind.Valores {
			if i%paresPorLinha == 0 {
				linhas = append(linhas, make([]celulaDoc, 0, 2*paresPorLinha))
			}
			k := len(linhas) - 1
			linhas[k] = append(linhas[k], celulaDoc{formatar(motor.ValorMes, v.Mes), estiloTexto{tamanho: tamanhoTabela}},
				celulaDoc{formatar(motor.ValorFator, v.Valor), estiloTexto{tamanho: tamanhoTabela, direita: true}})
		}
		for k := range linhas {
			for len(linhas[k]) < 2*paresPorLinha {
				linhas[k] = append(linhas[k], celulaDoc{})
			}
		}
		tabelaWord(b, cab, linhas, largura)
	}
}

func observacoesDocx(b *strings.Builder, c motor.Calculo) {
	titulo(b, "Observações", tamanhoTitulo)
	if c.Observacoes != nil && strings.TrimSpace(*c.Observacoes) != "" {
		for _, p := range strings.Split(*c.Observacoes, "\n") {
			paragrafo(b, p, estiloTexto{})
		}
	} else {
		paragrafo(b, "Sem observações.", estiloTexto{italico: true})
	}
	if len(c.AjustesDoCaco) > 0 {
		paragrafo(b, "Ajustes feitos pelo Caco a partir das observações:", estiloTexto{negrito: true})
		linhas := make([][]celulaDoc, len(c.AjustesDoCaco))
		for i, aj := range c.AjustesDoCaco {
			linhas[i] = []celulaDoc{{aj.Campo, estiloTexto{}}, {textoDe(aj.De), estiloTexto{}}, {textoDe(aj.Para), estiloTexto{}}, {aj.Trecho, estiloTexto{italico: true}}}
		}
		tabelaWord(b, cabDoc("Campo", "De", "Para", "Trecho"), linhas, larguraRetrato)
	}
	for _, av := range c.Resultado.Avisos {
		paragrafo(b, "Aviso: "+av, estiloTexto{})
	}
}
