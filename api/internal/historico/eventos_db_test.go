package historico

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func eventosDe(t *testing.T, m *Modulo, e permEscritorio, idExterno string) []EventoPermissao {
	t.Helper()
	p, err := m.ListarEventos(t.Context(), e.adm, e.foto, idExterno, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	return p.Itens
}

func retrato(t *testing.T, b json.RawMessage) map[string]any {
	t.Helper()
	var r map[string]any
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("retrato %s: %v", b, err)
	}
	return r
}

// Validar em lote grava um evento por registro, com o antes nulo (não havia linha) e o depois no formato do contrato;
// repetir o lote sem mudar o retrato não grava evento novo.
func TestEventosValidarEmLoteUmPorRegistro(t *testing.T) {
	pool := testebanco.Pool(t)
	a := permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	lote := LotePermissoes{IDsExternos: []string{"r2", "r1", "zz"}, Area: &DimensaoPermissao{Estado: Identificada,
		Areas: []string{"juridico"}}, Direcao: &DimensaoPermissao{Estado: LiberadaAdmin}}
	if _, err := m.ValidarPermissoes(t.Context(), a.adm, a.foto, lote); err != nil {
		t.Fatal(err)
	}
	ev := eventosDe(t, m, a, "")
	if len(ev) != 2 {
		t.Fatalf("eventos = %d, quero 2: %+v", len(ev), ev)
	}
	for _, e := range ev {
		conferirEventoDoLote(t, e, a)
	}
	lote.VersaoPermissoes = 1
	if _, err := m.ValidarPermissoes(t.Context(), a.adm, a.foto, lote); err != nil {
		t.Fatal(err)
	}
	if n := len(eventosDe(t, m, a, "")); n != 2 {
		t.Fatalf("lote repetido sem mudança gravou evento: %d", n)
	}
	m.fontes.NomesDeUsuarios = func(_ context.Context, _ pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		return map[pgtype.UUID]string{ids[0]: "Admin Sintético"}, nil
	}
	for _, e := range eventosDe(t, m, a, "") {
		if e.PorNome == nil || *e.PorNome != "Admin Sintético" {
			t.Fatalf("porNome = %v, quero o nome de quem validou", e.PorNome)
		}
	}
}

// conferirEventoDoLote: antes nulo, depois com a área identificada (com o valor), a direção liberada (sem o valor) e o
// resto não identificado.
func conferirEventoDoLote(t *testing.T, e EventoPermissao, a permEscritorio) {
	t.Helper()
	if e.Origem != "validacao_lote" || e.Antes != nil || e.VersaoPermissoes != 1 || e.Por != a.adm.UsuarioID.String() || e.PorNome != nil {
		t.Errorf("evento %+v", e)
	}
	d := retrato(t, e.Depois)
	area, _ := d["area"].(map[string]any)
	direcao, _ := d["direcao"].(map[string]any)
	espaco, _ := d["espaco"].(map[string]any)
	areas, _ := area["areas"].([]any)
	_, comValor := direcao["restritaDirecao"]
	if d["aRevisar"] != false || area["estado"] != Identificada || len(areas) != 1 || espaco["estado"] != NaoIdentificada ||
		direcao["estado"] != LiberadaAdmin || comValor {
		t.Errorf("depois de %s = %s", e.IDExterno, e.Depois)
	}
}

