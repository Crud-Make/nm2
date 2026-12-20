package historico

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// permEscritorio é um tenant com um admin, um atendente e uma fotografia com os registros "r1", "r2" e "r3".
type permEscritorio struct {
	adm, at sessao.Identidade
	foto    pgtype.UUID
}

func permDeTesteEscritorio(t *testing.T, pool *pgxpool.Pool) permEscritorio {
	t.Helper()
	ctx := t.Context()
	var e permEscritorio
	um := func(dst *pgtype.UUID, sql string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(dst); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	const usuario = `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Pessoa', $2, 'h') RETURNING id`
	um(&e.adm.TenantID, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`)
	e.at.TenantID, e.adm.Papel, e.at.Papel = e.adm.TenantID, sessao.Admin, sessao.Atendente
	um(&e.adm.UsuarioID, usuario, e.adm.TenantID, "admin")
	um(&e.at.UsuarioID, usuario, e.adm.TenantID, "atendente")
	um(&e.foto, `INSERT INTO fotografias_historicas (tenant_id, fonte, entidade, nome_arquivo, md5, sha256, tamanho_bytes,
		linhas, ids_distintos, caminho_original) VALUES ($1, 'clickup', 'tarefa', 'sintetico.jsonl', md5('x'),
		encode(sha256(uuidv7()::text::bytea), 'hex'), 10, 3, 3, 'c') RETURNING id`, e.adm.TenantID)
	for i, r := range [][3]any{{"r1", "Petição", "aberta"}, {"r2", nil, semValorNaOrigem}, {"r3", "Recurso", "feito"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha,
			dados, hash_linha_original, hash_linha, titulo, status_historico, lista) VALUES ($1, $2, $3, $4, '{}',
			repeat('a', 64), repeat('b', 64), $5, $6, 'Prazos')`, e.adm.TenantID, e.foto, r[0], i+1, r[1], r[2]); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func permDeTesteModulo(pool *pgxpool.Pool, aud *[]Auditoria) *Modulo {
	f := Fontes{
		EspacosVisiveis:  func(context.Context, sessao.Identidade) ([]pgtype.UUID, error) { return nil, nil },
		ClientesTravados: func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return nil, nil },
		SituacaoNaImportacao: func(context.Context, pgtype.UUID, []string) (map[string]SituacaoImportacao, error) {
			return map[string]SituacaoImportacao{"r1": {NoMapa: true, TarefaExiste: true, Titulo: "Petição", Status: "aberta", Lista: "Prazos"},
				"r3": {NoMapa: true, TarefaExiste: true, Titulo: "Recurso novo", Status: "feito", Lista: "Prazos"},
				"n9": {NoMapa: true, TarefaExiste: true}}, nil
		},
		TarefasNoAcervo: func(context.Context, pgtype.UUID) (map[string]SituacaoAcervo, error) {
			return map[string]SituacaoAcervo{"r1": {Ativo: true}, "r3": {Ativo: true}}, nil
		},
	}
	return New(pool, nil, "", f, nil, func(_ context.Context, _ sessao.Identidade, a Auditoria) { *aud = append(*aud, a) })
}

// Validar em lote sobe a versão uma vez; repetir com a versão velha é 409 e não muda nada; o outro escritório não
// valida a fotografia do A nem tem a versão mexida.
func TestValidarPermissoesSobeVersaoERecusaVersaoVelha(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a, b := permDeTesteEscritorio(t, pool), permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	lib := func() *DimensaoPermissao { return &DimensaoPermissao{Estado: LiberadaAdmin} }
	lote := LotePermissoes{IDsExternos: []string{"r1", "zz"}, Espaco: lib(), Area: lib(), Cliente: lib(), Direcao: lib()}
	res, err := m.ValidarPermissoes(ctx, a.adm, a.foto, lote)
	if err != nil || res.Atualizados != 1 || res.VersaoPermissoes != 1 {
		t.Fatalf("lote = %+v (%v)", res, err)
	}
	lote.Espaco = &DimensaoPermissao{Estado: NaoIdentificada}
	if _, err := m.ValidarPermissoes(ctx, a.adm, a.foto, lote); !errors.Is(err, ErrPermissoesMudaram) {
		t.Fatalf("versão velha = %v", err)
	}
	if _, err := m.ValidarPermissoes(ctx, b.adm, a.foto, LotePermissoes{IDsExternos: []string{"r1"}, Area: lib()}); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("B validou a fotografia do A: %v", err)
	}
	if _, err := m.ValidarPermissoes(ctx, a.at, a.foto, LotePermissoes{IDsExternos: []string{"r1"}, VersaoPermissoes: 1, Area: lib()}); !errors.Is(err, ErrNaoEncontrado) {
		t.Fatalf("atendente validou: %v", err)
	}
	var fora pgtype.UUID
	fora.Valid = true
	alheio := LotePermissoes{IDsExternos: []string{"r1"}, VersaoPermissoes: 1, Espaco: &DimensaoPermissao{Estado: Identificada, EspacoID: fora}}
	var inval ErrPedidoInvalido
	if _, err := m.ValidarPermissoes(ctx, a.adm, a.foto, alheio); !errors.As(err, &inval) {
		t.Fatalf("espaço de fora do escritório aceito: %v", err)
	}
	conferirListagensDepoisDoLote(t, m, a, b)
}

