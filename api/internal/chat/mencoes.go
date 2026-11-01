package chat

import (
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgtype"
)

// mencionados segue lib/chat.ts:9-21, conferido no Go: @todos marca todos os participantes; @primeironome marca quem
// está na conversa com esse primeiro nome. @nome de quem não participa fica só como texto (item 11).
func mencionados(texto string, participantes map[pgtype.UUID]string) []pgtype.UUID {
	out := []pgtype.UUID{}
	if temMencao(texto, "todos") {
		for id := range participantes {
			out = append(out, id)
		}
		return out
	}
	for id, nome := range participantes {
		campos := strings.Fields(nome)
		if len(campos) > 0 && temMencao(texto, campos[0]) {
			out = append(out, id)
		}
	}
	return out
}

// temMencao acha "@nome" sem diferenciar maiúsculas e com o nome terminando ali (não pega "@ana" em "@anabela").
func temMencao(texto, nome string) bool {
	alvo := []rune(strings.ToLower("@" + nome))
	runas := []rune(strings.ToLower(texto))
	for i := 0; i+len(alvo) <= len(runas); i++ {
		if string(runas[i:i+len(alvo)]) != string(alvo) {
			continue
		}
		if fim := i + len(alvo); fim == len(runas) || !palavra(runas[fim]) {
			return true
		}
	}
	return false
}

func palavra(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
