package registros

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// f3Bloco é o veredito de um bloco. As contagens têm nomes fixos (vão ao t.Log); falhas e detalhes vão ao
// relatório e nunca trazem texto do arquivo: grupos e combinações só por dimensão e ordinal (fase3_rotulos_test.go),
// erro só pelo tipo; nada de título, link, metadados, ID de registro nem rótulo de espaço, pasta, lista, status ou
// responsável.
type f3Bloco struct {
	n         int
	nome      string
	contagens []string
	falhas    []string
	detalhes  []string
}

func (b *f3Bloco) conta(nome string, v int) {
	b.contagens = append(b.contagens, fmt.Sprintf("%s=%d", nome, v))
}

func (b *f3Bloco) falha(f string, a ...any) { b.falhas = append(b.falhas, fmt.Sprintf(f, a...)) }

func (b *f3Bloco) detalhe(f string, a ...any) { b.detalhes = append(b.detalhes, fmt.Sprintf(f, a...)) }

// igual registra o par conferido e falha se diferir.
func (b *f3Bloco) igual(rotulo string, obtido, esperado int) {
	if obtido != esperado {
		b.falha("%s: obtido %d, esperado %d", rotulo, obtido, esperado)
	}
}

func (b *f3Bloco) aprovado() bool { return len(b.falhas) == 0 }

func (b *f3Bloco) veredito() string {
	if b.aprovado() {
		return "APROVADO"
	}
	return "REPROVADO"
}

// f3Logar põe no t.Log só o veredito e as contagens.
func f3Logar(t *testing.T, b *f3Bloco) {
	t.Helper()
	t.Log(b.linhaDoLog())
}

func (b *f3Bloco) linhaDoLog() string {
	return fmt.Sprintf("bloco %d: %s (%s; falhas=%d)", b.n, b.veredito(), strings.Join(b.contagens, " "), len(b.falhas))
}

// f3Relatorio escreve o Markdown local; sem caminho, não grava.
func f3Relatorio(caminho string, blocos []*f3Bloco) error {
	if caminho == "" {
		return nil
	}
	geral := "APROVADO: os registros conferem"
	for _, b := range blocos {
		if !b.aprovado() {
			geral = "REPROVADO"
		}
	}
	var s strings.Builder
	fmt.Fprintf(&s, "# Validação local da base histórica (spec 094, Fase 3)\n\n")
	fmt.Fprintf(&s, "- Gerado em: %s\n- Resultado geral: **%s**\n", time.Now().In(f3Fuso).Format("02/01/2006 15:04"), geral)
	fmt.Fprintf(&s, "- Sem modelo de IA; ambiente próprio, descartável; o relatório não traz título, link, metadados, ID de registro nem nome de espaço, pasta, lista, status ou responsável (grupos só por número).\n\n")
	fmt.Fprintf(&s, "| Bloco | Veredito | Falhas |\n|---|---|---|\n")
	for _, b := range blocos {
		fmt.Fprintf(&s, "| %d. %s | %s | %d |\n", b.n, b.nome, b.veredito(), len(b.falhas))
	}
	for _, b := range blocos {
		fmt.Fprintf(&s, "\n## %d. %s: %s\n\n", b.n, b.nome, b.veredito())
		fmt.Fprintf(&s, "Contagens: %s\n", strings.Join(b.contagens, ", "))
		if len(b.falhas) > 0 {
			fmt.Fprintf(&s, "\nMotivos:\n")
			for _, f := range b.falhas {
				fmt.Fprintf(&s, "- %s\n", f3Escapar(f))
			}
		}
		if len(b.detalhes) > 0 {
			fmt.Fprintf(&s, "\nConferido:\n")
			for _, d := range b.detalhes {
				fmt.Fprintf(&s, "- %s\n", f3Escapar(d))
			}
		}
	}
	return os.WriteFile(caminho, []byte(s.String()), 0o600) //nolint:gosec // caminho dado por quem roda a validação local (NM_FASE3_RELATORIO)
}

// f3Escapar tira quebra de linha e o que o Markdown leria como marcação.
func f3Escapar(s string) string {
	return strings.NewReplacer("\n", " ", "\r", " ", "|", "\\|", "<", "&lt;", ">", "&gt;", "\x00", "").Replace(s)
}