// liberar e depois manter_restrito gravam dois eventos, do mais novo ao mais antigo, com o a_revisar trocando.
func TestEventosLiberarDepoisManterRestrito(t *testing.T) {
	pool := testebanco.Pool(t)
	a := permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	ctx := t.Context()
	if _, err := m.Revisar(ctx, a.adm, a.foto, PedidoRevisao{IDsExternos: []string{"r1"}, Decisao: DecisaoLiberar,
		Motivo: "conferido pelo admin"}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Revisar(ctx, a.adm, a.foto, PedidoRevisao{IDsExternos: []string{"r1"}, Decisao: DecisaoManterRestrito,
		Motivo: "ainda suspeito", VersaoPermissoes: 1}); err != nil {
		t.Fatal(err)
	}
	ev := eventosDe(t, m, a, "r1")
	if len(ev) != 2 || ev[0].Origem != "revisao_manter_restrito" || ev[1].Origem != "revisao_liberar" ||
		ev[0].VersaoPermissoes != 2 || ev[1].VersaoPermissoes != 1 {
		t.Fatalf("eventos = %+v", ev)
	}
	if ev[1].Antes != nil || retrato(t, ev[1].Depois)["aRevisar"] != false ||
		retrato(t, ev[0].Antes)["aRevisar"] != false || retrato(t, ev[0].Depois)["aRevisar"] != true {
		t.Errorf("retratos: liberar %s -> %s; manter %s -> %s", ev[1].Antes, ev[1].Depois, ev[0].Antes, ev[0].Depois)
	}
	if b, _ := json.Marshal(ev); strings.Contains(string(b), "conferido") || strings.Contains(string(b), "suspeito") {
		t.Errorf("o motivo da revisão foi para o evento: %s", b)
	}
}

// recusarEventos faz o banco recusar o evento só deste escritório, como se a gravação do evento falhasse.
func recusarEventos(t *testing.T, pool *pgxpool.Pool, e permEscritorio) {
	t.Helper()
	nome := "teste_recusa_evento_" + e.adm.TenantID.String()[:8] + e.adm.TenantID.String()[24:]
	if _, err := pool.Exec(t.Context(), `CREATE TRIGGER `+nome+` BEFORE INSERT ON eventos_permissoes_historicas
		FOR EACH ROW WHEN (NEW.tenant_id = '`+e.adm.TenantID.String()+`') EXECUTE FUNCTION recusar_alteracao_historica()`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DROP TRIGGER `+nome+` ON eventos_permissoes_historicas`); err != nil {
			t.Error(err)
		}
	})
}

// Falhou o evento, falha a mudança: nem a permissão, nem a versão, nem a decisão da revisão ficam gravadas.
func TestEventosFalhaDesfazAMudanca(t *testing.T) {
	pool := testebanco.Pool(t)
	a := permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	ctx := t.Context()
	recusarEventos(t, pool, a)
	_, err := m.ValidarPermissoes(ctx, a.adm, a.foto, LotePermissoes{IDsExternos: []string{"r1"},
		Area: &DimensaoPermissao{Estado: LiberadaAdmin}})
	if err == nil {
		t.Fatal("validar com o evento recusado passou")
	}
	_, err = m.Revisar(ctx, a.adm, a.foto, PedidoRevisao{IDsExternos: []string{"r2"}, Decisao: DecisaoLiberar,
		Motivo: "conferido pelo admin"})
	if err == nil {
		t.Fatal("revisar com o evento recusado passou")
	}
	var perms, revisoes, versoes int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM permissoes_registros_historicos WHERE tenant_id = $1),
		(SELECT count(*) FROM revisoes_registros_historicos WHERE tenant_id = $1),
		(SELECT count(*) FROM versoes_permissoes_historicas WHERE tenant_id = $1)`, a.adm.TenantID).Scan(&perms, &revisoes, &versoes); err != nil {
		t.Fatal(err)
	}
	if perms != 0 || revisoes != 0 || versoes != 0 {
		t.Fatalf("sobrou mudança: %d permissões, %d revisões, %d versões", perms, revisoes, versoes)
	}
}

// paginasDeEventos lê todas as páginas de tamanho n e devolve os ids na ordem.
func paginasDeEventos(t *testing.T, m *Modulo, a permEscritorio, n int) []string {
	t.Helper()
	var vistos []string
	cursor := ""
	for range 10 {
		p, err := m.ListarEventos(t.Context(), a.adm, a.foto, "", cursor, n)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range p.Itens {
			vistos = append(vistos, e.ID)
		}
		if cursor = p.ProximoCursor; cursor == "" {
			break
		}
	}
	return vistos
}

// Só admin do escritório; página a página do mais novo ao mais antigo; cursor de outro filtro é recusado; a tabela
// recusa UPDATE e DELETE.
func TestEventosPaginaIsolamentoEImutavel(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := permDeTesteEscritorio(t, pool), permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	ctx := t.Context()
	if _, err := m.ValidarPermissoes(ctx, a.adm, a.foto, LotePermissoes{IDsExternos: []string{"r1", "r2", "r3"},
		Cliente: &DimensaoPermissao{Estado: LiberadaAdmin}}); err != nil {
		t.Fatal(err)
	}
	todos := eventosDe(t, m, a, "")
	vistos := paginasDeEventos(t, m, a, 2)
	if len(vistos) != 3 || vistos[0] != todos[0].ID || vistos[2] != todos[2].ID || todos[0].ID <= todos[2].ID {
		t.Fatalf("páginas %v, todos %+v", vistos, todos)
	}
	p, _ := m.ListarEventos(ctx, a.adm, a.foto, "", "", 1)
	if _, err := m.ListarEventos(ctx, a.adm, a.foto, "r1", p.ProximoCursor, 1); !errors.Is(err, ErrCursorInvalido) {
		t.Errorf("cursor de outro filtro = %v", err)
	}
	if _, err := m.ListarEventos(ctx, a.at, a.foto, "", "", 10); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("atendente = %v", err)
	}
	if _, err := m.ListarEventos(ctx, b.adm, a.foto, "", "", 10); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("outro escritório = %v", err)
	}
	if n := len(eventosDe(t, m, b, "")); n != 0 {
		t.Errorf("escritório B vê %d eventos", n)
	}
	for _, sql := range []string{`UPDATE eventos_permissoes_historicas SET origem = 'revisao_liberar' WHERE tenant_id = $1`,
		`DELETE FROM eventos_permissoes_historicas WHERE tenant_id = $1`} {
		if _, err := pool.Exec(ctx, sql, a.adm.TenantID); err == nil {
			t.Errorf("%s passou", sql)
		}
	}
}

