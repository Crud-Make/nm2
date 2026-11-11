package conversa

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

func TestBusca_NomePreviaTelefoneEEscape(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "5511900001111", "oi_mundo", base)
	e.receber(t, "whatsapp", "5511900002222", "50% off", base.Add(time.Minute))
	e.receber(t, "instagram", "ig-77", "ola", base.Add(2*time.Minute))

	casos := []struct {
		busca string
		quero int
	}{
		{"ana", 3},           // nome do contato, sem diferenciar maiúscula
		{"oi_mundo", 1},      // prévia
		{"oi%mundo", 0},      // % é texto, não curinga
		{"o_mundo", 0},       // _ é texto, não curinga
		{"50%", 1},           // prévia com %
		{"5511900002222", 1}, // telefone inteiro
		{"+55 (11) 9000", 2}, // telefone com pontuação, 4 dígitos ou mais
		{"2222", 1},          // 4 dígitos
		{"222", 0},           // 3 dígitos não viram telefone
		{"ig-77", 0},         // id do Instagram não é telefone: só nome e prévia
		{"inexistente-xyz", 0},
	}
	for _, c := range casos {
		// Limite 1: o cursor atravessa as páginas sem repetir nem perder conversa.
		if n := len(e.todas(t, Filtro{Busca: c.busca, Limite: 1})); n != c.quero {
			t.Errorf("busca %q: %d conversas, quero %d", c.busca, n, c.quero)
		}
	}
}

func TestBusca_CurtaOuLongaEhFiltroInvalido(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	for _, busca := range []string{"a", " a ", "  ", strings.Repeat("x", 81)} {
		if _, err := ListarConversas(t.Context(), e.pool, e.tenant, Filtro{Busca: busca}); !errors.Is(err, ErrFiltroInvalido) {
			t.Errorf("lista com busca %q: %v, quero ErrFiltroInvalido", busca, err)
		}
	}
}
