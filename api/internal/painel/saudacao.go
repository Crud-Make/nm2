package painel

import (
	"fmt"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/financeiro"
)

// fusoSP é o fuso do "hoje" do painel (regras comuns da spec 049).
var fusoSP = func() *time.Location {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return fuso
	}
	return time.FixedZone("-03", -3*60*60)
}()

// instanteSP é a meia-noite de São Paulo do dia civil d.
func instanteSP(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, fusoSP)
}

// cumprimento segue a hora de São Paulo: antes das 12h, antes das 18h, ou noite (item 7).
func cumprimento(agora time.Time) string {
	switch h := agora.In(fusoSP).Hour(); {
	case h < 12:
		return "Bom dia"
	case h < 18:
		return "Boa tarde"
	default:
		return "Boa noite"
	}
}

// primeiraPalavra é o primeiro nome; nome vazio ou com cara de e-mail não aparece (item 7).
func primeiraPalavra(nome string) *string {
	campos := strings.Fields(nome)
	if len(campos) == 0 || strings.Contains(campos[0], "@") {
		return nil
	}
	return &campos[0]
}

// frases são as 5 linhas da saudação do Empresarial (spec 068, cenário 8; NM ONE PainelEmpresarial.tsx:188-208):
// quanto entrou, % da meta, contatos novos, atraso para cobrar e comprovantes esperando; frase sem dado não aparece.
func frases(p Empresarial) []string {
	neste, palavra := "neste mês", "do mês"
	if p.Periodo == financeiro.Semanal {
		neste, palavra = "nesta semana", "da semana"
	}
	out := []string{"Nada entrou " + neste + " ainda"}
	if p.Entrou.Centavos > 0 {
		out[0] = fmt.Sprintf("%s entraram %s", reais(p.Entrou.Centavos), neste)
	}
	if p.Curva.PctMeta != nil {
		out = append(out, fmt.Sprintf("%d%% da meta %s já foi batida", *p.Curva.PctMeta, palavra))
	}
	if n := p.ContatosNovos.Periodo; n == 1 {
		out = append(out, "1 contato novo chegou no período")
	} else if n > 1 {
		out = append(out, fmt.Sprintf("%d contatos novos chegaram no período", n))
	}
	if p.EmAtraso.Parcelas > 0 {
		out = append(out, reais(p.EmAtraso.Centavos)+" em atraso para cobrar")
	}
	if n := len(p.AConferir); n == 1 {
		out = append(out, "1 comprovante esperando conferência")
	} else if n > 1 {
		out = append(out, fmt.Sprintf("%d comprovantes esperando conferência", n))
	}
	return out
}
