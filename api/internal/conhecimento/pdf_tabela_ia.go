package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// prazoTabelas é o tempo de todas as páginas de um arquivo na leitura por IA: sobra do prazo do job (prazoIndexar)
// para a extração e o embedding.
const prazoTabelas = 6 * time.Minute

// avisoTabelaNaoLida fica no lugar dos valores sem nome: a busca acha a tabela e o Caco diz que ela não foi lida.
const avisoTabelaNaoLida = "[Página %d: tabela não lida. Os nomes dos itens estão em imagem no arquivo; não informe valores desta página, peça para conferir o original.]"

var numeroNoTexto = regexp.MustCompile(`\d(?:[\d.,]*\d)?`)

// ehPDF reconhece o PDF pelos bytes.
func ehPDF(c *io.SectionReader) bool { return strings.HasPrefix(string(cabecaDe(c)), "%PDF-") }

// paginasSemNome devolve as páginas (a partir de 0) com valores sem nome: a página é quase só isso ou tem imagem, onde
// os nomes devem estar.
func paginasSemNome(ctx context.Context, c *io.SectionReader, texto string, prazo time.Duration) []int {
	var paginas []int
	var comImagem map[int]bool
	for i, p := range strings.Split(texto, "\f") {
		sem, nomeadas, comTexto := valoresSemNome(p)
		if len(sem) == 0 || nomeadas >= len(sem) {
			continue
		}
		if comTexto >= len(sem) {
			if comImagem == nil {
				comImagem = paginasComImagem(ctx, c, prazo)
			}
			if !comImagem[i] {
				continue
			}
		}
		paginas = append(paginas, i)
	}
	return paginas
}

// paginasComImagem lê a lista do pdfimages (poppler); sem ela, nenhuma página conta como tendo imagem.
func paginasComImagem(ctx context.Context, c *io.SectionReader, prazo time.Duration) map[int]bool {
	com := map[int]bool{}
	pdf := noDisco(c)
	if pdf == "" {
		return com
	}
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	lista, err := exec.CommandContext(ctx, "pdfimages", "-list", pdf).Output() //nolint:gosec // caminho do nosso disco
	if err != nil {
		slog.WarnContext(ctx, "conhecimento.pdfimages", "erro", err)
	}
	for l := range strings.Lines(string(lista)) {
		if cs := strings.Fields(l); len(cs) > 0 {
			if n, err := strconv.Atoi(cs[0]); err == nil {
				com[n-1] = true
			}
		}
	}
	return com
}

// completarPaginas manda à leitura por IA as páginas de valores sem nome e troca o texto delas pelo lido. A que não deu
// fica sem os valores e com o aviso no lugar, e o motivo volta para a tela. Erro só se o job foi interrompido.
func (s *Servico) completarPaginas(ctx context.Context, f db.LerFonteRow, c *io.SectionReader, texto string) (novo, motivo string, err error) {
	sem := paginasSemNome(ctx, c, texto, s.prazoPDF)
	if len(sem) == 0 {
		return texto, "", nil
	}
	pode, err := s.podeLerPorIA(ctx, f)
	if err != nil {
		return "", "", err
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoTabelas)
	defer cancelar()
	paginas := strings.Split(texto, "\f")
	var fora, porque []string
	for i, p := range sem {
		lida, falta := "", fmt.Sprintf("a leitura da imagem vai até %d páginas dessas por arquivo", paginasPorParte)
		switch {
		case !pode:
			falta = "a leitura da imagem de arquivo já guardado só é feita a pedido (Indexar de novo)"
		case i < paginasPorParte:
			lida, falta = s.lerPaginaDeTabela(ctxIA, f.TenantID, c, p+1, paginas[p])
		}
		if ctx.Err() != nil {
			return "", "", fmt.Errorf("ler tabela por ia: %w", ctx.Err())
		}
		if falta != "" {
			lida = semOsValores(paginas[p]) + "\n\n" + fmt.Sprintf(avisoTabelaNaoLida, p+1)
			fora = append(fora, strconv.Itoa(p+1))
			if !slices.Contains(porque, falta) {
				porque = append(porque, falta)
			}
		}
		paginas[p] = "\n\n" + lida + "\n\n"
	}
	if len(fora) > 0 {
		motivo = fmt.Sprintf("Lida em parte (página %s): os nomes dos itens da tabela estão em imagem e %s. Os valores dali não entram na busca. Envie a tabela em texto para o Caco responder por ela.",
			strings.Join(fora, ", "), strings.Join(porque, "; "))
	}
	return strings.Join(paginas, "\f"), motivo, nil
}

