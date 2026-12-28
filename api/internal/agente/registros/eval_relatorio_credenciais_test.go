package registros

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Relatório sem credencial (exigência do Thiago, 20/12/2026): o que tem cara de chave sai mascarado na escrita.
var reCredencial = regexp.MustCompile(`(?i)(sk-(?:ant|proj|svcacct)-[a-z0-9_\-]+|x-api-key\s*[:=]?\s*\S*|bearer\s+\S+)`)

const mascara = "[credencial mascarada]"

// mascararCredenciais troca o que tem cara de chave (sk-proj-..., sk-ant-..., Bearer ..., x-api-key ...) e o valor de
// OPENAI_API_KEY e da chave do eval, se houver no ambiente.
func mascararCredenciais(s string) string {
	for _, env := range []string{"OPENAI_API_KEY", envChaveEvalCaco} {
		if v := strings.TrimSpace(os.Getenv(env)); len(v) >= 8 {
			s = strings.ReplaceAll(s, v, mascara)
		}
	}
	return reCredencial.ReplaceAllString(s, mascara)
}

// temCredencial diz se o texto ainda tem algo com cara de chave.
func temCredencial(s string) bool {
	if reCredencial.MatchString(s) {
		return true
	}
	v := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	return len(v) >= 8 && strings.Contains(s, v)
}

func TestEvalCaco_RelatorioMascaraCredencial(t *testing.T) {
	// Fictícias e legíveis como tal: só letras de "FICTICIA" e "TESTE", sem a entropia de uma chave de verdade.
	falsa := "sk-ant-api03-FICTICIA_DE_TESTE_NAO_E_CHAVE"
	t.Setenv("OPENAI_API_KEY", "CHAVE_FICTICIA_DE_TESTE")
	for _, s := range []string{
		"resposta com " + falsa + " no meio",
		"cabeçalho x-api-key: abcdef123",
		"X-API-KEY=zzz",
		"Authorization: Bearer FICTICIA",
		"chave sk-" + "proj-FICTICIA_DE_TESTE no texto",
		"veio CHAVE_FICTICIA_DE_TESTE no texto",
	} {
		got := mascararCredenciais(s)
		if temCredencial(got) || !strings.Contains(got, mascara) {
			t.Errorf("%q -> %q", s, got)
		}
	}
	if got := mascararCredenciais("Total: 12 tarefas, assinatura 2863f8dd60e1"); got != "Total: 12 tarefas, assinatura 2863f8dd60e1" {
		t.Errorf("mascarou o que não é chave: %q", got)
	}
}

// O relatório gravado (arquivo ou log) passa pela máscara: uma resposta com cara de chave não chega ao arquivo.
func TestEvalCaco_RelatorioGravadoSemCredencial(t *testing.T) {
	r := resultadoEval{p: perguntasEval[0], numero: 1, bloco: "45", obtida: "x-api-key: sk-ant-api03-inventada", original: "sk-ant-zz"}
	rel := relatorio([]resultadoEval{r})
	caminho := t.TempDir() + "/rel.md"
	gravarRelatorio(t, caminho, rel)
	b, err := os.ReadFile(caminho) //nolint:gosec // G304: caminho em t.TempDir(), montado pelo próprio teste
	if err != nil {
		t.Fatal(err)
	}
	if temCredencial(string(b)) {
		t.Errorf("relatório com credencial: %q", b)
	}
	if s, _ := relatorioRodada2([]resultadoEval{r}); temCredencial(s) {
		t.Errorf("relatório do replay com credencial: %q", s)
	}
}
