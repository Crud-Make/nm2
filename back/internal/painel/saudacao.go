package painel

import (
	"fmt"
	"strings"
	"time"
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

// frases são as linhas da saudação montadas pelo servidor: meta (quando houver) e comprovantes esperando.
func frases(p Empresarial) []string {
	out := []string{}
	if p.Curva.PctMeta != nil {
		out = append(out, fmt.Sprintf("Você está em %d%% da meta.", *p.Curva.PctMeta))
	}
	if n := len(p.AConferir); n > 0 {
		out = append(out, fmt.Sprintf("%d comprovante(s) esperando conferência.", n))
	}
	return out
}
