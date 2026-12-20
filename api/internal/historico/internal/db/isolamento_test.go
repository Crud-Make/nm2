package db

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Monta um tenant com uma fotografia de dois registros (abc com responsáveis '{}', def com nulo) e a permissão padrão.
func fotografiaDeTeste(t *testing.T, pool *pgxpool.Pool, sha string) (pgtype.UUID, pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	q := New(pool)
	var tenant pgtype.UUID
	if err := pool.QueryRow(ctx, "INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id").Scan(&tenant); err != nil {
		t.Fatal(err)
	}
	f, err := q.CriarFotografia(ctx, CriarFotografiaParams{TenantID: tenant, Fonte: "clickup", Entidade: "tarefa",
		NomeArquivo: "base.jsonl", Md5: strings.Repeat("a", 32), Sha256: sha, TamanhoBytes: 10, Linhas: 2,
		IdsDistintos: 2, Inventario: []byte("{}")})
	if err != nil {
		t.Fatal(err)
	}
	var regs []InserirRegistrosHistoricosParams
	var perms []InserirPermissoesHistoricasParams
	for i, id := range []string{"abc", "def"} {
		r := InserirRegistrosHistoricosParams{TenantID: tenant, FotografiaID: f.ID, IDExterno: id, Linha: int32(i + 1),
			Dados: []byte("{}"), HmacLinhaOriginal: strings.Repeat("b", 64), ChaveHmacVersao: 1, HashLinha: strings.Repeat("c", 64),
			CamposSanitizados: []string{}, CamposAusentes: []string{}, Espaco: pgtype.Text{String: "Jurídico", Valid: true}}
		if id == "abc" {
			r.Responsaveis = []string{}
		}
		regs = append(regs, r)
		perms = append(perms, InserirPermissoesHistoricasParams{TenantID: tenant, FotografiaID: f.ID, IDExterno: id,
			EspacoEstado: "nao_identificada", AreaEstado: "nao_identificada", ClienteEstado: "nao_identificada",
			DirecaoEstado: "nao_identificada", Areas: []string{}})
	}
	if _, err := q.InserirRegistrosHistoricos(ctx, regs); err != nil {
		t.Fatal(err)
	}
	if _, err := q.InserirPermissoesHistoricas(ctx, perms); err != nil {
		t.Fatal(err)
	}
	return tenant, f.ID
}

