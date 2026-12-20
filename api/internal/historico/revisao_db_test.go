package historico

import (
	"errors"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (a *ambienteConsulta) idsDaEquipe(t *testing.T) []string {
	t.Helper()
	p, err := a.m.Listar(t.Context(), a.equipe(), Consulta{Entidade: EntidadeTarefa})
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(p.Itens))
	for _, i := range p.Itens {
		ids = append(ids, i.IDExterno)
	}
	return ids
}

func (a *ambienteConsulta) revisor() sessao.Identidade {
	adm := a.admin()
	adm.UsuarioID = a.e2 // a 0235 não tem FK de usuário; basta um UUID
	return adm
}

// t007 (perfil 7) só esconde por estar a revisar. liberar faz aparecer; manter_restrito depois de liberar volta a
// esconder (o admin que liberou por engano restringe de novo); cada decisão sobe a versão (cursor aberto dá 409);
// versão velha, outro escritório e atendente não gravam nada.
func TestRevisaoLiberarEDepoisManterRestritoEscondeDeNovo(t *testing.T) {
	a := novoAmbiente(t, 10)
	ctx := t.Context()
	antes := a.idsDaEquipe(t) // t001 e t010 sempre; t009 depende de o c2 estar entre os clientes válidos
	if !slices.Contains(antes, "t001") || slices.Contains(antes, "t007") || slices.Contains(antes, "t008") {
		t.Fatalf("antes: equipe vê %v", antes)
	}
	r, err := a.m.Revisar(ctx, a.revisor(), a.foto, PedidoRevisao{IDsExternos: []string{"t007", "t008", "zz"},
		Decisao: DecisaoLiberar, Motivo: "conferido sem credencial"})
	if err != nil || r.Revisados != 2 || r.ignorados != 1 || r.VersaoPermissoes != 1 {
		t.Fatalf("liberar = %+v (%v)", r, err)
	}
	// t008 não tinha linha de permissão: ganha uma com as dimensões não identificadas e segue restrito.
	quero := append(slices.Clone(antes), "t007")
	slices.Sort(quero)
	if ids := a.idsDaEquipe(t); !slices.Equal(ids, quero) {
		t.Fatalf("depois de liberar: equipe vê %v", ids)
	}
	pg, err := a.m.Listar(ctx, a.equipe(), Consulta{Entidade: EntidadeTarefa, Tamanho: 1})
	if err != nil || pg.ProximoCursor == "" {
		t.Fatalf("primeira página: %v", err)
	}
	r, err = a.m.Revisar(ctx, a.revisor(), a.foto, PedidoRevisao{IDsExternos: []string{"t007"},
		Decisao: DecisaoManterRestrito, Motivo: "ainda tem senha no link", VersaoPermissoes: 1})
	if err != nil || r.Revisados != 1 || r.VersaoPermissoes != 2 {
		t.Fatalf("manter_restrito = %+v (%v)", r, err)
	}
	conferirManterRestrito(t, a, antes, pg.ProximoCursor)
	conferirRevisaoRecusada(t, a)
}

// manter_restrito volta a esconder o que foi liberado e sobe a versão: o cursor aberto antes dá 409.
func conferirManterRestrito(t *testing.T, a *ambienteConsulta, antes []string, cursor string) {
	t.Helper()
	if ids := a.idsDaEquipe(t); !slices.Equal(ids, antes) {
		t.Fatalf("manter_restrito depois de liberar: equipe vê %v, quero %v", ids, antes)
	}
	c := Consulta{Entidade: EntidadeTarefa, Tamanho: 1, Cursor: cursor}
	if _, err := a.m.Listar(t.Context(), a.equipe(), c); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("cursor aberto antes da revisão = %v, quero 409", err)
	}
}

func conferirRevisaoRecusada(t *testing.T, a *ambienteConsulta) {
	t.Helper()
	ctx := t.Context()
	contar := func() (n int) {
		if err := a.pool.QueryRow(ctx, `SELECT count(*) FROM revisoes_registros_historicos WHERE tenant_id = $1`, a.tenant).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	antes := contar()
	pedido := PedidoRevisao{IDsExternos: []string{"t002"}, Decisao: DecisaoLiberar, Motivo: "versão velha", VersaoPermissoes: 1}
	if _, err := a.m.Revisar(ctx, a.revisor(), a.foto, pedido); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("versão velha = %v", err)
	}
	b := novoAmbiente(t, 1)
	pedido.VersaoPermissoes = 2
	if _, err := a.m.Revisar(ctx, b.revisor(), a.foto, pedido); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("outro escritório revisou: %v", err)
	}
	if _, err := a.m.Revisar(ctx, a.equipe(), a.foto, pedido); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("atendente revisou: %v", err)
	}
	if depois := contar(); depois != antes {
		t.Fatalf("recusas gravaram revisão: %d -> %d", antes, depois)
	}
	p, err := a.m.ListarRevisao(ctx, a.revisor(), a.foto, "revisados", "", 50)
	if err != nil || len(p.Itens) != 2 || p.VersaoPermissoes != 2 {
		t.Fatalf("revisados = %+v (%v)", p, err)
	}
	if u := p.Itens[0].UltimaRevisao; p.Itens[0].IDExterno != "t007" || u == nil || u.Decisao != DecisaoManterRestrito || !p.Itens[0].ARevisar {
		t.Fatalf("última revisão do t007 = %+v", p.Itens[0])
	}
	if _, err := a.m.ListarRevisao(ctx, b.revisor(), a.foto, "todos", "", 50); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("outro escritório listou: %v", err)
	}
}
