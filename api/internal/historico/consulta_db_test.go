package historico

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// consultasDeTeste cobre cada filtro e cada agrupamento.
func consultasDeTeste() []Consulta {
	c := func(f Filtros, por string) Consulta {
		return Consulta{Entidade: EntidadeTarefa, Base: BaseHistorico, Filtros: f, AgruparPor: por}
	}
	return []Consulta{
		c(Filtros{}, ""),
		c(Filtros{Espacos: []string{"juridico"}}, ""),
		c(Filtros{Espacos: []string{"NAO RETORNADO PELA ORIGEM."}}, "lista"),
		c(Filtros{Listas: []string{"prazos", "audiencias"}}, "status"),
		c(Filtros{Status: []string{"concluida"}}, "espaco"),
		c(Filtros{Responsaveis: []string{"ana"}}, "responsavel"),
		c(Filtros{SituacaoResponsaveis: []string{"nulo"}}, "responsavel"),
		c(Filtros{SituacaoResponsaveis: []string{"lista_vazia"}}, ""),
		c(Filtros{SituacaoPrazo: []string{"texto_nao_data"}}, "situacao_prazo"),
		c(Filtros{Prazo: &Intervalo{De: "2026-03-01", Ate: "2026-06-10"}}, "mes_prazo"),
		c(Filtros{Arquivada: []string{"Sim"}}, "validacao_operacional"),
		c(Filtros{ValidacaoOperacional: []string{"validada"}}, "prioridade"),
		c(Filtros{IDs: []string{"t001", "t002", "t030"}}, "pasta"),
		c(Filtros{}, "mes_prazo"),
	}
}

func TestContarIgualAoOraculo(t *testing.T) {
	a := novoAmbiente(t, 40)
	for _, quem := range []struct {
		nome   string
		admin  bool
		linhas []linhaConsulta
	}{{"admin", true, a.linhas}, {"equipe", false, a.visiveisAEquipe()}} {
		for _, c := range consultasDeTeste() {
			id := a.admin()
			if !quem.admin {
				id = a.equipe()
			}
			got, err := a.m.Contar(t.Context(), id, c)
			want, errO := contarEmMemoria(c, quem.linhas, "")
			if (err == nil) != (errO == nil) {
				t.Fatalf("%s %+v: erro %v, oráculo %v", quem.nome, c.Filtros, err, errO)
			}
			if err != nil {
				continue
			}
			if got.Total != want.Total || !reflect.DeepEqual(got.Grupos, want.Grupos) || !slices.Equal(got.Avisos, want.Avisos) {
				t.Fatalf("%s %+v por %s:\n banco %d %+v %v\n oráculo %d %+v %v", quem.nome, c.Filtros, c.AgruparPor,
					got.Total, got.Grupos, got.Avisos, want.Total, want.Grupos, want.Avisos)
			}
		}
	}
}

func TestListarIgualAoOraculoSemRepetir(t *testing.T) {
	a := novoAmbiente(t, 40)
	for _, ordenar := range ordens {
		c := Consulta{Entidade: EntidadeTarefa, Ordenar: ordenar, Tamanho: 7}
		var ids []string
		for pag := 0; pag < 20; pag++ {
			p, err := a.m.Listar(t.Context(), a.admin(), c)
			if err != nil {
				t.Fatal(err)
			}
			if p.Total != 40 {
				t.Fatalf("total %d", p.Total)
			}
			for _, i := range p.Itens {
				ids = append(ids, i.IDExterno)
			}
			if c.Cursor = p.ProximoCursor; c.Cursor == "" {
				break
			}
		}
		var oraculo []string
		for _, l := range filtrar(a.linhas, filtroResolvido{}, ordenar) {
			oraculo = append(oraculo, l.item.IDExterno)
		}
		if !slices.Equal(ids, oraculo) {
			t.Fatalf("ordem %s: páginas %v, oráculo %v", ordenar, ids, oraculo)
		}
	}
}

func TestRestritoInvisivelParaEquipe(t *testing.T) {
	a := novoAmbiente(t, 40)
	n, err := a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa, AgruparPor: "espaco"})
	if err != nil || n.Total != len(a.visiveisAEquipe()) {
		t.Fatalf("equipe vê %d (%v), esperado %d", n.Total, err, len(a.visiveisAEquipe()))
	}
	// t002 (perfil 2, espaço e2) é "Comercial"; só ele traz o valor para quem é da equipe? Os candidatos nunca saem de restritos.
	_, err = a.m.Contar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa, Filtros: Filtros{IDs: []string{"t002"}}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := a.m.ValoresDosFiltros(t.Context(), a.equipe(), EntidadeTarefa, "", pgtype.UUID{})
	if err != nil {
		t.Fatal(err)
	}
	permitidos := permitidosDe(a.visiveisAEquipe())
	for _, vc := range v.Dimensoes["espacos"] {
		if !slices.Contains(permitidos["espacos"], *vc.Valor) {
			t.Fatalf("candidato de registro restrito: %s", *vc.Valor)
		}
	}
	adm, _ := a.m.Contar(t.Context(), a.admin(), Consulta{Entidade: EntidadeTarefa})
	if adm.Total != 40 {
		t.Fatalf("admin vê %d", adm.Total)
	}
}

func TestCadaDimensaoSozinhaEsconde(t *testing.T) {
	a := novoAmbiente(t, 10)
	p, err := a.m.Listar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, i := range p.Itens {
		ids = append(ids, i.IDExterno)
	}
	// perfis 2..8 escondem (espaço, área, área não identificada, cliente travado, direção, a revisar, sem linha).
	if !slices.Equal(ids, []string{"t001", "t009", "t010"}) {
		t.Fatalf("equipe vê %v", ids)
	}
}

func TestOutroTenantNaoAcha(t *testing.T) {
	a := novoAmbiente(t, 5)
	b := novoAmbiente(t, 5)
	_, err := a.m.Contar(t.Context(), b.admin(), Consulta{Entidade: EntidadeTarefa, FotografiaID: a.foto.String()})
	if !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("outro tenant: %v", err)
	}
}

func TestCursorPresoAPermissoesEFotografia(t *testing.T) {
	a := novoAmbiente(t, 40)
	c := Consulta{Entidade: EntidadeTarefa, Tamanho: 1}
	p, err := a.m.Listar(t.Context(), a.equipe(), c)
	if err != nil || p.ProximoCursor == "" {
		t.Fatalf("primeira página: %v", err)
	}
	c.Cursor = p.ProximoCursor
	// travar, destravar ou excluir um cliente depois da primeira página muda o escopo: 409 (spec 094, Fase 2, item 2).
	a.travado = []pgtype.UUID{a.c1, a.c2}
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("travar cliente entre páginas: %v", err)
	}
	a.travado = []pgtype.UUID{a.c1}
	a.validos = []pgtype.UUID{a.c1}
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("excluir cliente entre páginas: %v", err)
	}
	a.validos = []pgtype.UUID{a.c2, a.c1} // mesma lista em outra ordem: o cursor segue
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); err != nil {
		t.Fatalf("mesma lista em outra ordem: %v", err)
	}
	a.visiveis = nil
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("escopo mudou: %v", err)
	}
	a.visiveis = []pgtype.UUID{a.e1}
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO versoes_permissoes_historicas (tenant_id, versao) VALUES ($1, 1)`, a.tenant); err != nil {
		t.Fatal(err)
	}
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("versão mudou: %v", err)
	}
	outra := a.novaFotografia(t, 3, false)
	c.FotografiaID = outra.String()
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); !errors.Is(err, ErrCursorInvalido) {
		t.Fatalf("outra fotografia: %v", err)
	}
}
