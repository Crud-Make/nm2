package registros

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// f3Segredo marca cada rótulo inventado; se algum aparecer no relatório ou no t.Log, o dado vazou.
const f3Segredo = "CLIENTE-SECRETO-XYZ"

func f3Marcado(tipo string, n int) *string {
	s := fmt.Sprintf("%s %s %d (11) 98765-4321 https://app.clickup.com/t/abc", f3Segredo, tipo, n)
	return &s
}

// f3BrutoMarcado monta registros com espaço, pasta, lista, status e responsáveis marcados, um sem responsável e
// um com prazo fora do formato.
func f3BrutoMarcado() f3Bruto {
	br := f3Bruto{ids: map[string]int{}}
	for i := range 12 {
		d := time.Date(2026, time.Month(1+i%3), 1+i, 10, 0, 0, 0, f3Fuso)
		txt := d.Format(f3Layout) + f3SufFuso
		r := f3Linha{id: fmt.Sprintf("id%02d", i), espaco: f3Marcado("espaco", i%2), pasta: f3Marcado("pasta", i%3),
			lista: f3Marcado("lista", i%4), status: f3Marcado("status", i%3), prazoTexto: &txt, prazo: &d,
			responsaveis: []string{*f3Marcado("resp", i%2), "[@" + *f3Marcado("mencao", i%3) + "](#9)"}}
		switch i {
		case 0:
			r.responsaveis = nil
		case 1:
			r.prazo, r.prazoTexto = nil, f3Marcado("prazo", 1)
		}
		br.ids[r.id]++
		br.regs = append(br.regs, r)
	}
	return br
}

// TestFase3RelatorioSemRotulos: com rótulos inventados e diferenças em todos os grupos, nenhum texto de dado vai
// ao relatório nem à linha do t.Log; os rótulos fixos do código e o mês do prazo continuam legíveis.
func TestFase3RelatorioSemRotulos(t *testing.T) {
	br := f3BrutoMarcado()
	b := &f3Bloco{n: 4, nome: "Contagens, filtros e agrupamentos"}
	for _, dim := range f3Dimensoes {
		obtido := map[string]int{"\x00" + *f3Marcado("rotulo-da-ferramenta", 0): 1}
		for k, v := range f3Agrupar(br.regs, dim) {
			obtido[k] = v + 1 // toda chave diverge: as falhas também passam pelo rótulo seguro
		}
		f3ConferirGrupos(b, dim, f3Agrupar(br.regs, dim), obtido)
	}
	combos := f3Combinacoes(br)
	if len(combos) < 8 {
		t.Fatalf("combinações = %d, esperado ao menos 8", len(combos))
	}
	for _, c := range combos {
		f3ConferirCombinacao(b, c.rotulo, c.contar(br.regs)+1, c.contar(br.regs))
	}
	b.falha("a carga falhou: %s", f3Erro(fmt.Errorf("gravar %s: %w", *f3Marcado("erro", 0), os.ErrInvalid)))
	b.conta("diferencas", len(b.falhas))
	caminho := filepath.Join(t.TempDir(), "relatorio.md")
	if err := f3Relatorio(caminho, []*f3Bloco{b}); err != nil {
		t.Fatal(err)
	}
	rel, err := os.ReadFile(caminho) //nolint:gosec // arquivo do próprio teste, em t.TempDir
	if err != nil {
		t.Fatal(err)
	}
	for nome, texto := range map[string]string{"relatório": string(rel), "t.Log": b.linhaDoLog()} {
		for _, proibido := range []string{f3Segredo, "98765", "clickup.com", "[@"} {
			if strings.Contains(texto, proibido) {
				t.Errorf("%s traz %q", nome, proibido)
			}
		}
	}
	for _, esperado := range []string{"lista, grupo 1:", "status, grupo 3:", "responsavel = sem responsável (lista vazia)",
		"mes_prazo = 2026-01", "mes_prazo = prazo sem data válida", "situacao_prazo = valido", "lista nº 1 × status nº 1",
		"responsável nº 1 × status nº 2", "erro do tipo *errors.errorString", "REPROVADO"} {
		if !strings.Contains(string(rel), esperado) {
			t.Errorf("o relatório não traz %q", esperado)
		}
	}
}
