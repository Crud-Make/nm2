// Package segredo acha em texto livre a chave de serviço e a senha que não vieram logo depois de "rótulo:".
package segredo

import (
	"regexp"
	"strings"
)

// Marca fica no lugar do valor; a auditoria do acervo conta o que ainda não foi trocado.
const Marca = "[CREDENCIAL_REMOVIDA]" //nolint:gosec // marcador que substitui o valor, não é credencial

// chaves são os formatos conhecidos de chave de serviço, que valem sem rótulo nenhum por perto. A pista é o pedaço, em
// minúsculas, que toda chave do formato tem: sem ela no texto, a expressão nem roda.
var chaves = []struct {
	pista   string
	formato *regexp.Regexp
	troca   string
}{
	{"private key", regexp.MustCompile(`(?s)-----BEGIN[A-Z ]*PRIVATE KEY-----.*?(?:-----END[A-Z ]*PRIVATE KEY-----|\z)`), Marca},
	{"eyj", regexp.MustCompile(`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`), Marca},
	{"bearer", regexp.MustCompile(`(?i)\b(Bearer)\s+[^\s\["]+`), "$1 " + Marca},
	{"basic", regexp.MustCompile(`(?i)\b(Basic)\s+[A-Za-z0-9+/=]{8,}`), "$1 " + Marca},
	{"sk-", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`), Marca},
	{"k_", regexp.MustCompile(`\b[spr]k_(?:live|test)_[A-Za-z0-9]+`), Marca},
	{"pk_", regexp.MustCompile(`\bpk_\d+_[A-Z0-9]{20,}`), Marca},
	{"glpat-", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]+`), Marca},
	{"akia", regexp.MustCompile(`AKIA[0-9A-Z]{16}`), Marca},
	{"asia", regexp.MustCompile(`ASIA[0-9A-Z]{16}`), Marca},
	{"gh", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9_]{10,}`), Marca},
	{"github_pat_", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{10,}`), Marca},
	{"xox", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`), Marca},
	{"aiza", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}`), Marca},
	{"eaa", regexp.MustCompile(`\bEAA[0-9A-Za-z]{30,}`), Marca},
	{"-", regexp.MustCompile(`\b\d{6}(?:-\d{6}){7}\b`), Marca}, // recuperação do BitLocker
	{"://", regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*://)[^\s/:@\[]+:[^\s/@]+@`), "${1}" + Marca + "@"},
}

// TrocarChaves troca pela Marca toda chave de serviço de formato conhecido (OpenAI, Google, Meta, GitHub, ClickUp e afins).
func TrocarChaves(texto string) string {
	minusculas := strings.ToLower(texto)
	for _, c := range chaves {
		if strings.Contains(minusculas, c.pista) {
			texto = c.formato.ReplaceAllString(texto, c.troca)
		}
	}
	return texto
}
