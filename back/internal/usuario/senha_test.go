package usuario_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// Critério 15 da spec 002: de 8 a 128 caracteres (runas) e diferente do e-mail.
func TestRegraDaSenha(t *testing.T) {
	pool := testebanco.Pool(t)
	casos := []struct {
		nome   string
		senha  string
		igual  bool
		aceita bool
	}{
		{"7 caracteres", "1234567", false, false},
		{"8 caracteres", "admin123", false, true},
		{"8 runas multibyte", "çãéíõúàê", false, true},
		{"128 caracteres", strings.Repeat("a", 128), false, true},
		{"129 caracteres", strings.Repeat("a", 129), false, false},
		{"igual ao e-mail", "", true, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var id pgtype.UUID
			if err := pool.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&id); err != nil {
				t.Fatal(err)
			}
			email := "senha-" + id.String() + "@exemplo.invalid"
			s := c.senha
			if c.igual {
				s = strings.ToUpper(email)
			}
			_, err := usuario.CriarAdmin(t.Context(), pool, "Escritório", usuario.Novo{Email: email, Nome: "Ana", Senha: s})
			if c.aceita && err != nil {
				t.Fatalf("esperava aceitar, veio %v", err)
			}
			if !c.aceita && !errors.Is(err, usuario.ErrSenhaFraca) {
				t.Fatalf("esperava ErrSenhaFraca, veio %v", err)
			}
		})
	}
}
