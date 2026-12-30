package dossie

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

const (
	textoMaximo  = 300
	tituloMaximo = 120
	formatoDia   = "02/01/2006"
	formatoHora  = "02/01/2006 15:04"
)

var fusoSP = fusoDeSaoPaulo()

func fusoDeSaoPaulo() *time.Location {
	if l, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return l
	}
	return time.FixedZone("BRT", -3*60*60)
}

func dia(t time.Time) string  { return t.In(fusoSP).Format(formatoDia) }
func hora(t time.Time) string { return t.In(fusoSP).Format(formatoHora) }

// seguro mascara o rótulo e o texto juntos, porque a senha pode estar no texto e a palavra "senha" no título, e corta
// o texto em 300 caracteres.
func seguro(rotulo, texto string) string {
	return conhecimento.LinhaSegura(rotulo+texto, utf8.RuneCountInString(rotulo)+textoMaximo)
}

func curto(titulo string) string {
	if r := []rune(titulo); len(r) > tituloMaximo {
		return string(r[:tituloMaximo]) + "…"
	}
	return titulo
}

// legivel troca a chave do banco ("falta_documento") pelo texto ("falta documento").
func legivel(chave string) string { return strings.ReplaceAll(chave, "_", " ") }