// adminComUsuario é o admin do ambiente da consulta com um usuário gravado: o evento de permissão exige o autor e
// validada_por tem FK para usuarios.
func adminComUsuario(t *testing.T, a *ambienteConsulta) sessao.Identidade {
	t.Helper()
	adm := a.admin()
	if err := a.pool.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Pessoa', 'admin', 'h') RETURNING id`, a.tenant).Scan(&adm.UsuarioID); err != nil {
		t.Fatal(err)
	}
	return adm
}

// O evento do lote leva a versão nova que o lote subiu, não a primeira (QA da Fase 2 complementar: gravar sempre 1
// passava no teste anterior).
func TestEventosDoLoteLevamAVersaoNova(t *testing.T) {
	pool := testebanco.Pool(t)
	a := permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	lote := LotePermissoes{IDsExternos: []string{"r1"}, Area: &DimensaoPermissao{Estado: Identificada,
		Areas: []string{"juridico"}}}
	res, err := m.ValidarPermissoes(t.Context(), a.adm, a.foto, lote)
	if err != nil {
		t.Fatal(err)
	}
	lote.VersaoPermissoes = res.VersaoPermissoes
	lote.Area = &DimensaoPermissao{Estado: Identificada, Areas: []string{"comercial"}}
	if res, err = m.ValidarPermissoes(t.Context(), a.adm, a.foto, lote); err != nil {
		t.Fatal(err)
	}
	ev := eventosDe(t, m, a, "r1")
	if res.VersaoPermissoes < 2 || len(ev) != 2 || ev[0].VersaoPermissoes != res.VersaoPermissoes {
		t.Fatalf("versão do lote %d, eventos %+v", res.VersaoPermissoes, ev)
	}
}
