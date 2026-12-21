// Package planilha gera os arquivos de um cálculo gravado (spec 094, cenários 35 e 36): Excel, Word e PDF.
package planilha

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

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
	corpo, paisagem := corpoDocx(c)
	b, err := g.timbrado.DocxComTimbrado(ctx, tenant, corpo, paisagem)
	if err != nil {
		return nil, fmt.Errorf("planilha: docx: %w", err)
	}
	return b, nil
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

// camposDoProcesso são as chaves do grupo "processo" do formulário que vão para o cabeçalho do arquivo.
var camposDoProcesso = []struct{ chave, rotulo string }{
	{"numeroProcesso", "Processo"}, {"vara", "Vara"}, {"cliente", "Cliente"}, {"autor", "Autor"}, {"reu", "Réu"},
}

// cabecalho é o bloco de identificação do cálculo, igual no Excel e no Word.
func cabecalho(c motor.Calculo) []motor.Item {
	r := c.Resultado
	itens := []motor.Item{{Rotulo: "Data base", Valor: r.DataBase, Tipo: motor.ValorData}}
	if !c.CriadoEm.IsZero() {
		itens = append(itens, motor.Item{Rotulo: "Calculado em", Valor: c.CriadoEm.Format("2006-01-02"), Tipo: motor.ValorData})
	}
	itens = append(itens, motor.Item{Rotulo: "Versão das regras", Valor: r.VersaoRegras, Tipo: motor.ValorTexto})
	var form map[string]any
	_ = json.Unmarshal(c.Formulario, &form) // formulário que não é objeto só fica sem os dados do processo
	for _, p := range camposDoProcesso {
		if s, ok := form[p.chave].(string); ok && strings.TrimSpace(s) != "" {
			itens = append(itens, motor.Item{Rotulo: p.rotulo, Valor: s, Tipo: motor.ValorTexto})
		}
	}
	return itens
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
