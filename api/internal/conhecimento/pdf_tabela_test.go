package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// escrito é um texto na posição da página; em imagem, só um retângulo cinza, como o nome que o PDF traz desenhado.
type escrito struct {
	x, y   int
	texto  string
	imagem bool
}

// pdfDe monta um PDF fictício, uma lista de escritos por página.
func pdfDe(paginas ...[]escrito) []byte {
	objs := []string{"<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8 /Length 1 >>\nstream\n0\nendstream"}
	var filhos strings.Builder
	for _, escritos := range paginas {
		var c strings.Builder
		for _, e := range escritos {
			if e.imagem {
				fmt.Fprintf(&c, "q 90 0 0 10 %d %d cm /I Do Q\n", e.x, e.y)
				continue
			}
			fmt.Fprintf(&c, "BT /F 10 Tf %d %d Td (%s) Tj ET\n", e.x, e.y, e.texto)
		}
		n := len(objs) + 1
		fmt.Fprintf(&filhos, "%d 0 R ", n)
		objs = append(objs, fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources << /Font << /F 3 0 R >> /XObject << /I 4 0 R >> >> >>", n+1),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", c.Len(), c.String()))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", filhos.String(), len(paginas))
	return montarPDF(objs)
}

func linhaPDF(y int, celulas ...string) []escrito {
	var es []escrito
	for i, c := range celulas {
		if c != "" {
			es = append(es, escrito{x: 50 + i*170, y: y, texto: c})
		}
	}
	return es
}

func TestTextoDe_PDFComTabelaJuntaNomeEValor(t *testing.T) {
	pdf := pdfDe(slices.Concat(linhaPDF(740, "Tabela de servicos"), linhaPDF(710, "Servico", "Avulso", "Mensal"),
		linhaPDF(690, "Consulta inicial", "R$ 100,00", "R$ 90,00"), linhaPDF(670, "Parecer escrito", "R$ 200,00", "R$ 180,00"),
		linhaPDF(650, "Audiencia", "R$ 300,00", "R$ 270,00")))
	texto, err := TextoDe(t.Context(), pdf)
	if err != nil {
		t.Fatal(err)
	}
	quero := "Servico | Avulso | Mensal\nConsulta inicial | R$ 100,00 | R$ 90,00\nParecer escrito | R$ 200,00 | R$ 180,00\nAudiencia | R$ 300,00 | R$ 270,00\n"
	if !strings.Contains(texto, quero) || !strings.HasPrefix(texto, "Tabela de servicos\n") {
		t.Fatalf("texto = %q", texto)
	}
}

// Como o LibreOffice grava: nome quebrado em volta do valor centralizado, colunas de valor quase coladas, R$ com espaço
// que não quebra e linhas em branco entre as linhas da tabela.
func TestPaginaDeTabela_NomeQuebradoEColunaEstreita(t *testing.T) {
	got := paginaDeTabela(`Texto de abertura.

Serviço                                      Avulso       Mensal

Consulta inicial com análise de documentos
                                             R$ 100,00    R$ 90,00
e parecer por escrito

Parecer                                      R$ 1.200,00 10%

Audiência                                    R$` + "\u00a0" + `300,00    -

Valores válidos por trinta dias.
`)
	quero := `Texto de abertura.

Serviço | Avulso | Mensal
Consulta inicial com análise de documentos e parecer por escrito | R$ 100,00 | R$ 90,00
Parecer | R$ 1.200,00 | 10%
Audiência | R$ 300,00 | -

Valores válidos por trinta dias.
`
	if got != quero {
		t.Fatalf("página = %s", got)
	}
}

func TestTextoDe_PDFEmColunasSegueNaLeituraNormal(t *testing.T) {
	var pagina []escrito
	for i := range 6 {
		pagina = append(pagina, escrito{x: 40, y: 740 - 12*i, texto: fmt.Sprintf("esquerda %d com frase corrida que segue", i)},
			escrito{x: 330, y: 740 - 12*i, texto: fmt.Sprintf("direita %d com outra frase que nao se mistura", i)})
	}
	pdf := emMemoria(pdfDe(pagina))
	normal, err := pdftotext(t.Context(), pdf, prazoPDF)
	if err != nil {
		t.Fatal(err)
	}
	texto, err := lerPDF(t.Context(), pdf, prazoPDF)
	if err != nil || texto != normal || strings.Index(texto, "esquerda 5") > strings.Index(texto, "direita 0") {
		t.Fatalf("texto = %q (%v)", texto, err)
	}
}

