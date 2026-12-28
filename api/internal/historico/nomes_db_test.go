package historico

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// nomesFalsos devolve só os ids que estão no mapa (o que não está faz o papel de outro tenant ou excluído) e conta
// as chamadas, para provar uma leitura por página.
func nomesFalsos(conhecidos map[pgtype.UUID]string, chamadas *int, falha error) fonteDeNomes {
	return func(_ context.Context, _ pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		*chamadas++
		if falha != nil {
			return nil, falha
		}
		out := map[pgtype.UUID]string{}
		for _, id := range ids {
			if n, ok := conhecidos[id]; ok {
				out[id] = n
			}
		}
		return out, nil
	}
}

func uuidNovo(t *testing.T, a *ambienteConsulta) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := a.pool.QueryRow(t.Context(), `SELECT uuidv7()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func usuarioNoTenant(t *testing.T, a *ambienteConsulta, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', $2, 'admin', 'h') RETURNING id`, a.tenant, nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func permissoesPorID(t *testing.T, a *ambienteConsulta) map[string]PermissaoRegistro {
	t.Helper()
	p, err := a.m.ListarPermissoes(t.Context(), a.admin(), a.foto, "", "", 100)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]PermissaoRegistro{}
	for _, it := range p.Itens {
		out[it.IDExterno] = it
	}
	return out
}

func nomeLido(p *string) string {
	if p == nil {
		return "<nulo>"
	}
	return *p
}

// Permissões: nome do espaço e do cliente só com a dimensão identificada; o que a fonte não devolve (outro
// escritório, excluído, lixeira) sai nulo, nunca o id; cliente travado marcado; uma leitura por fonte por página.
func TestPermissoesTrazemNomesEClienteTravado(t *testing.T) {
	a := novoAmbiente(t, 10)
	ana, sumido := usuarioNoTenant(t, a, "Ana Souza"), usuarioNoTenant(t, a, "Sumido")
	if _, err := a.pool.Exec(t.Context(), `UPDATE permissoes_registros_historicos SET validada_por = CASE id_externo
		WHEN 't001' THEN $2::uuid WHEN 't005' THEN $3::uuid END, validada_em = now()
		WHERE tenant_id = $1 AND id_externo IN ('t001', 't005')`, a.tenant, ana, sumido); err != nil {
		t.Fatal(err)
	}
	var nu, ne, nc int
	f := a.fontes()
	f.NomesDeUsuarios = nomesFalsos(map[pgtype.UUID]string{ana: "Ana Souza"}, &nu, nil)
	f.NomesDeEspacos = nomesFalsos(map[pgtype.UUID]string{a.e1: "Jurídico"}, &ne, nil)
	f.NomesDeClientes = nomesFalsos(map[pgtype.UUID]string{a.c1: "Cliente Um"}, &nc, nil) // c2 "excluído"
	a.m.fontes = f
	p := permissoesPorID(t, a)
	if nu != 1 || ne != 1 || nc != 1 {
		t.Fatalf("leituras por página: usuarios=%d espacos=%d clientes=%d, quero 1 cada", nu, ne, nc)
	}
	casos := []struct {
		id, validadaPorNome, espaco, cliente string
		travado                              bool
	}{
		{"t001", "Ana Souza", "Jurídico", "<nulo>", false},
		{"t002", "<nulo>", "<nulo>", "<nulo>", false}, // e2 identificado, mas a fonte não o devolve
		{"t004", "<nulo>", "<nulo>", "<nulo>", false}, // dimensões não identificadas: sem nome
		{"t005", "<nulo>", "<nulo>", "Cliente Um", true},
		{"t009", "<nulo>", "<nulo>", "<nulo>", false},
	}
	for _, c := range casos {
		it := p[c.id]
		if nomeLido(it.ValidadaPorNome) != c.validadaPorNome || nomeLido(it.EspacoNome) != c.espaco ||
			nomeLido(it.ClienteNome) != c.cliente || it.ClienteTravado != c.travado {
			t.Errorf("%s: validadaPorNome=%s espacoNome=%s clienteNome=%s travado=%v", c.id, nomeLido(it.ValidadaPorNome),
				nomeLido(it.EspacoNome), nomeLido(it.ClienteNome), it.ClienteTravado)
		}
	}
	if p["t005"].ValidadaPor == nil {
		t.Error("t005: o id de quem validou some junto com o nome")
	}
}

