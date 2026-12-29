// Mede a arquitetura do api/ (skill arquitetura). Só lê os arquivos: não compila, não roda teste, não trava nada.
//
//	go run scripts/arquitetura.go                    o que passou do limite e piorou desde a origin/main (sai com 1)
//	go run scripts/arquitetura.go orquestrador       os maiores números de um pacote
//	go run scripts/arquitetura.go -base feat/x       compara com outro branch
package main

import (
	"archive/tar"
	"bytes"
	"cmp"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const modulo = "github.com/Crud-Make/nm2/api/internal/"

// Os dois primeiros são os do api/.golangci.yml; o do arquivo é o do rules/go.md; os três últimos nasceram na skill.
var limites = []struct {
	nome   string
	limite int
}{
	{"linhas da função", 40},
	{"complexidade", 15},
	{"linhas do arquivo", 250},
	{"arquivos no pacote", 40},
	{"métodos no tipo", 30},
	{"módulos que importa", 8},
}

// medidas guarda, por métrica, o número de cada função, arquivo, pacote ou tipo.
type medidas map[string]map[string]int

func (m medidas) soma(metrica, nome string, n int) {
	if m[metrica] == nil {
		m[metrica] = map[string]int{}
	}
	m[metrica][nome] += n
}

func main() {
	log.SetFlags(0)
	base := flag.String("base", "origin/main", "branch de comparação")
	flag.Parse()
	raiz, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		log.Fatal("rode dentro do repositório: ", err)
	}
	agora, err := medirPasta(strings.TrimSpace(string(raiz)))
	if err != nil {
		log.Fatal(err)
	}
	if flag.NArg() > 0 {
		mostrarPacote(agora, "internal/"+strings.TrimPrefix(flag.Arg(0), "internal/"))
		return
	}
	antes, err := medirCommit(strings.TrimSpace(string(raiz)), *base)
	if err != nil {
		log.Fatal(err)
	}
	if p := pioras(antes, agora); len(p) > 0 {
		fmt.Println(strings.Join(p, "\n"))
		os.Exit(1)
	}
	fmt.Println("ok: nada passou do limite nem piorou")
}

// pioras lista o que está acima do limite e maior que antes; o que já era grande e não cresceu não entra.
func pioras(antes, agora medidas) []string {
	var out []string
	for _, l := range limites {
		for _, nome := range ordenados(agora[l.nome]) {
			n, era := agora[l.nome][nome], valorAntes(antes[l.nome], agora[l.nome], nome)
			if n > l.limite && n > era {
				out = append(out, fmt.Sprintf("PIOROU %s: %s tinha %d, tem %d (limite %d)", l.nome, nome, era, n, l.limite))
			}
		}
	}
	return out
}

// valorAntes acha o número anterior também de quem só mudou de pacote: mesmo nome curto, sumido de onde estava.
func valorAntes(antes, agora map[string]int, nome string) int {
	if n, ok := antes[nome]; ok {
		return n
	}
	maior := 0
	for outro, n := range antes {
		if _, ficou := agora[outro]; !ficou && curto(outro) == curto(nome) {
			maior = max(maior, n)
		}
	}
	return maior
}

func curto(nome string) string {
	nome = strings.TrimSuffix(nome, ".go") // senão todo arquivo viraria "go" e um substituiria o outro
	return nome[strings.LastIndexAny(nome, "./ ")+1:]
}

func ordenados(m map[string]int) []string {
	nomes := make([]string, 0, len(m))
	for n := range m {
		nomes = append(nomes, n)
	}
	slices.SortFunc(nomes, func(a, b string) int { return cmp.Or(m[b]-m[a], strings.Compare(a, b)) })
	return nomes
}

func mostrarPacote(m medidas, pacote string) {
	if m["arquivos no pacote"][pacote] == 0 {
		log.Fatalf("não achei Go escrito à mão em api/%s", pacote)
	}
	for _, l := range limites {
		fmt.Printf("%s (limite %d)\n", l.nome, l.limite)
		vistos := 0
		for _, nome := range ordenados(m[l.nome]) {
			if vistos == 5 {
				break
			}
			if nome == pacote || strings.HasPrefix(nome, pacote+".") || path.Dir(nome) == pacote && strings.HasSuffix(nome, ".go") {
				fmt.Printf("  %4d  %s\n", m[l.nome][nome], nome)
				vistos++
			}
		}
	}
}

