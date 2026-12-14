package listas

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func TestChaveDe(t *testing.T) {
	if c := chaveDe("  Família e Sucessões! "); c != "familia_e_sucessoes" {
		t.Fatalf("chave = %q", c)
	}
}

// Semeia as padrão uma vez, cria, renomeia, desliga e reordena só dentro do tenant.
func TestListas_FluxoEIsolamento(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	novo := func() pgtype.UUID {
		var id pgtype.UUID
		if err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('teste') RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	a, b := novo(), novo()

	l, err := Listar(ctx, pool, a, "motivo_perda")
	if err != nil || len(l) != len(padroes["motivo_perda"]) {
		t.Fatalf("listar: %v %d", err, len(l))
	}
	o, err := Criar(ctx, pool, a, "motivo_perda", "Já tem advogado")
	if err != nil || !o.Propria || o.Chave != "ja_tem_advogado" || int(o.Ordem) != len(l)+1 {
		t.Fatalf("criar: %v %+v", err, o)
	}
	desl := false
	isolamento(t, pool, b, o.ID)
	erros(t, pool, a)
	nome := "Contratou outro"
	o2, err := Ajustar(ctx, pool, a, o.ID, Ajuste{Rotulo: &nome, Ativa: &desl})
	if err != nil || o2.Rotulo != nome || o2.Ativa || o2.Ordem != o.Ordem {
		t.Fatalf("ajustar: %v %+v", err, o2)
	}
	if err := Ordenar(ctx, pool, a, "motivo_perda", []pgtype.UUID{o.ID}); err != nil {
		t.Fatal(err)
	}
	l, _ = Listar(ctx, pool, a, "motivo_perda")
	if l[0].ID != o.ID || len(l) != len(padroes["motivo_perda"])+1 {
		t.Fatalf("ordem: %+v", l[0])
	}
}

// isolamento: o tenant b não ajusta nem reordena a opção de a, e não a vê.
func isolamento(t *testing.T, pool Banco, b, id pgtype.UUID) {
	t.Helper()
	desl := false
	if _, err := Ajustar(t.Context(), pool, b, id, Ajuste{Ativa: &desl}); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("outro tenant ajustou: %v", err)
	}
	if err := Ordenar(t.Context(), pool, b, "motivo_perda", []pgtype.UUID{id}); err != nil {
		t.Fatal(err)
	}
	if lb, _ := Listar(t.Context(), pool, b, "motivo_perda"); len(lb) != len(padroes["motivo_perda"]) {
		t.Fatalf("tenant b vê %d", len(lb))
	}
}

func erros(t *testing.T, pool Banco, a pgtype.UUID) {
	t.Helper()
	if _, err := Criar(t.Context(), pool, a, "motivo_perda", "já tem advogado"); !errors.Is(err, ErrDuplicada) {
		t.Fatalf("duplicada: %v", err)
	}
	if _, err := Listar(t.Context(), pool, a, "nada"); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("tipo inválido: %v", err)
	}
}
