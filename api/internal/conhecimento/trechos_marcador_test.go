package conhecimento

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// exportClickUp é o exemplo de controladoria/clickup_ler_test.go:5 (formato do export, spec 077) com IDs reais.
const exportClickUp = "# Lista: Cliente Exemplo\n\n<!-- registro-clickup:86adx58y4 -->\n\n#### Pedir documentos\n\n" +
	"**Status:** complete\n\n**Prioridade:** urgent\n\n**Prazo:** 2026-01-10\n\n**Descrição original**\n\n" +
	"```text\nVer processo 0000001-23.2025.8.26.0100\n```\n\nComentário · data · autor\n\n```text\nCerto\n```\n\n" +
	"<!-- registro-clickup:86akgu78y -->\n\n#### Segunda\n\n**Status:** open\n\n**Descrição original**\n\n```text\n<p><br/></p>\n```\n"

// O defeito relatado: o corte 3 juntava as duas tarefas num trecho sem tarefa_id, com o marcador da segunda no meio.
func TestFragmentar_PeloMarcadorDoExport(t *testing.T) {
	got := fragmentar(mascararCredenciais(exportClickUp))
	quero := []string{
		"# Lista: Cliente Exemplo",
		"[Tarefa 86adx58y4] Pedir documentos\nLista: Cliente Exemplo\n#### Pedir documentos\n**Status:** complete\n" +
			"**Prioridade:** urgent\n**Prazo:** 2026-01-10\n**Descrição original**\n```text\n" +
			"Ver processo 0000001-23.2025.8.26.0100\n```\nComentário · data · autor\n```text\nCerto\n```",
		"[Tarefa 86akgu78y] Segunda\nLista: Cliente Exemplo\n#### Segunda\n**Status:** open\n**Descrição original**\n" +
			"```text\n<p><br/></p>\n```",
	}
	if !slices.Equal(got, quero) {
		t.Fatalf("trechos =\n%q\nquero\n%q", got, quero)
	}
	if ids := idsDosTrechos(got); !slices.Equal(ids, []string{"", "86adx58y4", "86akgu78y"}) {
		t.Errorf("tarefa_ids = %q", ids)
	}
}

func TestFragmentar_MarcadorSemTituloIDCustomizadoEBlocoVazio(t *testing.T) {
	md := "<!-- registro-clickup:PREV-12 -->\n**Descrição original**\n```text\n# não é título\n```\n" +
		"<!--registro-clickup:Ab_9-z-->\n<!-- registro-clickup:86adx58y4 -->\n#### Última"
	got := fragmentar(md)
	quero := []string{
		"[Tarefa PREV-12] Tarefa do ClickUp PREV-12\n**Descrição original**\n```text\n# não é título\n```",
		"[Tarefa Ab_9-z] Tarefa do ClickUp Ab_9-z",
		"[Tarefa 86adx58y4] Última\n#### Última",
	}
	if !slices.Equal(got, quero) {
		t.Fatalf("trechos =\n%q\nquero\n%q", got, quero)
	}
	if ids := idsDosTrechos(got); !slices.Equal(ids, []string{"PREV-12", "Ab_9-z", "86adx58y4"}) {
		t.Errorf("tarefa_ids = %q", ids)
	}
}

func TestFragmentar_MarcadorTarefaLongaNaoCruzaATarefa(t *testing.T) {
	var b strings.Builder
	b.WriteString("# Lista: Previdenciário\n<!-- registro-clickup:86adx58y4 -->\n#### Longa\n")
	for range 40 {
		b.WriteString("Comentário · 2026-03-02 · Ana\n```text\nO cliente ligou de novo pedindo o andamento do processo na vara.\n```\n\n")
	}
	b.WriteString("<!-- registro-clickup:86akgu78y -->\n#### Curta\nsó isto")
	got := fragmentar(b.String())
	if got[0] != "# Lista: Previdenciário" || got[len(got)-1] != "[Tarefa 86akgu78y] Curta\nLista: Previdenciário\n#### Curta\nsó isto" {
		t.Fatalf("preâmbulo ou tarefa curta com texto de outra: %q", got)
	}
	longa := got[1 : len(got)-1]
	if len(longa) < 3 {
		t.Fatalf("esperava a tarefa longa em vários trechos, veio %d", len(longa))
	}
	for i, tr := range longa {
		if !strings.HasPrefix(tr, "[Tarefa 86adx58y4] Longa\nLista: Previdenciário\n") || utf8.RuneCountInString(tr) > trechoMaximo {
			t.Errorf("parte %d sem o cabeçalho ou acima do máximo: %q", i, tr)
		}
	}
}

// O ID do marcador não tem tamanho máximo: o cabeçalho enorme não pode travar nem derrubar o corte.
func TestFragmentar_MarcadorComIDEnormeNaoTrava(t *testing.T) {
	id := strings.Repeat("a1", 1500)
	feito := make(chan []string, 1)
	go func() {
		feito <- fragmentar("<!-- registro-clickup:" + id + " -->\n#### T\n" + strings.Repeat("Texto do andamento. ", 200))
	}()
	select {
	case got := <-feito:
		for _, tr := range got {
			if tarefaDoTrecho(tr) != id {
				t.Fatalf("trecho sem o ID: %.80q", tr)
			}
		}
	case <-time.After(10 * time.Second):
		t.Fatal("o corte travou com o ID enorme")
	}
}