func medirPasta(raiz string) (medidas, error) {
	m, api := medidas{}, filepath.Join(raiz, "api")
	err := filepath.WalkDir(api, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return m.arquivo(strings.TrimPrefix(filepath.ToSlash(p), filepath.ToSlash(api)+"/"), func() ([]byte, error) { return os.ReadFile(p) })
	})
	return m, err
}

// medirCommit mede o ponto em que o branch saiu da base, sem trocar os arquivos do worktree.
func medirCommit(raiz, base string) (medidas, error) {
	ponto, err := exec.Command("git", "-C", raiz, "merge-base", "HEAD", base).Output()
	if err != nil {
		return nil, fmt.Errorf("achar onde o branch saiu de %s: %w", base, err)
	}
	pacote, err := exec.Command("git", "-C", raiz, "archive", "--format=tar", strings.TrimSpace(string(ponto)), "api").Output()
	if err != nil {
		return nil, fmt.Errorf("ler %s: %w", base, err)
	}
	m, t := medidas{}, tar.NewReader(bytes.NewReader(pacote))
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return m, nil
		}
		if err != nil {
			return nil, fmt.Errorf("ler %s: %w", base, err)
		}
		if err := m.arquivo(strings.TrimPrefix(h.Name, "api/"), func() ([]byte, error) { return io.ReadAll(t) }); err != nil {
			return nil, err
		}
	}
}

// arquivo soma as medidas de um .go escrito à mão; teste e código gerado ficam fora.
func (m medidas) arquivo(nome string, ler func() ([]byte, error)) error {
	if !strings.HasSuffix(nome, ".go") || strings.HasSuffix(nome, "_test.go") {
		return nil
	}
	b, err := ler()
	if err != nil {
		return fmt.Errorf("ler %s: %w", nome, err)
	}
	conjunto := token.NewFileSet()
	a, err := parser.ParseFile(conjunto, nome, b, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("entender %s: %w", nome, err)
	}
	if ast.IsGenerated(a) {
		return nil
	}
	pacote, linhas := path.Dir(nome), strings.Split(string(b), "\n")
	if pacote != "cmd/nm" { // a decisão 020 manda criar um rotas_<modulo>.go por módulo lá
		m.soma("arquivos no pacote", pacote, 1)
	}
	m.soma("linhas do arquivo", nome, contar(linhas, false))
	m.importados(pacote, a)
	for _, d := range a.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Body == nil {
			continue
		}
		dono := pacote
		if f.Name.Name == "init" { // um pacote pode ter vários
			dono = nome
		}
		if f.Recv != nil {
			dono += "." + tipoDe(f.Recv.List[0].Type)
			m.soma("métodos no tipo", dono, 1)
		}
		inicio, fim := conjunto.Position(f.Body.Lbrace).Line, conjunto.Position(f.Body.Rbrace).Line
		m.soma("linhas da função", dono+"."+f.Name.Name, contar(linhas[inicio:max(inicio, fim-1)], true))
		m.soma("complexidade", dono+"."+f.Name.Name, complexidade(f.Body))
	}
	return nil
}

// importados conta os módulos de domínio que o pacote usa; o próprio módulo, a plataforma e o cmd (que monta tudo) não contam.
func (m medidas) importados(pacote string, a *ast.File) {
	if !strings.HasPrefix(pacote, "internal/") {
		return
	}
	proprio := strings.Split(pacote, "/")[1]
	for _, i := range a.Imports {
		resto, ok := strings.CutPrefix(strings.Trim(i.Path.Value, `"`), modulo)
		outro, _, _ := strings.Cut(resto, "/")
		if !ok || outro == proprio || outro == "plataforma" {
			continue
		}
		if m.soma("par", pacote+" "+outro, 1); m["par"][pacote+" "+outro] == 1 { // cada módulo conta uma vez
			m.soma("módulos que importa", pacote, 1)
		}
	}
}

func contar(linhas []string, semComentario bool) int {
	n := 0
	for _, l := range linhas {
		if l = strings.TrimSpace(l); l != "" && (!semComentario || !strings.HasPrefix(l, "//")) {
			n++
		}
	}
	return n
}

func tipoDe(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return tipoDe(t.X)
	case *ast.IndexExpr:
		return tipoDe(t.X)
	case *ast.IndexListExpr:
		return tipoDe(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

// complexidade conta os caminhos da função: 1, mais cada if, for, case, && e ||.
func complexidade(corpo ast.Node) int {
	n := 1
	ast.Inspect(corpo, func(no ast.Node) bool {
		switch x := no.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			n++
		case *ast.CaseClause:
			if x.List != nil {
				n++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				n++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				n++
			}
		}
		return true
	})
	return n
}