// podeLerPorIA diz se as páginas do arquivo podem ir ao modelo. A refeita automática alcança tudo o que está guardado, também
// documento de cliente, então só manda o oficial e vigente do escritório (spec 103); o resto espera alguém pedir.
// Arquivo novo segue a leitura de sempre.
func (s *Servico) podeLerPorIA(ctx context.Context, f db.LerFonteRow) (bool, error) {
	ativo := max(f.FragmentadorAtivo, -f.FragmentadorAtivo)
	if !jaIndexada(f) || ativo >= fragmentadorAtual {
		return true, nil
	}
	fontes, err := db.New(s.pool).FontesInstitucionais(ctx, f.TenantID)
	if err != nil {
		return false, fmt.Errorf("listar material institucional: %w", err)
	}
	return slices.Contains(fontes, db.FontesInstitucionaisRow{ID: f.ID, Situacao: situacaoOficial}), nil
}

// lerPaginaDeTabela lê uma página pela IA e só a aceita com os nomes e com todos os valores que o arquivo tem em texto;
// falta diz por que não deu.
func (s *Servico) lerPaginaDeTabela(ctx context.Context, tenant pgtype.UUID, c *io.SectionReader, pagina int, original string) (lida, falta string) {
	pdf := noDisco(c)
	if s.midia == nil || pdf == "" {
		return "", "a leitura da imagem não está ligada"
	}
	lida, err := s.lerPagina(ctx, tenant, pdf, pagina)
	switch {
	case errors.Is(err, ErrTetoIA):
		return "", "o gasto do mês chegou ao teto"
	case err != nil:
		slog.WarnContext(ctx, "conhecimento.tabela_por_ia", "tenant_id", tenant.String(), "pagina", pagina, "erro", err)
		return "", "a leitura da imagem não respondeu"
	case !valoresConferem(original, lida):
		return "", "os valores lidos na imagem não bateram com os do arquivo"
	case !temNomes(lida):
		return "", "a leitura da imagem não achou os nomes"
	}
	return lida, ""
}

func (s *Servico) lerPagina(ctx context.Context, tenant pgtype.UUID, pdf string, pagina int) (string, error) {
	dir, err := os.MkdirTemp("", "tabela-*")
	if err != nil {
		return "", fmt.Errorf("pasta da página: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	ctxCmd, cancelar := context.WithTimeout(ctx, s.prazoPDF)
	defer cancelar()
	caminho, err := recortar(ctxCmd, dir, pdf, pagina, pagina)
	if err != nil {
		return "", err
	}
	dados, err := lerParteDoPDF(caminho)
	if err != nil {
		return "", err
	}
	return s.midia.LerPDF(ctx, tenant, dados)
}

// temNomes diz se a leitura trouxe a tabela com nome: nenhum bloco só de valores, ou ao menos o cabeçalho das colunas.
func temNomes(lida string) bool {
	if sem, _, _ := valoresSemNome(lida); len(sem) == 0 {
		return true
	}
	return slices.ContainsFunc(strings.Split(lida, "\n"), func(l string) bool {
		cs := celulasDe(l)
		return len(cs) > 1 && slices.ContainsFunc(cs, ehTexto)
	})
}

// valoresConferem diz se todo valor que o arquivo tem em texto está na leitura, tantas vezes quantas aparece.
func valoresConferem(original, lida string) bool {
	na := map[string]int{}
	for _, n := range numeroNoTexto.FindAllString(lida, -1) {
		na[soDigitos(n)]++
	}
	for l := range strings.Lines(original) {
		for _, c := range celulasDe(strings.TrimSpace(l)) {
			if !valorForte.MatchString(c) {
				continue
			}
			n := soDigitos(numeroNoTexto.FindString(c))
			if na[n]--; na[n] < 0 {
				return false
			}
		}
	}
	return true
}

// soDigitos iguala "1.500,00", "1500,00" e "1.500".
func soDigitos(n string) string {
	return strings.NewReplacer(".", "", ",", "").Replace(strings.TrimSuffix(n, ",00"))
}

// semOsValores tira da página as linhas de valor sem nome e deixa o resto do texto.
func semOsValores(pagina string) string {
	sem, _, _ := valoresSemNome(pagina)
	var fica []string
	for i, l := range strings.Split(pagina, "\n") {
		if !sem[i] {
			fica = append(fica, l)
		}
	}
	return strings.TrimSpace(strings.Join(fica, "\n"))
}
