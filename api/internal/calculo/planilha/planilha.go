// Package planilha gera os arquivos de um cálculo gravado (spec 094, cenários 35 e 36): Excel, Word e PDF.
package planilha

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Tipos MIME devolvidos por Gerar.
const (
	MimeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	MimeDOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	MimePDF  = "application/pdf"
)

// avisoFixo é o aviso de todo arquivo (regra geral 7); avisoCriminal se soma a ele nos tipos criminais.
const (
	avisoFixo     = "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar."
	avisoCriminal = "Requisitos subjetivos (comportamento, exame criminológico) não avaliados."
)

// Timbrado embrulha o corpo XML do Word no pacote das minutas, com o timbrado do escritório e o rodapé numerado.
type Timbrado interface {
	DocxComTimbrado(ctx context.Context, tenant pgtype.UUID, corpo string, paisagem bool) ([]byte, error)
}

// ConversorPDF converte o .docx no soffice (o mesmo das minutas).
type ConversorPDF interface {
	PDFDeDocx(ctx context.Context, tenant pgtype.UUID, docx []byte) ([]byte, error)
}

// Gerador monta os arquivos a partir do resultado gravado, sem recalcular.
type Gerador struct {
	timbrado Timbrado
	pdf      ConversorPDF
}

// Novo cria o Gerador; pdf nil faz todo pedido de PDF sair como motor.ErrPDFIndisponivel.
func Novo(t Timbrado, pdf ConversorPDF) *Gerador {
	return &Gerador{timbrado: t, pdf: pdf}
}

// Gerar devolve o arquivo do cálculo no formato pdf, docx ou xlsx.
func (g *Gerador) Gerar(ctx context.Context, tenant pgtype.UUID, formato string, c motor.Calculo) ([]byte, string, error) {
	switch formato {
	case "xlsx":
		b, err := gerarXLSX(c)
		return b, MimeXLSX, err
	case "docx":
		b, err := g.gerarDocx(ctx, tenant, c)
		return b, MimeDOCX, err
	case "pdf":
		b, err := g.gerarPDF(ctx, tenant, c)
		return b, MimePDF, err
	}
	return nil, "", fmt.Errorf("planilha: formato desconhecido %q", formato)
}

func (g *Gerador) gerarDocx(ctx context.Context, tenant pgtype.UUID, c motor.Calculo) ([]byte, error) {
	corpo := corpoDocx(c)
	b, err := g.timbrado.DocxComTimbrado(ctx, tenant, corpo, false)
	if err != nil {
		return nil, fmt.Errorf("planilha: docx: %w", err)
	}
	return ligarCabecalhoDasSecoes(b)
}

func (g *Gerador) gerarPDF(ctx context.Context, tenant pgtype.UUID, c motor.Calculo) ([]byte, error) {
	if g.pdf == nil {
		return nil, fmt.Errorf("planilha: sem conversor: %w", motor.ErrPDFIndisponivel)
	}
	docx, err := g.gerarDocx(ctx, tenant, c)
	if err != nil {
		return nil, err
	}
	pdf, err := g.pdf.PDFDeDocx(ctx, tenant, docx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", motor.ErrPDFIndisponivel, err)
	}
	return pdf, nil
}

// avisos devolve o aviso fixo e, no criminal, o dos requisitos subjetivos.
func avisos(tipo string) []string {
	if strings.HasPrefix(tipo, "criminal") {
		return []string{avisoFixo, avisoCriminal}
	}
	return []string{avisoFixo}
}

// partesPorArea são os rótulos de vara, autor e réu do formulário de cada área (os mesmos das definicao.go dos
// motores); o tipo que não casa com nenhum prefixo fica com Vara, Autor e Réu.
var partesPorArea = []struct{ prefixo, vara, autor, reu string }{
	{"previdenciario", "Vara", "Segurado", "Réu"},
	{"trabalhista", "Vara do Trabalho", "Reclamante", "Reclamada"},
	{"alimentos", "Vara", "Alimentando (exequente)", "Alimentante (executado)"},
	{"civel", "Vara", "Exequente", "Executado"},
	{"criminal_execucao", "Vara de execução", "Exequente", "Sentenciado"},
}

// camposDoProcesso são as chaves do grupo "processo" do formulário que vão para o cabeçalho do arquivo, na ordem.
func camposDoProcesso(tipo string) []struct{ chave, rotulo string } {
	vara, autor, reu := "Vara", "Autor", "Réu"
	for _, p := range partesPorArea {
		if strings.HasPrefix(tipo, p.prefixo) {
			vara, autor, reu = p.vara, p.autor, p.reu
		}
	}
	return []struct{ chave, rotulo string }{
		{"numeroProcesso", "Processo"}, {"vara", vara}, {"autor", autor}, {"reu", reu}, {"cliente", "Cliente"},
	}
}

// cabecalho é o bloco de identificação do cálculo, igual no Excel e no Word: as partes do processo que vieram
// preenchidas e depois Data base, Calculado em e Versão das regras.
func cabecalho(c motor.Calculo) []motor.Item {
	r := c.Resultado
	var itens []motor.Item
	var form map[string]any
	_ = json.Unmarshal(c.Formulario, &form) // formulário que não é objeto só fica sem os dados do processo
	for _, p := range camposDoProcesso(c.Tipo) {
		if s, ok := form[p.chave].(string); ok && strings.TrimSpace(s) != "" {
			itens = append(itens, motor.Item{Rotulo: p.rotulo, Valor: s, Tipo: motor.ValorTexto})
		}
	}
	for _, it := range []motor.Item{{Rotulo: "Data base", Valor: r.DataBase, Tipo: motor.ValorData},
		{Rotulo: "Calculado em", Valor: dataDe(c.CriadoEm), Tipo: motor.ValorData},
		{Rotulo: "Versão das regras", Valor: r.VersaoRegras, Tipo: motor.ValorTexto}} {
		if it.Valor != "" {
			itens = append(itens, it)
		}
	}
	return itens
}

func dataDe(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.DateOnly)
}

// somaLinha diz se a linha entra no total: prescrita, subtotal e total ficam de fora.
func somaLinha(l motor.Linha) bool {
	return l.Marca == "" || l.Marca == motor.MarcaNormal
}

// total é o total gravado da coluna; sem ele, a soma exata das linhas que entram no total.
func total(t motor.Tabela, chave string) string {
	if v, ok := t.Totais[chave]; ok && v != nil {
		return *v
	}
	soma := new(big.Rat)
	casas := 0
	for _, l := range t.Linhas {
		v := l.Valores[chave]
		if v == nil || !somaLinha(l) || !reDecimal.MatchString(*v) {
			continue
		}
		r, _ := new(big.Rat).SetString(*v)
		soma.Add(soma, r)
		casas = max(casas, casasDecimais(*v))
	}
	return soma.FloatString(casas)
}

// temTotal diz se alguma coluna da tabela pede soma.
func temTotal(t motor.Tabela) bool {
	for _, col := range t.Colunas {
		if col.Somar {
			return true
		}
	}
	return false
}

func valor(l motor.Linha, chave string) string {
	if v := l.Valores[chave]; v != nil {
		return *v
	}
	return ""
}
