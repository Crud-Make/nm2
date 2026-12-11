package usuario

import (
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario/internal/db"
)

func sessaoDe(t *testing.T, q *db.Queries, email string) (sessao.Identidade, []byte) {
	t.Helper()
	tenant, usuario := novoUsuario(t, q, email)
	token := []byte(emailUnico("token"))
	s, err := q.CriarSessao(t.Context(), db.CriarSessaoParams{TenantID: tenant, UsuarioID: usuario, TokenHash: token})
	if err != nil {
		t.Fatal(err)
	}
	return sessao.Identidade{SessaoID: s.ID, TenantID: tenant, UsuarioID: usuario, Email: email}, token
}

// Spec 065: definir trava, senha errada não destrava, a certa libera a sessão; outro escritório segue livre.
func TestCerebro_DefinirTravarDestravar(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	m := New(pool)
	dono, token := sessaoDe(t, q, emailUnico("dono"))
	_, tokenOutro := sessaoDe(t, q, emailUnico("outro"))

	if err := m.DefinirCerebro(t.Context(), dono, "segredo-forte"); err != nil {
		t.Fatal(err)
	}
	if err := m.DefinirCerebro(t.Context(), dono, "outra-senha"); !errors.Is(err, errCerebroDefinida) {
		t.Fatalf("redefinir: %v", err)
	}
	if trav, _ := q.CerebroTravadoPorToken(t.Context(), token); !trav {
		t.Fatal("com senha e sem destravar deveria estar travado")
	}
	if trav, _ := q.CerebroTravadoPorToken(t.Context(), tokenOutro); trav {
		t.Fatal("outro escritório não tem senha: não pode travar")
	}
	if _, err := m.DestravarCerebro(t.Context(), dono, "errada-123"); !errors.Is(err, errSenhaAtual) {
		t.Fatalf("senha errada: %v", err)
	}
	if _, err := m.DestravarCerebro(t.Context(), dono, "segredo-forte"); err != nil {
		t.Fatal(err)
	}
	if trav, _ := m.CerebroTravado(t.Context(), dono); trav {
		t.Fatal("destravado deveria liberar a sessão")
	}
}
