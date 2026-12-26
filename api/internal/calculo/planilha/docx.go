package planilha

import (
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// colunasEmPaisagem: tabela com mais colunas que isto, se não couber em retrato, vai numa seção em paisagem;
// colunasLargas pede a fonte menor.
const (
	colunasEmPaisagem = 8
	colunasLargas     = 12
)

// corpoDocx escreve o corpo do Word do cálculo, na ordem da tela do resultado (spec 094, design §4).
func corpoDocx(c motor.Calculo) string {
	r := c.Resultado
	var b strings.Builder
	blocoDeTitulo(&b, r.Titulo)
	identificacao(&b, cabecalho(c))
	quadroResumo(&b, r.Resumo)
	paisagem := false
	for _, t := range r.Tabelas {
		if len(t.Linhas) == 0 {
			titulo(&b, t.Titulo)
			paragrafo(&b, "Nenhuma linha.", estiloTexto{italico: true, cor: corPrescrita})
			continue
		}
		td := tabelaDoMotor(t)
		if larga := len(t.Colunas) > colunasEmPaisagem && !cabeNaLargura(td); larga != paisagem {
			fimDeSecao(&b, paisagem)
			paisagem = larga
		}
		if paisagem {
			td.largura = larguraPaisagem
		}
		titulo(&b, t.Titulo)
		tabelaWord(&b, td)
	}
	if paisagem {
		fimDeSecao(&b, true)
	}
	criteriosDocx(&b, r)
	indicesDocx(&b, r.Indices)
	observacoesDocx(&b, c)
	avisosDocx(&b, append(append([]string{}, r.Avisos...), avisos(c.Tipo)...))
	return b.String()
}

// cabecalhoDoc é a célula do cabeçalho de tabela: negrito branco sobre Royal Deep Blue (o fundo vem da linha).
func cabecalhoDoc(rotulo string, direita bool, tamanho int) celulaDoc {
	return celulaDoc{rotulo, estiloTexto{negrito: true, cor: corBranco, tamanho: tamanho, direita: direita}}
}

// tabelaDoMotor monta a tabela do resultado em retrato: números à direita, prescrita em itálico cinza e o total.
func tabelaDoMotor(t motor.Tabela) tabelaDoc {
	tam := tamanhoTabela
	if len(t.Colunas) > colunasLargas {
		tam = tamanhoTabelaLarga
	}
	td := tabelaDoc{largura: larguraRetrato, cab: make([]celulaDoc, len(t.Colunas))}
	for i, col := range t.Colunas {
		td.cab[i] = cabecalhoDoc(col.Rotulo, aDireita(col.Tipo), tam)
	}
	for _, l := range t.Linhas {
		td.linhas = append(td.linhas, linhaDoMotor(t, l, tam))
	}
	if temTotal(t) {
		td.total = totalDoc(t, tam)
	}
	return td
}

func linhaDoMotor(t motor.Tabela, l motor.Linha, tam int) []celulaDoc {
	e := estiloTexto{tamanho: tam, negrito: l.Marca == motor.MarcaSubtotal || l.Marca == motor.MarcaTotal}
	prescrita := l.Marca == motor.MarcaPrescrita
	if prescrita {
		e.italico, e.cor = true, corPrescrita
	}
	linha := make([]celulaDoc, len(t.Colunas))
	dita := false
	for i, col := range t.Colunas {
		ec := e
		ec.direita = aDireita(col.Tipo)
		linha[i] = celulaDoc{formatar(col.Tipo, valor(l, col.Chave)), ec}
		dita = dita || strings.Contains(strings.ToLower(linha[i].texto), "prescrit")
	}
	if prescrita && !dita && len(linha) > 0 {
		linha[0].texto += " (prescrita)"
	}
	return linha
}

func totalDoc(t motor.Tabela, tam int) []celulaDoc {
	linha := make([]celulaDoc, len(t.Colunas))
	rotulo := false
	for i, col := range t.Colunas {
		e := estiloTexto{negrito: true, tamanho: tam, direita: aDireita(col.Tipo)}
		switch {
		case col.Somar:
			linha[i] = celulaDoc{formatar(col.Tipo, total(t, col.Chave)), e}
		case !rotulo:
			e.direita = false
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

func criteriosDocx(b *strings.Builder, r motor.Resultado) {
	if len(r.Criterios) > 0 {
		titulo(b, "Critérios adotados")
		t := tabelaDoc{largura: larguraRetrato, cab: []celulaDoc{cabecalhoDoc("Critério", false, tamanhoTabela),
			cabecalhoDoc("Escolha", false, tamanhoTabela), cabecalhoDoc("Fonte", false, tamanhoTabela)}}
		for _, cr := range r.Criterios {
			escolha := cr.Escolha
			if cr.PorForcaDoTitulo {
				escolha += " (por força do título)"
			}
			e := estiloTexto{tamanho: tamanhoTabela}
			t.linhas = append(t.linhas, []celulaDoc{{cr.Rotulo, estiloTexto{tamanho: tamanhoTabela, negrito: true}}, {escolha, e}, {cr.Fonte, e}})
		}
		tabelaWord(b, t)
	}
	if len(r.Fundamentos) > 0 {
		subtitulo(b, "Fundamentos")
		for _, f := range r.Fundamentos {
			paragrafo(b, "• "+f, estiloTexto{tamanho: tamanhoTexto - 1})
		}
	}
}