func TestMascararCredenciais_PreservaOMarcador(t *testing.T) {
	ids := []string{"86adx58y4", "pinx8k2a", "pass12345", "token9x", "PIN-123", "chave_1"}
	var b strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&b, "<!-- registro-clickup:%s -->\n#### Acesso\nsenha: Segredo@1\ntoken=abc987\n", id)
	}
	got := mascararCredenciais(b.String())
	var achados []string
	for _, m := range registroClickUp.FindAllStringSubmatch(got, -1) {
		achados = append(achados, m[1])
	}
	if !slices.Equal(achados, ids) || strings.Contains(got, "Segredo@1") || strings.Contains(got, "abc987") {
		t.Fatalf("máscara: %q", got)
	}
	if mascararCredenciais(got) != got || TemCredencial(got) {
		t.Errorf("máscara não é idempotente: %q", got)
	}
}

// Propriedade: com 1 a 30 marcadores, tarefas curtas, longas e vazias, IDs de vários formatos e comentários que citam
// o ID da tarefa vizinha (link, "(id)" e "ID: id"), cada trecho é de uma tarefa só, o texto de cada tarefa só aparece
// nos trechos dela, nenhum trecho tem marcador ou credencial e há uma tarefa distinta por marcador.
func TestFragmentar_PeloMarcadorPropriedade(t *testing.T) {
	for n := 1; n <= 30; n++ {
		md, ids := exportGerado(n)
		conferirCorte(t, n, fragmentar(mascararCredenciais(md)), ids)
	}
}

// exportGerado monta um export com n marcadores; o texto da tarefa i leva a marca §Ti§, que só ela tem.
func exportGerado(n int) (string, []string) {
	formatos := []string{"86a%06dx", "PREV-%d", "pin%05dq", "Ab_%d-z", "token%dk", "chave_%d"}
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf(formatos[i%len(formatos)], 100+i)
	}
	var b strings.Builder
	b.WriteString("# Lista: Cliente Gerado\n\nExportado do ClickUp.\n\n")
	for i, id := range ids {
		fmt.Fprintf(&b, "<!-- registro-clickup:%s -->\n\n", id)
		if i%7 == 6 {
			continue // tarefa vazia
		}
		vizinha := ids[(i+1)%n]
		fmt.Fprintf(&b, "#### Tarefa §T%d§\n\n**Status:** open\n\n**Descrição original**\n\n```text\n%s\n```\n\n", i,
			strings.Repeat(fmt.Sprintf("Andamento §T%d§ do processo na vara. ", i), i%4*30))
		fmt.Fprintf(&b, "Comentário · 2026-03-02 · Ana\n\n```text\n§T%d§ ver https://app.clickup.com/t/%s e (%s)\nID: %s\n"+
			"senha: segredo%d\n```\n\n", i, vizinha, vizinha, vizinha, i)
	}
	return b.String(), ids
}

var marcaDaTarefa = regexp.MustCompile(`§T(\d+)§`)

// conferirCorte confere a propriedade nos trechos de um export gerado com os IDs ids.
func conferirCorte(t *testing.T, n int, trechos, ids []string) {
	t.Helper()
	porTarefa := map[int]string{}
	ultima := -1
	for _, tr := range trechos {
		if strings.Contains(tr, "registro-clickup") || strings.Contains(tr, "segredo") || strings.Count("\n"+tr, "\n[Tarefa ") > 1 {
			t.Errorf("n=%d: trecho com marcador, credencial ou dois cabeçalhos: %q", n, tr)
		}
		i := slices.Index(ids, tarefaDoTrecho(tr))
		if i < 0 {
			if tarefaDoTrecho(tr) != "" || marcaDaTarefa.MatchString(tr) {
				t.Errorf("n=%d: trecho sem tarefa conhecida ou preâmbulo com texto de tarefa: %q", n, tr)
			}
			continue
		}
		if i < ultima || utf8.RuneCountInString(tr) > trechoMaximo {
			t.Errorf("n=%d: tarefa %d fora de ordem ou trecho acima do máximo", n, i)
		}
		ultima = i
		for _, m := range marcaDaTarefa.FindAllStringSubmatch(tr, -1) {
			if m[1] != strconv.Itoa(i) {
				t.Errorf("n=%d: trecho da tarefa %d com texto da tarefa %s: %q", n, i, m[1], tr)
			}
		}
		porTarefa[i] += tr + "\n"
	}
	if len(porTarefa) != n {
		t.Fatalf("n=%d: %d tarefas distintas nos trechos", n, len(porTarefa))
	}
	for i, texto := range porTarefa {
		conferirTarefa(t, n, i, ids, texto)
	}
}

// conferirTarefa confere cabeçalho e texto completo da tarefa i (o texto pode repetir pela sobreposição).
func conferirTarefa(t *testing.T, n, i int, ids []string, texto string) {
	t.Helper()
	if i%7 == 6 {
		if quero := "[Tarefa " + ids[i] + "] Tarefa do ClickUp " + ids[i] + "\nLista: Cliente Gerado\n"; texto != quero {
			t.Errorf("n=%d: tarefa vazia %d = %q", n, i, texto)
		}
		return
	}
	cab := fmt.Sprintf("[Tarefa %s] Tarefa §T%d§\nLista: Cliente Gerado\n", ids[i], i)
	vizinha := ids[(i+1)%n]
	comentario := fmt.Sprintf("§T%d§ ver https://app.clickup.com/t/%s e (%s)\nID: %s", i, vizinha, vizinha, vizinha)
	andamento := strings.Count(texto, fmt.Sprintf("Andamento §T%d§ ", i))
	if !strings.HasPrefix(texto, cab) || strings.Count(texto, "\n[Tarefa ")+1 != strings.Count(texto, cab) ||
		!strings.Contains(texto, comentario) || andamento < i%4*30 {
		t.Errorf("n=%d: tarefa %d incompleta (andamento %d de %d): %q", n, i, andamento, i%4*30, texto)
	}
}
