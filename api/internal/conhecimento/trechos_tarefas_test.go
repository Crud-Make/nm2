package conhecimento

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const espacoClickUp = `# Espaço 12 · Previdenciário
Lista exportada do ClickUp em 01/12/2026.

### Aposentadoria da Maria
- **ID:** 86adx58y4
- Status: em andamento
Pedir CNIS atualizado.

#### Comentários
- Ana (02/03/2026): CNIS pedido. Veja também https://app.clickup.com/t/86akgu78y
- Bruno (05/03/2026): chegou o CNIS.

### Revisão do benefício do João (17tkhj545cb)
Calcular a RMI.

#### Comentários
- Ana (10/04/2026): cálculo feito.
`

func TestFragmentar_DuasTarefasComComentarios(t *testing.T) {
	got := fragmentar(espacoClickUp)
	if len(got) != 3 {
		t.Fatalf("trechos = %q", got)
	}
	if tarefaDoTrecho(got[0]) != "" || !strings.Contains(got[0], "Espaço 12") {
		t.Errorf("cabeçalho do espaço: %q", got[0])
	}
	if !strings.HasPrefix(got[1], "[Tarefa 86adx58y4] Aposentadoria da Maria\n") ||
		!strings.Contains(got[1], "chegou o CNIS") || strings.Contains(got[1], "RMI") {
		t.Errorf("tarefa 1: %q", got[1])
	}
	if !strings.HasPrefix(got[2], "[Tarefa 17tkhj545cb] Revisão do benefício do João (17tkhj545cb)\n") ||
		!strings.Contains(got[2], "cálculo feito") || strings.Contains(got[2], "CNIS") {
		t.Errorf("tarefa 2: %q", got[2])
	}
	ids := []string{tarefaDoTrecho(got[0]), tarefaDoTrecho(got[1]), tarefaDoTrecho(got[2])}
	if !slices.Equal(ids, []string{"", "86adx58y4", "17tkhj545cb"}) {
		t.Errorf("tarefa_ids = %q", ids)
	}
}

func TestFragmentar_TarefaLongaRepeteCabecalho(t *testing.T) {
	var b strings.Builder
	b.WriteString("## Tarefa longa\nID: 9a8b7c6d5\n\n")
	for range 40 {
		b.WriteString("- Comentário: o cliente ligou de novo pedindo atualização do andamento do processo na vara.\n\n")
	}
	b.WriteString("## Outra\n[x1y2z3w4]\nfim")
	got := fragmentar(b.String())
	if len(got) < 3 {
		t.Fatalf("esperava a tarefa longa em vários trechos, veio %d", len(got))
	}
	for i, tr := range got[:len(got)-1] {
		if !strings.HasPrefix(tr, "[Tarefa 9a8b7c6d5] Tarefa longa\n") {
			t.Errorf("trecho %d sem o cabeçalho: %q", i, tr[:40])
		}
		if n := utf8.RuneCountInString(tr); n > trechoMaximo {
			t.Errorf("trecho %d com %d caracteres", i, n)
		}
	}
	if last := got[len(got)-1]; tarefaDoTrecho(last) != "x1y2z3w4" || strings.Contains(last, "Comentário") {
		t.Errorf("última tarefa: %q", last)
	}
}

func TestFragmentar_SemTarefaIgualAntes(t *testing.T) {
	texto := "# Manual\n\nO escritório atende de segunda a sexta.\n\n## Horário\nDas 9h às 18h (pedido12 sem letra? não)."
	if got, quero := fragmentar(texto), dividirDocumento(texto, trechoMaximo); !slices.Equal(got, quero) {
		t.Fatalf("fragmentar = %q, quero %q", got, quero)
	}
}

func TestFragmentar_TituloMaisAltoSemIDFechaATarefa(t *testing.T) {
	texto := "### Tarefa A\nID: abc1234de\ncorpo A\n## Lista Seguinte\ndescrição da lista\n### Tarefa B (fgh5678ij)\ncorpo B"
	got := fragmentar(texto)
	ids := make([]string, len(got))
	for i, tr := range got {
		ids[i] = tarefaDoTrecho(tr)
	}
	if !slices.Equal(ids, []string{"abc1234de", "", "fgh5678ij"}) || !strings.Contains(got[1], "Lista Seguinte") {
		t.Fatalf("trechos = %q", got)
	}
}

func TestIDDaLinha_Formas(t *testing.T) {
	casos := map[string]string{
		"https://app.clickup.com/t/86adx58y4":      "86adx58y4",
		"https://app.clickup.com/t/9011/86akgu78y": "86akgu78y",
		"ID: 17tkhj545cb":                          "17tkhj545cb",
		"**ID:** 86adx58y4":                        "86adx58y4",
		"- id: `86adx58y4`":                        "86adx58y4",
		"Tarefa (86adx58y4)":                       "86adx58y4",
		"Tarefa [86adx58y4]":                       "86adx58y4",
		"Pedido (abcdefgh)":                        "", // sem dígito
		"Processo (12345678)":                      "", // sem letra
		"ID: ABC1234DE":                            "", // ID do ClickUp é minúsculo
		"Prazo (86adx58y4abcd)":                    "", // passa de 12
	}
	for linha, quero := range casos {
		if got := idDaLinha(linha); got != quero {
			t.Errorf("idDaLinha(%q) = %q, quero %q", linha, got, quero)
		}
	}
}

