package historico

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// gravarResponsaveis põe na fotografia de referência as linhas de linhasResponsaveis, todas visíveis à equipe
// (perfil 0) ou nenhuma (perfil 8, sem linha de permissão).
func (a *ambienteConsulta) gravarResponsaveis(t *testing.T, perfil int) {
	t.Helper()
	a.linhas = linhasResponsaveis()
	for _, l := range a.linhas {
		it := l.item
		_, err := a.pool.Exec(t.Context(), `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo,
			linha, dados, hmac_linha_original, hash_linha, responsaveis) VALUES ($1,$2,$3,$4,'{}',$5,$5,$6)`,
			a.tenant, a.foto, it.IDExterno, it.Linha, it.HashLinha, it.Responsaveis)
		if err != nil {
			t.Fatal(err)
		}
		a.permissao(t, a.foto, it.IDExterno, perfil)
	}
}

func TestResponsavelPorPessoaNoBanco(t *testing.T) {
	a := novoAmbiente(t, 0)
	a.gravarResponsaveis(t, 0)
	c := Consulta{Entidade: EntidadeTarefa, AgruparPor: "responsavel"}
	got, err := a.m.Contar(t.Context(), a.admin(), c)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := contarEmMemoria(c, a.linhas, "")
	if !reflect.DeepEqual(got.Grupos, want.Grupos) || got.Grupos[1].Rotulo != fulano || got.Grupos[1].Total != 3 {
		t.Fatalf("banco %+v, oráculo %+v", got.Grupos, want.Grupos)
	}
	for _, pedido := range []string{fulano, fulanoMencE} {
		n, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa,
			Filtros: Filtros{Responsaveis: []string{pedido}}})
		if err != nil || n.Total != 3 {
			t.Fatalf("filtro %q: %d (%v)", pedido, n.Total, err)
		}
	}
	v, err := a.m.ValoresDosFiltros(t.Context(), a.admin(), EntidadeTarefa, "", pgtype.UUID{})
	if err != nil || !reflect.DeepEqual(v.Dimensoes["responsaveis"], valoresDe(a.linhas).Dimensoes["responsaveis"]) {
		t.Fatalf("valores %+v (%v)", v.Dimensoes["responsaveis"], err)
	}
	// o original fica como veio: a coluna e a lista devolvem as duas grafias da t1.
	var bruto []string
	if err := a.pool.QueryRow(t.Context(), `SELECT responsaveis FROM registros_historicos_clickup
		WHERE tenant_id = $1 AND fotografia_id = $2 AND id_externo = 't001'`, a.tenant, a.foto).Scan(&bruto); err != nil {
		t.Fatal(err)
	}
	p, err := a.m.Listar(t.Context(), a.admin(), Consulta{Entidade: EntidadeTarefa, Filtros: Filtros{IDs: []string{"t001"}}})
	if err != nil || len(p.Itens) != 1 || !slices.Equal(bruto, []string{fulano, fulanoMenc}) ||
		!slices.Equal(p.Itens[0].Responsaveis, bruto) {
		t.Fatalf("original mudou: coluna %v, lista %+v (%v)", bruto, p.Itens, err)
	}
}

func TestResponsavelSemPermissaoVeZero(t *testing.T) {
	a := novoAmbiente(t, 0)
	a.gravarResponsaveis(t, 8)
	n, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa, AgruparPor: "responsavel"})
	if err != nil || n.Total != 0 || len(n.Grupos) != 0 {
		t.Fatalf("equipe sem permissão: %d %+v (%v)", n.Total, n.Grupos, err)
	}
	v, err := a.m.ValoresDosFiltros(t.Context(), a.equipe(), EntidadeTarefa, "", pgtype.UUID{})
	if err != nil || len(v.Dimensoes["responsaveis"]) != 0 {
		t.Fatalf("valores sem permissão: %+v (%v)", v.Dimensoes["responsaveis"], err)
	}
	_, err = a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa,
		Filtros: Filtros{Responsaveis: []string{fulanoMenc}}})
	var amb ErrFiltroAmbiguo
	if !errors.As(err, &amb) || len(amb.Candidatos) != 0 {
		t.Fatalf("filtro sem permissão: %v", err)
	}
}
