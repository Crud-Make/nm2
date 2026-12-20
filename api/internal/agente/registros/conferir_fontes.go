package registros

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

var (
	reMarcaFonte = regexp.MustCompile(`\[(\d{1,2})\]`)
	reFraseFonte = regexp.MustCompile(`\.\s+|\n`)
	reDigito     = regexp.MustCompile(`\d`)
)

// fontesAmarradas: com mais de uma fonte, cada frase com número traz o [n] da fonte dele, e o número é daquela
// fonte (ou de uma das marcadas); "Total: 8 e 5." sem [n] não passa, para 8 e 5 não trocarem de lugar.
func fontesAmarradas(texto string, c *colhido) bool {
	if len(c.consultasDistintas()) < 2 {
		return true
	}
	for _, frase := range reFraseFonte.Split(texto, -1) {
		marcas := reMarcaFonte.FindAllStringSubmatch(frase, -1)
		resto := reOrdinal.ReplaceAllString(reMarcaFonte.ReplaceAllString(frase, " "), " ")
		if !reDigito.MatchString(semDatasCruas(semHashes(normalizar(resto), c))) {
			continue
		}
		if len(marcas) == 0 || !numerosDasFontes(resto, marcas, c) {
			return false
		}
	}
	return true
}

// numerosDasFontes: todo número da frase é um número devolvido por uma das fontes marcadas.
func numerosDasFontes(frase string, marcas [][]string, c *colhido) bool {
	daFonte := novoColhido()
	for _, m := range marcas {
		n, _ := strconv.Atoi(m[1])
		if n < 1 || n > len(c.fontes) {
			return false
		}
		daFonte.guardar(c.fontes[n-1].ferramenta, nil, ia.Resultado{Conteudo: string(c.fontes[n-1].dado)})
	}
	t, _ := semDatas(semHashes(normalizar(frase), c), daFonte)
	return numerosConferem(t, daFonte)
}

// semDatasCruas tira datas e meses escritos com dígito, sem conferir (a conferência de data é a de conferir).
func semDatasCruas(t string) string {
	for _, re := range []*regexp.Regexp{reDiaBR, reDiaISO, reMesISO, reMesBR, reMesNome} {
		t = re.ReplaceAllString(t, " ")
	}
	return strings.TrimSpace(t)
}

// semMarcas tira as marcas [n] de fontes que existem, para o n não ser lido como número da resposta.
func semMarcas(t string, c *colhido) string {
	return reMarcaFonte.ReplaceAllStringFunc(t, func(m string) string {
		if n, _ := strconv.Atoi(m[1 : len(m)-1]); n >= 1 && n <= len(c.fontes) {
			return " "
		}
		return m
	})
}

// consultasDistintas: as páginas de uma mesma listagem (mesmos filtros e total, assinatura de página diferente)
// contam como uma consulta só.
func (c *colhido) consultasDistintas() map[string]bool {
	ks := map[string]bool{}
	for _, f := range c.fontes {
		f.assinatura, f.foto = "", ""
		ks[f.linha(false)] = true
	}
	return ks
}
