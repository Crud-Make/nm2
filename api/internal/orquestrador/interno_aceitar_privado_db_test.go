package orquestrador

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Repetir o aceite relê a tarefa só para quem ainda a vê (espaço privado, 055-A1): a que foi para espaço privado, ou
// que não existe mais, é ErrNaoEncontrada.
func TestInterno_RepetirAceiteEspacoPrivado(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	eu, resp := quem(e.tenant, e.usuario), e.outro.String()
	if _, err := a.cartoes().AceitarProposta(t.Context(), eu, id, Complemento{ResponsavelID: &resp}); err != nil {
		t.Fatal(err)
	}
	var espaco pgtype.UUID
	a.scan(t, `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Sócios', true, 'x') RETURNING id),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'L', 'a' FROM e RETURNING id, espaco_id)
		UPDATE tarefas SET lista_id = l.id FROM l WHERE tenant_id = $1 RETURNING l.espaco_id`, &espaco, e.tenant)
	repetir := func(p sessao.Papel, tenant pgtype.UUID) error {
		q := quem(tenant, e.usuario)
		q.Papel = p
		_, err := a.cartoes().AceitarProposta(t.Context(), q, id, Complemento{})
		return err
	}
	if err := repetir(sessao.Atendente, e.tenant); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("de fora = %v, quer ErrNaoEncontrada", err)
	}
	if err := repetir(sessao.Admin, a.equipe(t).tenant); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("outro escritório = %v, quer ErrNaoEncontrada", err)
	}
	for _, p := range []sessao.Papel{sessao.Admin, sessao.Gestor} {
		if err := repetir(p, e.tenant); err != nil {
			t.Errorf("%s = %v", p, err)
		}
	}
	a.scan(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3) RETURNING espaco_id`,
		&espaco, e.tenant, espaco, e.usuario)
	if err := repetir(sessao.Atendente, e.tenant); err != nil {
		t.Errorf("membro = %v", err)
	}
}
