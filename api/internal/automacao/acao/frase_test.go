package acao

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// Item 16: todo motivo declarado no pacote tem frase em pt-BR (nm-connect motivo-de-parada-tem-frase.test.ts).
func TestTodoMotivoTemFrase(t *testing.T) {
	arquivos, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	achados := 0
	for _, nome := range arquivos {
		f, err := parser.ParseFile(token.NewFileSet(), nome, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		achados += conferirMotivos(t, f)
	}
	if achados == 0 {
		t.Fatal("nenhum motivo encontrado")
	}
}

// conferirMotivos olha cada constante Motivo* do arquivo e devolve quantas achou.
func conferirMotivos(t *testing.T, f *ast.File) int {
	t.Helper()
	achados := 0
	ast.Inspect(f, func(n ast.Node) bool {
		v, ok := n.(*ast.ValueSpec)
		if !ok || len(v.Values) == 0 {
			return true
		}
		for i, nome := range v.Names {
			lit, ok := v.Values[i].(*ast.BasicLit)
			if !strings.HasPrefix(nome.Name, "Motivo") || !ok {
				continue
			}
			achados++
			if motivo := strings.Trim(lit.Value, `"`); Frase(motivo) == motivo {
				t.Errorf("motivo %s sem frase", motivo)
			}
		}
		return true
	})
	return achados
}
