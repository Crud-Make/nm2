package conversa

import (
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Cenários da spec 003 cobertos aqui: 25, 26 e 27 na camada de banco.

func (e escritorio) atendente(t *testing.T, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, lower($2) || '-' || uuidv7() || '@teste.local', $2, 'atendente', 'x') RETURNING id`,
		e.tenant, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e escritorio) passarAoHumano(t *testing.T, conversa pgtype.UUID) {
	t.Helper()
	_, err := e.pool.Exec(t.Context(), `UPDATE conversas SET atendimento = 'aguardando_humano', motivo = 'pediu advogado',
		aguardando_desde = now() WHERE tenant_id = $1 AND id = $2`, e.tenant, conversa)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAssumirConversa_DoisAoMesmoTempoUmVence(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	conversa := e.todas(t, Filtro{})[0].ID
	e.passarAoHumano(t, conversa)
	ana, bia := e.atendente(t, "Ana"), e.atendente(t, "Bia")

	var venceram sync.Map
	var wg sync.WaitGroup
	for _, quem := range []pgtype.UUID{ana, bia} {
		wg.Go(func() {
			_, err := db.New(e.pool).AssumirConversa(t.Context(), db.AssumirConversaParams{
				TenantID: e.tenant, ID: conversa, UsuarioID: quem})
			switch {
			case err == nil:
				venceram.Store(quem, true)
			case !errors.Is(err, pgx.ErrNoRows):
				t.Error(err)
			}
		})
	}
	wg.Wait()

	c, err := db.New(e.pool).VerConversa(t.Context(), db.VerConversaParams{TenantID: e.tenant, ID: conversa})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := venceram.Load(c.AssumidaPor); !ok || c.Atendimento != "humano" {
		t.Fatalf("conversa = %s de %v, quero humano de quem venceu", c.Atendimento, c.AssumidaPor)
	}
	if n := contar(&venceram); n != 1 {
		t.Fatalf("%d venceram, quero 1", n)
	}
	if _, err := db.New(e.pool).AssumirConversa(t.Context(), db.AssumirConversaParams{
		TenantID: e.tenant, ID: conversa, UsuarioID: c.AssumidaPor}); err != nil {
		t.Errorf("repetir pelo mesmo atendente = %v, quero sucesso", err)
	}
}

func TestDevolverConversa_SoQuemAssumiu(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	conversa := e.todas(t, Filtro{})[0].ID
	e.passarAoHumano(t, conversa)
	ana, bia := e.atendente(t, "Ana"), e.atendente(t, "Bia")
	q := db.New(e.pool)
	if _, err := q.AssumirConversa(t.Context(), db.AssumirConversaParams{TenantID: e.tenant, ID: conversa, UsuarioID: ana}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.DevolverConversa(t.Context(), db.DevolverConversaParams{TenantID: e.tenant, ID: conversa, UsuarioID: bia}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("Bia devolver a da Ana = %v, quero ErrNoRows", err)
	}
	if _, err := q.DevolverConversa(t.Context(), db.DevolverConversaParams{TenantID: e.tenant, ID: conversa, UsuarioID: ana}); err != nil {
		t.Fatal(err)
	}
	c, err := q.VerConversa(t.Context(), db.VerConversaParams{TenantID: e.tenant, ID: conversa})
	if err != nil {
		t.Fatal(err)
	}
	if c.Atendimento != "ia" || c.AssumidaPor.Valid || c.Motivo.Valid || c.AguardandoDesde.Valid {
		t.Errorf("devolvida = %+v, quero ia e o resto vazio", c)
	}
}

func TestAtendimento_TenantBNaoMexeNoA(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551190", "w-a", base)
	conversaA := a.todas(t, Filtro{})[0].ID
	a.passarAoHumano(t, conversaA)
	q := db.New(pool)

	if _, err := q.VerConversa(t.Context(), db.VerConversaParams{TenantID: b.tenant, ID: conversaA}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B ver a do A = %v, quero ErrNoRows", err)
	}
	if _, err := q.AssumirConversa(t.Context(), db.AssumirConversaParams{
		TenantID: b.tenant, ID: conversaA, UsuarioID: b.atendente(t, "Bia")}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("B assumir a do A = %v, quero ErrNoRows", err)
	}
	if _, err := q.AssumirConversa(t.Context(), db.AssumirConversaParams{
		TenantID: a.tenant, ID: conversaA, UsuarioID: b.atendente(t, "Caio")}); err == nil {
		t.Error("atendente do B assumiu conversa do A: a FK composta devia barrar")
	}
	if n := len(precisaDeVoce(t, q, a.tenant)); n != 1 {
		t.Errorf("A tem %d na aba precisa, quero 1", n)
	}
	if n := len(precisaDeVoce(t, q, b.tenant)); n != 0 {
		t.Errorf("B viu %d do A na aba precisa", n)
	}
}

func precisaDeVoce(t *testing.T, q *db.Queries, tenant pgtype.UUID) []db.ListarPrecisaDeVoceRow {
	t.Helper()
	linhas, err := q.ListarPrecisaDeVoce(t.Context(), db.ListarPrecisaDeVoceParams{
		TenantID: tenant, CursorEm: pgtype.Timestamptz{InfinityModifier: pgtype.NegativeInfinity, Valid: true},
		CursorID: pgtype.UUID{Valid: true}, Limite: 10})
	if err != nil {
		t.Fatal(err)
	}
	return linhas
}

func contar(m *sync.Map) int {
	n := 0
	m.Range(func(_, _ any) bool { n++; return true })
	return n
}
