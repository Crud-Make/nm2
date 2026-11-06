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

// textoW é um w:t do document.xml: onde o conteúdo fica nos bytes ([ini, fim)), se a tag guarda os espaços das pontas
// (preserva) e o texto já decodificado.
type textoW struct {
	ini, fim int
	preserva bool
	texto    string
	mudou    bool
}

// paragrafoMolde é um w:p do corpo, na ordem do documento; travado = de tabela, com campo ou caixa de texto.
type paragrafoMolde struct {
	numero  int
	travado bool
	ts      []*textoW
}

func (p *paragrafoMolde) texto() string {
	var b strings.Builder
	for _, t := range p.ts {
		b.WriteString(t.texto)
	}
	return b.String()
}

// leitorMolde percorre o XML guardando os offsets; tabela e caixa de texto contam em profundidade.
type leitorMolde struct {
	pilha   []*paragrafoMolde
	todos   []*paragrafoMolde
	tabela  int
	caixa   int
	atual   *textoW
	abertos int // o RawToken não confere o fechamento: XML cortado no meio chega ao EOF com elemento aberto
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
			l.abrir(t, int(dec.InputOffset()))
		case xml.EndElement:
			l.abertos--
			l.fechar(t.Name.Local, antes)
		case xml.CharData:
			if l.atual != nil {
				l.atual.texto += string(t)
			}
		}
	}
}

func (l *leitorMolde) abrir(e xml.StartElement, depois int) {
	switch e.Name.Local {
	case "p":
		p := &paragrafoMolde{numero: len(l.todos) + 1, travado: l.tabela > 0 || l.caixa > 0}
		l.pilha = append(l.pilha, p)
		l.todos = append(l.todos, p)
	case "tbl":
		l.tabela++
	case "txbxContent":
		l.caixa++
		l.travarPilha()
	case "fldSimple", "fldChar", "instrText":
		l.travarPilha()
	case "t":
		if len(l.pilha) > 0 {
			l.atual = &textoW{ini: depois, fim: depois, preserva: preservaEspacos(e)}
			topo := l.pilha[len(l.pilha)-1]
			topo.ts = append(topo.ts, l.atual)
		}
	}
}

func (l *leitorMolde) fechar(nome string, antes int) {
	switch nome {
	case "p":
		if len(l.pilha) > 0 {
			l.pilha = l.pilha[:len(l.pilha)-1]
		}
	case "tbl":
		l.tabela--
	case "txbxContent":
		l.caixa--
	case "t":
		if l.atual != nil {
			l.atual.fim = max(antes, l.atual.ini)
			l.atual = nil
		}
	}
}

// travarPilha: campo ou caixa de texto trava o parágrafo onde está e os que o contêm.
func (l *leitorMolde) travarPilha() {
	for _, p := range l.pilha {
		p.travado = true
	}
}

// trocar aplica uma troca no parágrafo: o primeiro w:t do trecho recebe o texto novo, os seguintes perdem só o pedaço
// do trecho. Falso = não dá com segurança (travado, trecho não achado ou só em w:t vazio).
func (p *paragrafoMolde) trocar(trecho, novo string) bool {
	texto := p.texto()
	ini := strings.Index(texto, trecho)
	if p.travado || trecho == "" || ini < 0 {
		return false
	}
	fim, pos := ini+len(trecho), 0
	primeiro := true
	for _, t := range p.ts {
		a, b := max(ini-pos, 0), min(fim-pos, len(t.texto))
		pos += len(t.texto)
		if a >= b {
			continue
		}
		meio := ""
		if primeiro {
			meio, primeiro = novo, false
		}
		t.texto, t.mudou = t.texto[:a]+meio+t.texto[b:], true
	}
	return !primeiro
}

// escreverMolde devolve o document.xml com só o conteúdo dos w:t trocados reescrito; o resto, byte a byte.
func escreverMolde(doc []byte, ps []*paragrafoMolde) []byte {
	var out bytes.Buffer
	pos := 0
	for _, p := range ps {
		for _, t := range p.ts {
			if !t.mudou {
				continue
			}
			if t.preserva || strings.TrimSpace(t.texto) == t.texto {
				out.Write(doc[pos:t.ini])
			} else {
				out.Write(doc[pos : t.ini-1]) // a tag de abertura sem o ">": o Word comeria o espaço da ponta
				out.WriteString(` xml:space="preserve">`)
			}
			_ = xml.EscapeText(&out, []byte(t.texto)) // bytes.Buffer nunca falha ao escrever
			pos = t.fim
		}
	}
	out.Write(doc[pos:])
	return out.Bytes()
}

// preservaEspacos diz se o w:t já tem xml:space="preserve".
func preservaEspacos(e xml.StartElement) bool {
	for _, a := range e.Attr {
		if a.Name.Space == "xml" && a.Name.Local == "space" && a.Value == "preserve" {
			return true
		}
	}
	return false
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
