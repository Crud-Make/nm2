package usuario

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario/internal/db"
)

// emailUnico deixa o teste rodar de novo no mesmo banco: o e-mail é único no sistema todo.
func emailUnico(nome string) string {
	return fmt.Sprintf("%s-%d@teste.local", nome, time.Now().UnixNano())
}

func novoUsuario(t *testing.T, q *db.Queries, email string) (tenant, usuario pgtype.UUID) {
	t.Helper()
	tenant, err := q.CriarTenant(t.Context(), "Escritório de teste")
	if err != nil {
		t.Fatal(err)
	}
	usuario, err = q.CriarUsuario(t.Context(), db.CriarUsuarioParams{
		TenantID: tenant, Email: email, Nome: "Ana", Papel: "atendente", SenhaHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return tenant, usuario
}

func TestSessao_ValidaAteRevogar(t *testing.T) {
	q := db.New(testebanco.Pool(t))
	tenant, usuario := novoUsuario(t, q, emailUnico("ana"))
	token := []byte(emailUnico("token"))
	s, err := q.CriarSessao(t.Context(), db.CriarSessaoParams{TenantID: tenant, UsuarioID: usuario, TokenHash: token})
	if err != nil {
		t.Fatal(err)
	}
	v, err := q.ValidarSessao(t.Context(), token)
	if err != nil || v.ID != s.ID || v.TenantID != tenant || v.Papel != "atendente" {
		t.Fatalf("validar = %+v, %v; quero a sessão criada", v, err)
	}
	if n, err := q.RevogarSessao(t.Context(), db.RevogarSessaoParams{TenantID: tenant, ID: s.ID}); n != 1 || err != nil {
		t.Fatalf("revogar = %d, %v", n, err)
	}
	if _, err := q.ValidarSessao(t.Context(), token); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("sessão revogada = %v, quero ErrNoRows", err)
	}
}

func TestUsuario_EmailRepetidoNaoEntra(t *testing.T) {
	q := db.New(testebanco.Pool(t))
	email := emailUnico("bia")
	tenant, _ := novoUsuario(t, q, email)
	_, err := q.CriarUsuario(t.Context(), db.CriarUsuarioParams{
		TenantID: tenant, Email: email, Nome: "Outra", Papel: "admin", SenhaHash: "x"})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("e-mail repetido = %v, quero ErrNoRows", err)
	}
}

func TestUsuario_TenantBNaoLeOA(t *testing.T) {
	q := db.New(testebanco.Pool(t))
	tenantA, ana := novoUsuario(t, q, emailUnico("a"))
	tenantB, _ := novoUsuario(t, q, emailUnico("b"))
	if _, err := q.BuscarUsuario(t.Context(), db.BuscarUsuarioParams{TenantID: tenantB, ID: ana}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B buscar a Ana = %v, quero ErrNoRows", err)
	}
	nomes, err := q.NomesDeUsuarios(t.Context(), db.NomesDeUsuariosParams{TenantID: tenantB, Ids: []pgtype.UUID{ana}})
	if err != nil || len(nomes) != 0 {
		t.Errorf("B leu %d nomes do A (%v)", len(nomes), err)
	}
	u, err := q.BuscarUsuario(t.Context(), db.BuscarUsuarioParams{TenantID: tenantA, ID: ana})
	if err != nil || u.TenantNome != "Escritório de teste" {
		t.Errorf("A buscar a Ana = %+v, %v", u, err)
	}
}
