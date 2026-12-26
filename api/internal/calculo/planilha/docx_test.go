package planilha

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// calculoLargo enche a tabela de 9 colunas do exemplo com valores grandes, para ela não caber em retrato.
func calculoLargo() motor.Calculo {
	c := calculoDeExemplo()
	verbas := c.Resultado.Tabelas[1]
	for _, col := range verbas.Colunas[1:] {
		verbas.Linhas[0].Valores[col.Chave] = motor.Texto("-1234567.89")
	}
	return c
}

// A tabela larga vai numa seção em paisagem; a última seção (critérios) volta a retrato.
func TestDocxSecaoPaisagem(t *testing.T) {
	if strings.Contains(corpoDocx(calculoDeExemplo()), "landscape") {
		t.Error("tabela de 9 colunas curtas foi para paisagem; cabia em retrato")
	}
	for nome, tb := range map[string]timbradoDeTeste{"com timbrado": {novoTimbrado(t)}, "sem timbrado": {}} {
		b, _, err := Novo(tb, nil).Gerar(context.Background(), pgtype.UUID{}, "docx", calculoLargo())
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		doc := partes(t, b)["word/document.xml"]
		if strings.Contains(doc, marcaCabecalho) {
			t.Errorf("%s: marca do cabeçalho ficou no documento", nome)
		}
		secoes := strings.Count(doc, "<w:sectPr>")
		if secoes != 3 || !strings.Contains(doc, `w:orient="landscape"`) {
			t.Errorf("%s: %d seções, quero 3 com uma em paisagem", nome, secoes)
		}
		querCab := 0
		if nome == "com timbrado" {
			querCab = secoes
		}
		if n := strings.Count(doc, refCabecalho); n != querCab {
			t.Errorf("%s: %d referências ao cabeçalho, quero %d", nome, n, querCab)
		}
		if n := strings.Count(doc, refRodape); n != secoes {
			t.Errorf("%s: %d referências ao rodapé, quero %d", nome, n, secoes)
		}
	}
}

func TestDocxEstilos(t *testing.T) {
	corpo := corpoDocx(calculoDeExemplo())
	for _, q := range []string{
		`w:fill="` + corTitulo + `"`, `<w:color w:val="` + corBranco + `"/>`, `w:fill="` + corZebra + `"`,
		`<w:top w:val="single" w:sz="12" w:space="0" w:color="` + corTitulo + `"/>`, "<w:tblHeader/>", "<w:cantSplit/>",
		`<w:tblLayout w:type="fixed"/>`, esc("Memória de cálculo"), "Quadro-resumo", "Critérios adotados",
	} {
		if !strings.Contains(corpo, q) {
			t.Errorf("corpo sem %q", q)
		}
	}
	if strings.Contains(corpo, "Padrão") || strings.Contains(corpo, ">IA<") {
		t.Error("coluna Padrão ou selo IA no documento")
	}
}

func TestDocxPrescritaSemSituacao(t *testing.T) {
	c := calculoDeExemplo()
	c.Resultado.Tabelas[0].Linhas[0].Valores["situacao"] = nil
	if !strings.Contains(corpoDocx(c), "12/2018 (prescrita)") {
		t.Error("linha prescrita sem a palavra prescrita")
	}
}

func TestDocxTabelaVaziaEAvisos(t *testing.T) {
	c := calculoDeExemplo()
	c.Resultado.Tabelas = append(c.Resultado.Tabelas, motor.Tabela{Titulo: "Parcelas prescritas", Colunas: c.Resultado.Tabelas[0].Colunas})
	c.Resultado.Avisos = append(c.Resultado.Avisos, strings.TrimSuffix(avisoFixo, "."))
	corpo := corpoDocx(c)
	if !strings.Contains(corpo, "Nenhuma linha.") {
		t.Error("tabela vazia sem o aviso de nenhuma linha")
	}
	if n := strings.Count(corpo, "confira antes de protocolar"); n != 1 {
		t.Errorf("aviso fixo %d vezes, quero 1", n)
	}
	sem := calculoDeExemplo()
	sem.Observacoes, sem.AjustesDoCaco = nil, nil
	if strings.Contains(corpoDocx(sem), "Observações") {
		t.Error("seção Observações sem observação")
	}
}

func TestCabecalhoRotulosDoTipo(t *testing.T) {
	form, _ := json.Marshal(map[string]any{"numeroProcesso": "0020123-45.2026.5.04.0001", "vara": "1ª VT",
		"autor": "João", "reu": "Empresa", "documentoReu": "00.000.000/0001-00"})
	c := motor.Calculo{Tipo: "trabalhista_rescisao_e_verbas", Formulario: form,
		Resultado: motor.Resultado{DataBase: "2026-11-30", VersaoRegras: "2026-12-20"}}
	var rotulos []string
	for _, it := range cabecalho(c) {
		rotulos = append(rotulos, it.Rotulo)
	}
	quer := "Processo,Vara do Trabalho,Reclamante,Reclamada,Data base,Versão das regras"
	if got := strings.Join(rotulos, ","); got != quer {
		t.Errorf("rótulos = %s, quero %s", got, quer)
	}
}

// O número não quebra: a coluna de moeda recebe ao menos a largura do maior valor; o texto divide o resto.
func TestLargurasNumeroInteiro(t *testing.T) {
	e := estiloTexto{tamanho: tamanhoTabela}
	n := estiloTexto{tamanho: tamanhoTabela, direita: true}
	longo := strings.Repeat("fundamento longo ", 20)
	td := tabelaDoc{largura: larguraRetrato, cab: []celulaDoc{cabecalhoDoc("Texto", false, tamanhoTabela), cabecalhoDoc("Valor", true, tamanhoTabela)},
		linhas: [][]celulaDoc{{{longo, e}, {"R$ 1.234.567,89", n}}}}
	l := largurasDasColunas(td, 2)
	if l[1] < emTwips(15, tamanhoTabela) || l[0]+l[1] > larguraRetrato {
		t.Errorf("larguras %v: moeda apertada ou tabela maior que a página", l)
	}
	if !cabeNaLargura(td) {
		t.Error("tabela de duas colunas não coube em retrato")
	}
}
