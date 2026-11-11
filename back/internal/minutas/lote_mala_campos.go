package minutas

import (
	"fmt"
	"regexp"
	"strings"
)

// reCampo acha {{campo}} no texto do parágrafo (decisão 024).
var reCampo = regexp.MustCompile(`\{\{([^{}]{1,80})\}\}`)

// campoMala é um {{campo}} achado no corpo do .docx; seguro = o editor do Molde troca sem estragar o parágrafo.
type campoMala struct {
	nome     string
	chave    string
	p        *paragrafoMolde
	ini, fim int
	seguro   bool
}

// camposDoModelo lista os campos na ordem do documento; caixa de texto, campo do Word, equação ou {{campo}} que cruza
// tabulação ou quebra de linha não é troca segura.
func camposDoModelo(ps []*paragrafoMolde) []campoMala {
	var cs []campoMala
	for _, p := range ps {
		texto := p.texto()
		for _, m := range reCampo.FindAllStringSubmatchIndex(texto, -1) {
			nome := strings.TrimSpace(texto[m[2]:m[3]])
			if nome == "" {
				continue
			}
			seguro := !p.inseguro && !p.cruzaSeparador(m[0], m[1])
			cs = append(cs, campoMala{nome: nome, chave: chaveColuna(nome), p: p, ini: m[0], fim: m[1], seguro: seguro})
		}
	}
	return cs
}

// camposFaltando são os campos (um por nome, na ordem) que não são coluna da planilha.
func camposFaltando(cs []campoMala, colunas []string) []string {
	tem := make(map[string]bool, len(colunas))
	for _, c := range colunas {
		tem[chaveColuna(c)] = true
	}
	vistos := map[string]bool{}
	var fora []string
	for _, c := range cs {
		if !tem[c.chave] && !vistos[c.chave] {
			vistos[c.chave] = true
			fora = append(fora, c.nome)
		}
	}
	return fora
}

// linhasMala calcula o estado de cada linha da planilha: a primeira falha (campo partido ou coluna vazia) vira o motivo.
func linhasMala(cs []campoMala, pl planilhaLida) []LinhaLote {
	indice := make(map[string]int, len(pl.Colunas))
	for i, c := range pl.Colunas {
		indice[chaveColuna(c)] = i
	}
	out := make([]LinhaLote, len(pl.Linhas))
	for n, l := range pl.Linhas {
		valores := make(map[string]string, len(pl.Colunas))
		for i, c := range pl.Colunas {
			valores[c] = l[i]
		}
		out[n] = LinhaLote{Numero: n + 1, Estado: EstadoPronta, Valores: valores}
		if motivo := motivoLinha(cs, pl.Colunas, indice, l); motivo != "" {
			out[n].Estado, out[n].Motivo = linhaErro, motivo
		}
	}
	return out
}

func motivoLinha(cs []campoMala, colunas []string, indice map[string]int, l []string) string {
	for _, c := range cs {
		if !c.seguro {
			return fmt.Sprintf("o campo {{%s}} está partido de um jeito que não dá para trocar", c.nome)
		}
		if i := indice[c.chave]; strings.TrimSpace(l[i]) == "" {
			return fmt.Sprintf("a coluna %s está vazia", colunas[i])
		}
	}
	return ""
}

// docxDaLinha troca os campos do document.xml pelos valores da linha; o resto do arquivo sai byte a byte igual.
func docxDaLinha(doc []byte, trocar func(doc []byte) ([]byte, error), valores map[string]string) ([]byte, error) {
	ps, err := lerParagrafosMolde(doc)
	if err != nil {
		return nil, err
	}
	porChave := make(map[string]string, len(valores))
	for k, v := range valores {
		porChave[chaveColuna(k)] = v
	}
	eds := map[*paragrafoMolde][]edicao{}
	for _, c := range camposDoModelo(ps) {
		v, ok := porChave[c.chave]
		if !c.seguro || !ok {
			return nil, errLinhaComErro
		}
		eds[c.p] = append(eds[c.p], edicao{ini: c.ini, fim: c.fim, novo: v})
	}
	for p, e := range eds {
		p.aplicar(e)
	}
	return trocar(escreverMolde(doc, ps))
}
