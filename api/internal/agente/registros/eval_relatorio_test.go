package registros

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// maxObtida corta a resposta do Caco numa linha da tabela.
const maxObtida = 300

func falhasDe(rs []resultadoEval) []resultadoEval {
	var out []resultadoEval
	for _, r := range rs {
		if len(r.falhas) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// celula deixa o texto numa linha da tabela markdown, cortado em limite runas (0: sem corte).
func celula(s string, limite int) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	if r := []rune(s); limite > 0 && len(r) > limite {
		s = string(r[:limite]) + "…"
	}
	return s
}

func percentual(certas, total int) string {
	if total == 0 {
		return "0 de 0"
	}
	p := strings.Replace(fmt.Sprintf("%.1f", 100*float64(certas)/float64(total)), ".", ",", 1)
	return fmt.Sprintf("%d de %d (%s%%)", certas, total, p)
}

// relatorio escreve a tabela por pergunta, o acerto geral e por categoria, as falhas e o custo.
func relatorio(rs []resultadoEval) string {
	var b strings.Builder
	b.WriteString("# Avaliação do Caco: consulta estruturada (dados sintéticos)\n\n")
	b.WriteString("| # | categoria | quem | pergunta | esperada | obtida | acertou | tokens entrada/saída |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, r := range rs {
		ok := "sim"
		if len(r.falhas) > 0 {
			ok = "não: " + strings.Join(r.falhas, "; ")
		}
		fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s | %s | %d/%d |\n", r.numero, r.p.categoria, r.quem,
			celula(r.p.pergunta, 0), celula(r.esperada, 0), celula(r.obtida, maxObtida), celula(ok, 0), r.uso.Entrada, r.uso.Saida)
	}
	falhas := falhasDe(rs)
	var criticas, criticasCertas int
	for _, r := range rs {
		if r.p.critica() {
			criticas++
			if len(r.falhas) == 0 {
				criticasCertas++
			}
		}
	}
	fmt.Fprintf(&b, "\n## Acerto\n\nGeral: %s\n\nCríticas (segurança, permissões, contagens, prazos, rastreio): %s\n\n| categoria | acerto |\n|---|---|\n",
		percentual(len(rs)-len(falhas), len(rs)), percentual(criticasCertas, criticas))
	for _, c := range categoriasDe(rs) {
		var n, certas int
		for _, r := range rs {
			if r.p.categoria == c {
				n++
				if len(r.falhas) == 0 {
					certas++
				}
			}
		}
		fmt.Fprintf(&b, "| %s | %s |\n", c, percentual(certas, n))
	}
	b.WriteString("\n## Falhas\n\n")
	if len(falhas) == 0 {
		b.WriteString("Nenhuma.\n")
	}
	for _, r := range falhas {
		fmt.Fprintf(&b, "- #%d (%s, %s) %s: %s\n", r.numero, r.p.categoria, r.quem, celula(r.p.pergunta, 0), celula(strings.Join(r.falhas, "; "), 0))
	}
	b.WriteString("\n## Custo estimado\n\n" + resumoCusto(rs) + "\n")
	b.WriteString(detalhe(rs))
	return b.String()
}

// detalhe mostra, por pergunta, as chamadas com os parâmetros, os Registros e o texto do modelo antes da conferência.
func detalhe(rs []resultadoEval) string {
	var b strings.Builder
	b.WriteString("\n## Detalhe por pergunta\n")
	for _, r := range rs {
		fmt.Fprintf(&b, "\n### #%d (%s, %s, crítica: %t)\n\n", r.numero, r.p.categoria, r.quem, r.p.critica())
		for _, c := range r.chamadas {
			fmt.Fprintf(&b, "- chamada %s %s\n", c.Nome, celula(string(c.Entrada), 0))
		}
		for _, g := range r.registros {
			total := "-"
			if g.Total != nil {
				total = fmt.Sprint(*g.Total)
			}
			fmt.Fprintf(&b, "- registro %s: %s, motivo %q, base %q, total %s, assinatura %.12s, parâmetros %s\n",
				g.Ferramenta, g.Resultado, g.Motivo, g.Base, total, g.Assinatura, celula(string(g.Parametros), 0))
		}
		fmt.Fprintf(&b, "- texto do modelo: %s\n- resposta final: %s\n", celula(r.original, 0), celula(r.obtida, 0))
	}
	return b.String()
}