// conferirListagensDepoisDoLote: a versão velha não mexeu em nada, a paginação dos restritos anda por ID e o B fica
// com a própria versão.
func conferirListagensDepoisDoLote(t *testing.T, m *Modulo, a, b permEscritorio) {
	t.Helper()
	ctx := t.Context()
	pg, err := m.ListarPermissoes(ctx, a.adm, a.foto, "liberado", "", 50)
	if err != nil || pg.VersaoPermissoes != 1 || len(pg.Itens) != 1 || !pg.Itens[0].VisivelAEquipe || pg.Itens[0].ValidadaPor == nil {
		t.Fatalf("liberados = %+v (%v); a versão velha mexeu no espaço?", pg, err)
	}
	if pb, err := m.ListarPermissoes(ctx, b.adm, b.foto, "", "", 50); err != nil || pb.VersaoPermissoes != 0 || len(pb.Itens) != 3 {
		t.Fatalf("B = %+v (%v): a versão do B subiu com a do A?", pb, err)
	}
	conferirRestritosPaginados(t, m, a)
}

func conferirRestritosPaginados(t *testing.T, m *Modulo, a permEscritorio) {
	t.Helper()
	ctx := t.Context()
	p1, err := m.ListarPermissoes(ctx, a.adm, a.foto, "restrito", "", 1)
	if err != nil || len(p1.Itens) != 1 || p1.Itens[0].IDExterno != "r2" || p1.ProximoCursor == "" {
		t.Fatalf("restritos p1 = %+v (%v)", p1, err)
	}
	p2, err := m.ListarPermissoes(ctx, a.adm, a.foto, "restrito", p1.ProximoCursor, 1)
	if err != nil || len(p2.Itens) != 1 || p2.Itens[0].IDExterno != "r3" || p2.ProximoCursor != "" || p2.Itens[0].VisivelAEquipe {
		t.Fatalf("restritos p2 = %+v (%v)", p2, err)
	}
}

// A reconciliação dá as quatro categorias, com "sem causa registrada", e não muda nenhuma tabela.
func TestReconciliarQuatroCategoriasSemMudarNada(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a := permDeTesteEscritorio(t, pool)
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	contar := func() string {
		var s string
		if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM registros_historicos_clickup) || '/' ||
			(SELECT count(*) FROM permissoes_registros_historicos) || '/' || (SELECT count(*) FROM fotografias_historicas) || '/' ||
			(SELECT count(*) FROM versoes_permissoes_historicas)`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	antes := contar()
	rec, err := m.Reconciliar(ctx, a.adm, a.foto, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	quero := map[string]string{"r1": EmTodos, "r2": SoHistorico, "r3": MetadadoDivergente, "n9": ForaDoHistorico}
	for _, it := range rec.Itens {
		if quero[it.IDExterno] != it.Categoria || (it.Categoria != EmTodos && it.Causa != semCausa) {
			t.Errorf("%s = %s (%q)", it.IDExterno, it.Categoria, it.Causa)
		}
	}
	if len(rec.Itens) != 4 || rec.Assinatura == "" || rec.Resumo[MetadadoDivergente] != 1 {
		t.Fatalf("reconciliação = %+v", rec)
	}
	if depois := contar(); depois != antes {
		t.Errorf("tabelas mudaram: %s -> %s", antes, depois)
	}
	if _, err := m.Reconciliar(ctx, a.at, a.foto, "", "", 50); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("atendente reconciliou: %v", err)
	}
}

// O PUT recusa cliente que não está entre os válidos do escritório e espaço que o admin não vê; fonte não ligada recusa
// também (falha fechada), nunca pula a conferência. Cliente válido passa.
func TestValidarPermissoesRecusaReferenciaInvalida(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a := permDeTesteEscritorio(t, pool)
	var valido, fora pgtype.UUID
	if err := pool.QueryRow(ctx, `SELECT uuidv7(), uuidv7()`).Scan(&valido, &fora); err != nil {
		t.Fatal(err)
	}
	var aud []Auditoria
	m := permDeTesteModulo(pool, &aud)
	m.fontes.ClientesValidos = func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return []pgtype.UUID{valido}, nil }
	cliente := func(id pgtype.UUID) LotePermissoes {
		return LotePermissoes{IDsExternos: []string{"r1"}, Cliente: &DimensaoPermissao{Estado: Identificada, ClienteID: id}}
	}
	var inval ErrPedidoInvalido
	if _, err := m.ValidarPermissoes(ctx, a.adm, a.foto, cliente(fora)); !errors.As(err, &inval) || inval.Motivo != "cliente não encontrado" {
		t.Fatalf("cliente de fora = %v", err)
	}
	if res, err := m.ValidarPermissoes(ctx, a.adm, a.foto, cliente(valido)); err != nil || res.Atualizados != 1 {
		t.Fatalf("cliente válido = %+v (%v)", res, err)
	}
	sem := New(pool, nil, "", Fontes{}, nil, nil)
	espaco := LotePermissoes{IDsExternos: []string{"r1"}, VersaoPermissoes: 1, Espaco: &DimensaoPermissao{Estado: Identificada, EspacoID: valido}}
	for nome, l := range map[string]LotePermissoes{"cliente": cliente(valido), "espaço": espaco} {
		if _, err := sem.ValidarPermissoes(ctx, a.adm, a.foto, l); !errors.Is(err, errFonteAusente) {
			t.Errorf("%s com fonte nil = %v, quero recusa", nome, err)
		}
	}
	if pg, err := m.ListarPermissoes(ctx, a.adm, a.foto, "", "", 50); err != nil || pg.VersaoPermissoes != 1 {
		t.Fatalf("as recusas mexeram na versão: %+v (%v)", pg, err)
	}
}
