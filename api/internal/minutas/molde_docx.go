package minutas

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// errDocxNaoAbre é o .docx do modelo com zip ou XML corrompido (spec 056, cenário 34).
var errDocxNaoAbre = errors.New("o modelo .docx não abre")

const parteDocumento = "word/document.xml"

// Prefixos do WordprocessingML e do OMML (equação); a:t e outros t de fora do Word não são texto do parágrafo.
const (
	prefixoW = "w"
	prefixoM = "m"
)

// textoW é um pedaço do parágrafo: um w:t (com a tag em [tag, ini), o conteúdo em [ini, fim) e o texto original) ou
// um separador (w:tab, w:br), que entra no texto mas não se troca.
type textoW struct {
	tag, ini, fim int
	preserva      bool
	sep           bool
	texto         string
	novo          string
	mudou         bool
}

// paragrafoMolde é um w:p, na ordem do documento; travado = de tabela, aninhado, com campo, caixa de texto ou equação;
// inseguro = travado por tudo isso menos a tabela (a mala direta troca campo em tabela).
type paragrafoMolde struct {
	numero   int
	travado  bool
	inseguro bool
	ts       []*textoW
}

// texto é o texto original do parágrafo, separadores incluídos.
func (p *paragrafoMolde) texto() string {
	var b strings.Builder
	for _, t := range p.ts {
		b.WriteString(t.texto)
	}
	return b.String()
}

// leitorMolde percorre o XML guardando os offsets; tabela, caixa de texto e propriedades contam em profundidade.
type leitorMolde struct {
	pilha                      []*paragrafoMolde
	todos                      []*paragrafoMolde
	tabela, caixa, propriedade int
	atual                      *textoW
	abertos                    int // o RawToken não confere o fechamento: XML cortado chega ao EOF com elemento aberto
}

// lerParagrafosMolde lê os parágrafos de word/document.xml sem reserializar nada.
func lerParagrafosMolde(doc []byte) ([]*paragrafoMolde, error) {
	dec := xml.NewDecoder(bytes.NewReader(doc))
	l := &leitorMolde{}
	for {
		antes := int(dec.InputOffset())
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) && l.abertos == 0 {
			return l.todos, nil
		}
		if err != nil {
			return nil, errDocxNaoAbre
		}
		switch t := tok.(type) {
		case xml.StartElement:
			l.abertos++
			l.abrir(t, antes, int(dec.InputOffset()))
		case xml.EndElement:
			l.abertos--
			l.fechar(t.Name, antes)
		case xml.CharData:
			if l.atual != nil {
				l.atual.texto += string(t)
			}
		}
	}
}

func (l *leitorMolde) abrir(e xml.StartElement, antes, depois int) {
	if e.Name.Space == prefixoM && (e.Name.Local == "oMath" || e.Name.Local == "oMathPara") {
		l.travarPilha()
	}
	if e.Name.Space != prefixoW {
		return
	}
	switch e.Name.Local {
	case "p":
		inseguro := l.caixa > 0 || len(l.pilha) > 0
		p := &paragrafoMolde{numero: len(l.todos) + 1, travado: l.tabela > 0 || inseguro, inseguro: inseguro}
		l.travarPilha() // w:p dentro de w:p só existe em caixa de texto ou XML fora do padrão
		l.pilha = append(l.pilha, p)
		l.todos = append(l.todos, p)
	case "tbl":
		l.tabela++
	case "txbxContent":
		l.caixa++
		l.travarPilha()
	case "fldSimple", "fldChar", "instrText":
		l.travarPilha()
	case "pPr":
		l.propriedade++
	case "tab", "br", "cr":
		l.separar(e.Name.Local)
	case "t":
		if len(l.pilha) > 0 {
			l.atual = &textoW{tag: antes, ini: depois, fim: depois, preserva: preservaEspacos(e)}
			l.topo().ts = append(l.topo().ts, l.atual)
		}
	}
}

func (l *leitorMolde) fechar(n xml.Name, antes int) {
	if n.Space != prefixoW {
		return
	}
	switch n.Local {
	case "p":
		if len(l.pilha) > 0 {
			l.pilha = l.pilha[:len(l.pilha)-1]
		}
	case "tbl":
		l.tabela--
	case "txbxContent":
		l.caixa--
	case "pPr":
		l.propriedade--
	case "t":
		if l.atual != nil {
			l.atual.fim = max(antes, l.atual.ini)
			l.atual = nil
		}
	}
}

func (l *leitorMolde) topo() *paragrafoMolde { return l.pilha[len(l.pilha)-1] }

// separar registra w:tab e w:br do texto; o w:tab das paradas de tabulação (dentro de w:pPr) não é texto.
func (l *leitorMolde) separar(nome string) {
	if len(l.pilha) == 0 || l.propriedade > 0 || l.atual != nil {
		return
	}
	s := "\n"
	if nome == "tab" {
		s = "\t"
	}
	l.topo().ts = append(l.topo().ts, &textoW{sep: true, texto: s})
}

// travarPilha: campo, caixa de texto, equação ou parágrafo aninhado trava o parágrafo onde está e os que o contêm.
func (l *leitorMolde) travarPilha() {
	for _, p := range l.pilha {
		p.travado, p.inseguro = true, true
	}
}

// abrirMolde lê o document.xml do .docx; zip ou XML que não abre é errDocxNaoAbre.
func abrirMolde(arquivo []byte) (*zip.Reader, []byte, []*paragrafoMolde, error) {
	z, err := zip.NewReader(bytes.NewReader(arquivo), int64(len(arquivo)))
	if err != nil {
		return nil, nil, nil, errDocxNaoAbre
	}
	f, err := z.Open(parteDocumento)
	if err != nil {
		return nil, nil, nil, errDocxNaoAbre
	}
	defer f.Close() //nolint:errcheck // só leitura
	doc, err := io.ReadAll(io.LimitReader(f, xmlMaximo))
	if err != nil {
		return nil, nil, nil, errDocxNaoAbre
	}
	ps, err := lerParagrafosMolde(doc)
	return z, doc, ps, err
}

// regravarDocx copia cada parte do zip crua (sem recomprimir) e troca só o document.xml.
func regravarDocx(z *zip.Reader, doc []byte) ([]byte, error) {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, f := range z.File {
		if f.Name != parteDocumento {
			if err := w.Copy(f); err != nil {
				return nil, fmt.Errorf("copiar %s: %w", f.Name, err)
			}
			continue
		}
		h := f.FileHeader
		h.Method = zip.Deflate
		parte, err := w.CreateHeader(&h)
		if err != nil {
			return nil, fmt.Errorf("criar document.xml: %w", err)
		}
		if _, err := parte.Write(doc); err != nil {
			return nil, fmt.Errorf("escrever document.xml: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("fechar docx: %w", err)
	}
	return out.Bytes(), nil
}