func TestMascararCredenciais(t *testing.T) {
	texto := "### Acesso ao PJe (86adx58y4)\nLogin: 123.456.789-00\nSenha: Segredo@123\ntoken=abcDEF987\nSenha incorreta não é valor."
	got := mascararCredenciais(texto)
	for _, segredo := range []string{"Segredo@123", "abcDEF987"} {
		if strings.Contains(got, segredo) {
			t.Errorf("valor %q ficou no texto: %q", segredo, got)
		}
	}
	if !strings.Contains(got, CredencialRemovida) || !strings.Contains(got, "Senha incorreta não é valor.") {
		t.Errorf("máscara: %q", got)
	}
	if mascararCredenciais(got) != got || TemCredencial(got) {
		t.Errorf("máscara não é idempotente: %q", got)
	}
	if tr := fragmentar(got); tarefaDoTrecho(tr[0]) != "86adx58y4" {
		t.Errorf("a máscara estragou o cabeçalho: %q", tr)
	}
}

func idsDosTrechos(trechos []string) []string {
	ids := make([]string, len(trechos))
	for i, tr := range trechos {
		ids[i] = tarefaDoTrecho(tr)
	}
	return ids
}

func TestFragmentar_SubtarefaComIDRotuladoAbaixoDoTitulo(t *testing.T) {
	texto := "## A\n**ID:** a1b2c3d4e\ncorpo A\n\n### B\nID: b2c3d4e5f\ncorpo B"
	got := fragmentar(texto)
	if !slices.Equal(idsDosTrechos(got), []string{"a1b2c3d4e", "b2c3d4e5f"}) {
		t.Fatalf("trechos = %q", got)
	}
	if strings.Contains(got[0], "b2c3d4e5f") || !strings.Contains(got[1], "corpo B") {
		t.Errorf("a tarefa A levou a subtarefa B: %q", got)
	}
}

func TestFragmentar_ComentariosComLinkDeOutraTarefaFicamNaTarefa(t *testing.T) {
	texto := "## A\nID: a1b2c3d4e\ncorpo A\n\n#### Comentários\n- Ana: ver https://app.clickup.com/t/z9y8x7w6v\n- Bruno: ok"
	got := fragmentar(texto)
	if !slices.Equal(idsDosTrechos(got), []string{"a1b2c3d4e"}) || !strings.Contains(got[0], "Bruno: ok") {
		t.Fatalf("trechos = %q", got)
	}
}

func TestFragmentar_IDRotuladoSemTituloViraBlocoProprio(t *testing.T) {
	texto := "## A\nID: a1b2c3d4e\ncorpo A\n\nSubtarefa sem título\nID: c3d4e5f6g\ncorpo C"
	got := fragmentar(texto)
	if !slices.Equal(idsDosTrechos(got), []string{"a1b2c3d4e", "c3d4e5f6g"}) {
		t.Fatalf("trechos = %q", got)
	}
	if !strings.HasPrefix(got[1], "[Tarefa c3d4e5f6g] Subtarefa sem título\n") || strings.Contains(got[0], "c3d4e5f6g") {
		t.Errorf("trechos = %q", got)
	}
}

// Propriedade: num documento com tarefas e subtarefas em formatos variados, cada fragmento traz só o ID rotulado da
// própria tarefa.
func TestFragmentar_CadaTrechoSoComOIDRotuladoDaPropriaTarefa(t *testing.T) {
	rotulos := []string{"ID: %s", "- **ID:** %s", "- id: `%s`"}
	var b strings.Builder
	b.WriteString("# Espaço 12\nexportado do ClickUp\n\n")
	var ids []string
	for n := range 60 {
		id := fmt.Sprintf("t%07dx", n)
		ids = append(ids, id)
		nivel := 2 + n%3
		fmt.Fprintf(&b, "%s Tarefa %d\n", strings.Repeat("#", nivel), n)
		fmt.Fprintf(&b, rotulos[n%len(rotulos)]+"\n- Status: aberta\n", id)
		b.WriteString(strings.Repeat("Descrição longa da tarefa com andamento do processo. ", n%7*8) + "\n\n")
		if n > 0 {
			fmt.Fprintf(&b, "#### Comentários\n- Ana: ver https://app.clickup.com/t/%s\n\n", ids[n-1])
		}
	}
	got := fragmentar(b.String())
	vistos := map[string]bool{}
	for _, tr := range got {
		dono := tarefaDoTrecho(tr)
		vistos[dono] = true
		for _, m := range idRotulado.FindAllStringSubmatch(tr, -1) {
			if m[1] != dono {
				t.Errorf("trecho da tarefa %q traz o ID rotulado %q: %q", dono, m[1], tr)
			}
		}
	}
	for _, id := range ids {
		if !vistos[id] {
			t.Errorf("tarefa %s sem trecho", id)
		}
	}
}