// iaDeTabela devolve a leitura de cada página, na ordem, ou o erro.
type iaDeTabela struct {
	iaFalsa
	lidas []string
	err   error
}

func (f *iaDeTabela) LerPDF(context.Context, pgtype.UUID, []byte) (string, error) {
	f.pdfs++
	if f.err != nil {
		return "", f.err
	}
	return f.lidas[f.pdfs-1], nil
}

// nomesEmImagem é a tabela com título, cabeçalho e nomes desenhados e só os valores em texto; a primeira página é texto.
func nomesEmImagem() []byte {
	pagina := []escrito{{x: 50, y: 740, imagem: true}, {x: 220, y: 720, imagem: true}}
	for i := range 4 {
		y := 690 - 40*i
		pagina = append(pagina, escrito{x: 50, y: y, imagem: true})
		pagina = append(pagina, linhaPDF(y, "", fmt.Sprintf("R$ %d11", i+1), fmt.Sprintf("R$ %d.222", i+1))...)
	}
	return pdfDe(linhaPDF(740, "Proposta comercial de exemplo."), pagina)
}

const tabelaLida = "Plano | Avulso | Mensal\nBasico | R$ 111 | R$ 1.222\nMedio | R$ 211 | R$ 2.222\n[ilegível] | R$ 311 | R$ 3.222\nCompleto | R$ 411 | R$ 4.222"

func TestTrechosDe_TabelaComNomesEmImagem(t *testing.T) {
	casos := []struct {
		caso   string
		ia     *iaDeTabela
		motivo string
	}{
		{"lida", &iaDeTabela{lidas: []string{tabelaLida}}, ""},
		{"dígito errado", &iaDeTabela{lidas: []string{strings.Replace(tabelaLida, "2.222", "2.722", 1)}}, "não bateram"},
		{"sem os nomes", &iaDeTabela{lidas: []string{"R$ 111\nR$ 1.222\nR$ 211\nR$ 2.222\nR$ 311\nR$ 3.222\nR$ 411\nR$ 4.222"}}, "não achou os nomes"},
		{"teto", &iaDeTabela{err: ErrTetoIA}, "teto"},
		{"fora do ar", &iaDeTabela{err: errors.New("503")}, "não respondeu"},
		{"sem leitor", nil, "não está ligada"},
	}
	for _, c := range casos {
		t.Run(c.caso, func(t *testing.T) {
			s := servicoComDisco(t)
			if c.ia != nil {
				s.LigarMidia(c.ia)
			}
			trechos, estado, motivo, err := s.trechosDe(t.Context(), arquivoGuardado(t, s, nomesEmImagem()))
			if err != nil || estado != "" || c.ia != nil && c.ia.pdfs != 1 {
				t.Fatalf("estado %q erro %v ia %+v", estado, err, c.ia)
			}
			tudo := strings.Join(trechos, "\n")
			if !strings.Contains(tudo, "Proposta comercial") {
				t.Fatalf("perdeu a página de texto: %q", trechos)
			}
			if c.motivo == "" {
				if motivo != "" || !strings.Contains(tudo, tabelaLida) {
					t.Fatalf("motivo %q trechos %q", motivo, trechos)
				}
				return
			}
			if !strings.HasPrefix(motivo, "Lida em parte (página 2)") || !strings.Contains(motivo, c.motivo) ||
				strings.Contains(tudo, "R$") || !strings.Contains(tudo, "[Página 2: tabela não lida.") {
				t.Fatalf("motivo %q trechos %q", motivo, trechos)
			}
		})
	}
}

// A refeita não paga de novo a leitura por IA do que a versão ativa já tem.
func TestTrechosDe_RefeitaNaoReleDigitalizado(t *testing.T) {
	s := servicoComDisco(t)
	ia := &iaFalsa{}
	s.LigarMidia(ia)
	f := arquivoGuardado(t, s, pdfVazio())
	f.ModeloAtivo.String = "text-embedding-3-small"
	if !jaIndexada(f) {
		t.Fatal("a fonte do teste devia contar como indexada")
	}
	if _, _, _, err := s.trechosDe(t.Context(), f); !errors.Is(err, errJaLidaPorIA) || ia.pdfs != 0 {
		t.Fatalf("erro %v, leituras %d", err, ia.pdfs)
	}
}
