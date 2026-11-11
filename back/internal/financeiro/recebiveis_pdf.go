package financeiro

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// linhasNoPDFMax é o teto de parcelas num PDF; acima disso a pessoa estreita o intervalo (422).
const linhasNoPDFMax = 500

// ErrPDFGrande é o intervalo com parcelas demais para um PDF.
var ErrPDFGrande = errors.New("parcelas demais para o PDF")

// RecebiveisPDF gera o PDF dos recebíveis do intervalo (item 15), no servidor.
func RecebiveisPDF(ctx context.Context, b Banco, tenant pgtype.UUID, f FiltroRecebiveis, agora time.Time) ([]byte, error) {
	f.Pagina = 1
	p, err := ListarRecebiveis(ctx, b, tenant, f, linhasNoPDFMax, agora)
	if err != nil {
		return nil, err
	}
	if p.Total > linhasNoPDFMax {
		return nil, ErrPDFGrande
	}
	return montarPDF(paginasDosRecebiveis(f, p.Itens)), nil
}

// paginasDosRecebiveis põe o título, o cabeçalho da tabela em cada página e o total no fim.
func paginasDosRecebiveis(f FiltroRecebiveis, itens []Recebivel) [][]linhaPDF {
	titulo := fmt.Sprintf("Recebíveis de %s a %s", f.De.Format("02/01/2006"), f.Ate.Format("02/01/2006"))
	var paginas [][]linhaPDF
	var pagina []linhaPDF
	y := 0.0
	novaPagina := func() {
		if pagina != nil {
			paginas = append(paginas, pagina)
		}
		pagina = []linhaPDF{{x: margem, y: alturaA4 - margem, tamanho: 14, negrito: true, texto: titulo}}
		pagina = append(pagina, linhaDaTabela(alturaA4-margem-30, true, "Vencimento", "Cliente", "Descrição", "Parcela", "Situação", "Valor")...)
		y = alturaA4 - margem - 30 - alturaLinha
	}
	novaPagina()
	var total int64
	for _, r := range itens {
		if y < margem+2*alturaLinha {
			novaPagina()
		}
		total += r.ValorCentavos
		pagina = append(pagina, linhaDaTabela(y, false, r.Vencimento[8:10]+"/"+r.Vencimento[5:7], cortar(r.Contato.Nome, 28),
			cortar(r.Descricao, 30), fmt.Sprint(r.Numero), r.Situacao, reais(r.ValorCentavos))...)
		y -= alturaLinha
	}
	pagina = append(pagina, linhaPDF{x: margem, y: y - 6, tamanho: corpoFonte + 1, negrito: true, texto: fmt.Sprintf("%d parcelas", len(itens))},
		linhaPDF{x: larguraA4 - margem, y: y - 6, tamanho: corpoFonte + 1, negrito: true, direita: true, texto: reais(total)})
	return append(paginas, pagina)
}

func linhaDaTabela(y float64, negrito bool, colunas ...string) []linhaPDF {
	xs := []float64{margem, 100, 260, 420, 460}
	linhas := make([]linhaPDF, 0, len(colunas))
	for i, texto := range colunas[:len(colunas)-1] {
		linhas = append(linhas, linhaPDF{x: xs[i], y: y, tamanho: corpoFonte, negrito: negrito, texto: texto})
	}
	return append(linhas, linhaPDF{x: larguraA4 - margem, y: y, tamanho: corpoFonte, negrito: negrito, direita: true, texto: colunas[len(colunas)-1]})
}

// reais formata centavos como "R$ 1.234,56" sem passar por float.
func reais(centavos int64) string {
	sinal := ""
	if centavos < 0 {
		sinal, centavos = "-", -centavos
	}
	inteiro := fmt.Sprint(centavos / 100)
	var b strings.Builder
	for i, d := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	return fmt.Sprintf("%sR$ %s,%02d", sinal, b.String(), centavos%100)
}

func recebiveisPDFHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, invalido := filtroRecebiveisDe(r)
		if invalido != "" {
			sessao.Problema(w, http.StatusBadRequest, invalido)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		pdf, err := RecebiveisPDF(r.Context(), b, tenant, f, time.Now())
		if errors.Is(err, ErrPDFGrande) {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Mais de 500 parcelas no intervalo; escolha um intervalo menor")
			return
		}
		if err != nil {
			falhar(w, r, "pdf dos recebíveis", err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="recebiveis-`+f.De.Format(time.DateOnly)+`.pdf"`)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if _, err := w.Write(pdf); err != nil {
			slog.WarnContext(r.Context(), "financeiro: escrever pdf", "erro", err)
		}
	}
}