func contar(t *testing.T, q *Queries, p ContarRegistrosHistoricosParams) int64 {
	t.Helper()
	r, err := q.ContarRegistrosHistoricos(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != r.Linhas {
		t.Fatalf("total %d ≠ linhas %d", r.Total, r.Linhas)
	}
	return r.Total
}

// O tenant A nunca lê a fotografia do B, nem como admin; quem não é admin só vê depois da validação, e cliente
// travado volta a restringir.
func TestConsultaHistorica_IsolamentoEPermissao(t *testing.T) {
	pool := testebanco.Pool(t)
	q := New(pool)
	ctx := t.Context()
	a, fotoA := fotografiaDeTeste(t, pool, novoSha(t, pool))
	b, fotoB := fotografiaDeTeste(t, pool, novoSha(t, pool))

	admin := ContarRegistrosHistoricosParams{TenantID: a, FotografiaID: fotoA, EhAdmin: true}
	if n := contar(t, q, admin); n != 2 {
		t.Fatalf("admin do A na própria fotografia: %d", n)
	}
	admin.FotografiaID = fotoB
	if n := contar(t, q, admin); n != 0 {
		t.Fatalf("admin do A leu %d registros da fotografia do B", n)
	}
	pessoa := ContarRegistrosHistoricosParams{TenantID: a, FotografiaID: fotoA}
	if n := contar(t, q, pessoa); n != 0 {
		t.Fatalf("não identificada apareceu para quem não é admin: %d", n)
	}

	var cliente pgtype.UUID
	if err := pool.QueryRow(ctx, "INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id", a).
		Scan(&cliente); err != nil {
		t.Fatal(err)
	}
	lote := ValidarPermissoesEmLoteParams{TenantID: b, FotografiaID: fotoA, Ids: []string{"abc", "def"},
		MexeEspaco: true, EspacoEstado: "liberada_admin", MexeArea: true, AreaEstado: "liberada_admin", Areas: []string{},
		MexeCliente: true, ClienteEstado: "identificada", ClienteID: cliente, MexeDirecao: true, DirecaoEstado: "liberada_admin"}
	if n, err := q.ValidarPermissoesEmLote(ctx, lote); err != nil || n != 0 {
		t.Fatalf("outro tenant validou %d permissões da fotografia do A (%v)", n, err)
	}
	lote.TenantID, lote.UsuarioID, lote.Versao = a, novoUsuario(t, pool, a), 1
	if n, err := q.ValidarPermissoesEmLote(ctx, lote); err != nil || n != 2 {
		t.Fatalf("validar em lote: %d (%v)", n, err)
	}
	if n := contar(t, q, pessoa); n != 0 {
		t.Fatalf("cliente fora de clientes_validos apareceu: %d", n)
	}
	pessoa.ClientesValidos = []pgtype.UUID{cliente}
	if n := contar(t, q, pessoa); n != 2 {
		t.Fatalf("depois de liberar: %d", n)
	}
	pessoa.ClientesTravados = []pgtype.UUID{cliente}
	if n := contar(t, q, pessoa); n != 0 {
		t.Fatalf("cliente travado continuou visível: %d", n)
	}
	conferirAgruparEListar(t, q, a, fotoA)
}

func conferirAgruparEListar(t *testing.T, q *Queries, tenant, foto pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	grupos, err := q.AgruparRegistrosHistoricos(ctx, AgruparRegistrosHistoricosParams{TenantID: tenant,
		FotografiaID: foto, EhAdmin: true, Dimensao: "responsavel"})
	if err != nil || len(grupos) != 2 || grupos[0].Tipo != "lista_vazia" || grupos[1].Tipo != "nulo" {
		t.Fatalf("agrupar por responsável (lista vazia ≠ nulo): %+v (%v)", grupos, err)
	}
	listar := ListarRegistrosHistoricosParams{TenantID: tenant, FotografiaID: foto, EhAdmin: true, Ordenar: "linha",
		Limite: 1}
	for _, esperado := range []string{"abc", "def"} {
		pagina, err := q.ListarRegistrosHistoricos(ctx, listar)
		if err != nil || len(pagina) != 1 || pagina[0].IDExterno != esperado {
			t.Fatalf("página de %s: %+v (%v)", esperado, pagina, err)
		}
		listar.UltimaChave, listar.UltimaLinha = pagina[0].Chave, pagina[0].Linha
	}
	valores, err := q.ValoresDosFiltrosHistoricos(ctx, ValoresDosFiltrosHistoricosParams{TenantID: tenant,
		FotografiaID: foto, EhAdmin: true})
	if err != nil || len(valores) != 1 || valores[0].Dimensao != "espaco" || valores[0].Total != 2 {
		t.Fatalf("valores dos filtros: %+v (%v)", valores, err)
	}
}

// A versão só sobe a partir da esperada; a referência só vai para fotografia validada.
func TestVersaoEReferencia(t *testing.T) {
	pool := testebanco.Pool(t)
	q := New(pool)
	ctx := t.Context()
	a, foto := fotografiaDeTeste(t, pool, novoSha(t, pool))

	conferirVersao(t, q, a)

	ref := TornarReferenciaParams{TenantID: a, ID: foto, Fonte: "clickup", Entidade: "tarefa"}
	if n, err := q.TornarReferencia(ctx, ref); err != nil || n != 0 {
		t.Fatalf("referência sem validar: %d (%v)", n, err)
	}
	if _, err := q.DecidirFotografia(ctx, DecidirFotografiaParams{TenantID: a, ID: foto, Estado: "validada"}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.TornarReferencia(ctx, ref); err != nil || n != 1 {
		t.Fatalf("tornar referência: %d (%v)", n, err)
	}
	f, err := q.FotografiaReferencia(ctx, FotografiaReferenciaParams{TenantID: a, Fonte: "clickup", Entidade: "tarefa"})
	if err != nil || f.ID != foto {
		t.Fatalf("referência: %v (%v)", f.ID, err)
	}
}

// novoSha devolve um sha256 aleatório (o banco de teste é compartilhado entre execuções).
func novoSha(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var sha string
	if err := pool.QueryRow(t.Context(), "SELECT encode(sha256(uuidv7()::text::bytea), 'hex')").Scan(&sha); err != nil {
		t.Fatal(err)
	}
	return sha
}

// A versão sobe 0 -> 1 -> 2, sempre só a partir da esperada.
func conferirVersao(t *testing.T, q *Queries, a pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	if v, err := q.SubirVersaoPermissoes(ctx, SubirVersaoPermissoesParams{TenantID: a, Esperada: 0}); err != nil || v != 1 {
		t.Fatalf("primeira versão: %d (%v)", v, err)
	}
	if _, err := q.SubirVersaoPermissoes(ctx, SubirVersaoPermissoesParams{TenantID: a, Esperada: 0}); err == nil {
		t.Fatal("subiu a partir de uma versão velha")
	}
	if v, err := q.LerVersaoPermissoes(ctx, a); err != nil || v != 1 {
		t.Fatalf("ler versão: %d (%v)", v, err)
	}
	if v, err := q.SubirVersaoPermissoes(ctx, SubirVersaoPermissoesParams{TenantID: a, Esperada: 1}); err != nil || v != 2 {
		t.Fatalf("segunda versão: %d (%v)", v, err)
	}
	if _, err := q.SubirVersaoPermissoes(ctx, SubirVersaoPermissoesParams{TenantID: a, Esperada: 1}); err == nil {
		t.Fatal("subiu de novo a partir da 1")
	}
}