// Nome é só exibição: fonte com erro ou nil deixa os nomes nulos e a listagem segue igual; a trava falha fechada.
func TestPermissoesSemFonteDeNomeSeguem(t *testing.T) {
	a := novoAmbiente(t, 10)
	antes := permissoesPorID(t, a) // fontes de nome nil
	var n int
	f := a.fontes()
	falha := errors.New("fora do ar")
	f.NomesDeUsuarios, f.NomesDeEspacos, f.NomesDeClientes = nomesFalsos(nil, &n, falha), nomesFalsos(nil, &n, falha),
		nomesFalsos(nil, &n, falha)
	a.m.fontes = f
	depois := permissoesPorID(t, a)
	for id, it := range depois {
		if it.EspacoNome != nil || it.ClienteNome != nil || it.ValidadaPorNome != nil {
			t.Errorf("%s: nome com a fonte fora do ar", id)
		}
		if it.VisivelAEquipe != antes[id].VisivelAEquipe || it.ClienteTravado != antes[id].ClienteTravado {
			t.Errorf("%s: a falha do nome mudou a permissão", id)
		}
	}
	if !depois["t005"].ClienteTravado {
		t.Error("t005: cliente travado não marcado")
	}
	f.ClientesTravados = func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return nil, falha }
	a.m.fontes = f
	if _, err := a.m.ListarPermissoes(t.Context(), a.admin(), a.foto, "", "", 100); err == nil {
		t.Fatal("trava ilegível e a listagem seguiu")
	}
}

// Revisão e fotografias: porNome, carregadaPorNome e validadaPorNome; usuário que a fonte não devolve sai nulo.
func TestRevisaoEFotografiasTrazemNomes(t *testing.T) {
	a := novoAmbiente(t, 10)
	ctx := t.Context()
	rita, outro := usuarioNoTenant(t, a, "Rita Lima"), uuidNovo(t, a)
	rev := a.admin()
	rev.UsuarioID = rita
	if _, err := a.m.Revisar(ctx, rev, a.foto, PedidoRevisao{IDsExternos: []string{"t007"}, Decisao: DecisaoLiberar,
		Motivo: "conferido"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.pool.Exec(ctx, `UPDATE fotografias_historicas SET carregada_por = $2 WHERE tenant_id = $1 AND id = $3`,
		a.tenant, rita, a.foto); err != nil {
		t.Fatal(err)
	}
	var n int
	f := a.fontes()
	f.NomesDeUsuarios = nomesFalsos(map[pgtype.UUID]string{rita: "Rita Lima", outro: "De outro escritório"}, &n, nil)
	a.m.fontes = f
	pr, err := a.m.ListarRevisao(ctx, a.admin(), a.foto, "revisados", "", 100)
	if err != nil || len(pr.Itens) != 1 || pr.Itens[0].UltimaRevisao == nil || nomeLido(pr.Itens[0].UltimaRevisao.PorNome) != "Rita Lima" {
		t.Fatalf("revisão = %+v (%v)", pr, err)
	}
	conferirFotografiasComNomes(t, a, &n)
}

func conferirFotografiasComNomes(t *testing.T, a *ambienteConsulta, n *int) {
	t.Helper()
	ctx := t.Context()
	fotos, err := a.m.ListarFotografias(ctx, a.tenant)
	if err != nil || len(fotos) != 1 || nomeLido(fotos[0].CarregadaPorNome) != "Rita Lima" || fotos[0].ValidadaPorNome != nil {
		t.Fatalf("fotografias = %+v (%v)", fotos, err)
	}
	if *n != 2 {
		t.Fatalf("leituras de nome = %d, quero 1 por página", *n)
	}
	rel, err := a.m.VerFotografia(ctx, a.tenant, a.foto)
	if err != nil || nomeLido(rel.Fotografia.CarregadaPorNome) != "Rita Lima" {
		t.Fatalf("ver fotografia = %+v (%v)", rel.Fotografia, err)
	}
	a.m.fontes.NomesDeUsuarios = nil
	if fotos, err := a.m.ListarFotografias(ctx, a.tenant); err != nil || fotos[0].CarregadaPorNome != nil {
		t.Fatalf("sem fonte: %+v (%v)", fotos, err)
	}
}
