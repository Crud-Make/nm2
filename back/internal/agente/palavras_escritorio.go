package agente

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Régua do rascunho (spec 018, cenários 27 e 32), a mesma da tela.
const (
	minInstrucoes   = 10
	maxInstrucoes   = 20000
	maxPalavras     = 20
	maxTamanhoPalav = 60
)

// StatusRascunho é a versão que ainda não atende; as outras são publicada e superada (spec 018, "Dados").
const StatusRascunho = "rascunho"

// ErroCampo é texto fora da régua: vira 400 com o campo.
type ErroCampo struct{ Campo, Motivo string }

func (e *ErroCampo) Error() string { return e.Campo + ": " + e.Motivo }

// normalizada compara palavras como o detector: minúscula, sem acento e sem pontuação.
func normalizada(p string) string {
	return strings.Join(palavras(p), " ")
}

// palavrasDoNicho é a lista fixa do nicho; só quem fala com o cliente tem: o Atendimento e os criados (spec 029, cenário 4).
func (m *Modulo) palavrasDoNicho(papel string) []string {
	if !temPalavras(papel) {
		return []string{}
	}
	return append([]string{}, m.nicho.Palavras...)
}

// doEscritorio tira as do nicho: a versão 1 gravada antes da parte 2 tem as duas listas juntas.
func (m *Modulo) doEscritorio(ps []string) []string {
	doNicho := conjuntoNormalizado(m.nicho.Palavras)
	saida := []string{}
	for _, p := range ps {
		if !doNicho[normalizada(p)] {
			saida = append(saida, p)
		}
	}
	return saida
}

func conjuntoNormalizado(ps []string) map[string]bool {
	c := make(map[string]bool, len(ps))
	for _, p := range ps {
		c[normalizada(p)] = true
	}
	return c
}

func mesmoConjunto(a, b []string) bool {
	ca, cb := conjuntoNormalizado(a), conjuntoNormalizado(b)
	if len(ca) != len(cb) {
		return false
	}
	for p := range ca {
		if !cb[p] {
			return false
		}
	}
	return true
}

// validarRascunho aplica a régua e devolve as palavras aparadas; o texto dos erros é constante (vai no title).
func (m *Modulo) validarRascunho(papel, instrucoes string, ps []string) (string, []string, error) {
	if n := utf8.RuneCountInString(strings.TrimSpace(instrucoes)); n < minInstrucoes || n > maxInstrucoes {
		return "", nil, &ErroCampo{"instrucoes", fmt.Sprintf("de %d a %d caracteres", minInstrucoes, maxInstrucoes)}
	}
	if !temPalavras(papel) && len(ps) > 0 { // o detector de palavras só vigia quem fala com o cliente
		return "", nil, &ErroCampo{"palavras", "só o Atendimento e os agentes criados têm palavras"}
	}
	if len(ps) > maxPalavras {
		return "", nil, &ErroCampo{"palavras", fmt.Sprintf("até %d", maxPalavras)}
	}
	doNicho, vistas := conjuntoNormalizado(m.nicho.Palavras), map[string]bool{}
	saida := make([]string, 0, len(ps))
	for _, p := range ps {
		p = strings.TrimSpace(p)
		chave := normalizada(p)
		switch {
		case utf8.RuneCountInString(p) > maxTamanhoPalav || chave == "":
			return "", nil, &ErroCampo{"palavras", fmt.Sprintf("cada uma de 1 a %d caracteres", maxTamanhoPalav)}
		case vistas[chave]:
			return "", nil, &ErroCampo{"palavras", "há palavra repetida"}
		case doNicho[chave]:
			return "", nil, &ErroCampo{"palavras", "há palavra que já está na lista do nicho"}
		}
		vistas[chave] = true
		saida = append(saida, p)
	}
	return instrucoes, saida, nil
}

// temPalavras: o detector de palavras vigia o Atendimento e os criados.
func temPalavras(papel string) bool { return papel == PapelAtendimento || papel == PapelCriado }