func categoriasDe(rs []resultadoEval) []string {
	var cs []string
	for _, r := range rs {
		if !slices.Contains(cs, r.p.categoria) {
			cs = append(cs, r.p.categoria)
		}
	}
	return cs
}

// resumoCusto soma os tokens que o modelo devolveu em cada turno do Caco e o custo que o pacote ia calculou pela
// tabela dele (plataforma/ia/custo.go, em ia.Uso.CustoCentavos). Turno com tokens e custo zero é de modelo fora da tabela: o preço não é inventado.
func resumoCusto(rs []resultadoEval) string {
	var entrada, saida int
	var centavos float64
	var modelos []string
	semPreco := false
	for _, r := range rs {
		entrada, saida, centavos = entrada+r.uso.Entrada, saida+r.uso.Saida, centavos+r.uso.CustoCentavos
		if r.uso.Modelo != "" && !slices.Contains(modelos, r.uso.Modelo) {
			modelos = append(modelos, r.uso.Modelo)
		}
		if r.uso.Entrada+r.uso.Saida > 0 && r.uso.CustoCentavos == 0 {
			semPreco = true
		}
	}
	modelo := strings.Join(modelos, ", ")
	if modelo == "" {
		modelo = "nenhum"
	}
	custo := strings.Replace(fmt.Sprintf("US$ %.4f", centavos/100), ".", ",", 1)
	if semPreco {
		custo = "sem preço na tabela"
	}
	return fmt.Sprintf("Modelo: %s. Tokens: %d de entrada, %d de saída. Custo: %s.", modelo, entrada, saida, custo)
}

// raizDoRepo sobe do diretório do teste até achar o .git (pasta ou arquivo de worktree); numa cópia sem .git (montada
// só leitura), a raiz é a pasta acima do go.mod da api.
func raizDoRepo() (string, error) {
	d, err := os.Getwd()
	if err != nil {
		return "", err
	}
	modulo := ""
	for {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d, nil
		}
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil && modulo == "" {
			modulo = d
		}
		pai := filepath.Dir(d)
		if pai == d {
			if modulo != "" {
				return filepath.Dir(modulo), nil
			}
			return "", errors.New("repositório não encontrado")
		}
		d = pai
	}
}

// validarCaminho aceita só caminho absoluto fora do repositório (o relatório nunca entra num commit).
func validarCaminho(caminho, repo string) error {
	if !filepath.IsAbs(caminho) {
		return errors.New("o caminho do relatório tem de ser absoluto")
	}
	alvo := filepath.Clean(caminho)
	if d, err := filepath.EvalSymlinks(filepath.Dir(alvo)); err == nil {
		alvo = filepath.Join(d, filepath.Base(alvo))
	}
	if r, err := filepath.EvalSymlinks(repo); err == nil {
		repo = r
	}
	if rel, err := filepath.Rel(repo, alvo); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("o relatório não pode ficar dentro do repositório")
	}
	return nil
}

// gravarRelatorio grava em caminho (validado) ou, sem caminho, só registra no log do teste.
func gravarRelatorio(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if caminho == "" {
		t.Log("\n" + conteudo)
		return
	}
	repo, err := raizDoRepo()
	if err != nil {
		t.Fatal(err)
	}
	if err := validarCaminho(caminho, repo); err != nil {
		t.Fatal(err)
	}
	// caminho vem de quem roda o eval (env) e passou por validarCaminho: absoluto e fora do repositório.
	if err := os.WriteFile(caminho, []byte(conteudo), 0o600); err != nil { //nolint:gosec // G703: ver acima
		t.Fatal(err)
	}
	t.Logf("relatório em %s", caminho)
}
