package historico

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

type baseCarga struct {
	pool      *pgxpool.Pool
	m         *Modulo
	a, b      sessao.Identidade
	auditados []Auditoria
}

func novaBaseCarga(t *testing.T) *baseCarga {
	t.Helper()
	pool := testebanco.Pool(t)
	bc := &baseCarga{pool: pool, a: escritorio(t, pool), b: escritorio(t, pool)}
	var esp, cli pgtype.UUID
	if err := pool.QueryRow(t.Context(), `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem) VALUES ($1, 'E', 'a') RETURNING id),
		c AS (INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente sintetico') RETURNING id)
		SELECT e.id, c.id FROM e, c`, bc.a.TenantID).Scan(&esp, &cli); err != nil {
		t.Fatal(err)
	}
	mapa := func(_ context.Context, tenant pgtype.UUID, _ []string) (map[string]TarefaDoMapa, error) {
		if tenant != bc.a.TenantID {
			return nil, nil
		}
		return map[string]TarefaDoMapa{"t1": {EspacoID: esp, ClienteID: cli}, "t2": {EspacoID: esp}}, nil
	}
	aud := func(_ context.Context, _ sessao.Identidade, a Auditoria) { bc.auditados = append(bc.auditados, a) }
	bc.m = New(pool, cifraDeTeste(t), t.TempDir(), Fontes{TarefasDoMapa: mapa}, nil, aud)
	if err := bc.m.UsarChaveHMAC(chaveHMACDeTeste(t)); err != nil {
		t.Fatal(err)
	}
	return bc
}

func escritorio(t *testing.T, pool *pgxpool.Pool) sessao.Identidade {
	t.Helper()
	id := sessao.Identidade{Papel: sessao.Admin}
	err := pool.QueryRow(t.Context(), `WITH tn AS (INSERT INTO tenants (nome) VALUES ('historico') RETURNING id)
		INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		SELECT id, uuidv7()::text || '@h.com', 'Admin', 'admin', 'h' FROM tn RETURNING tenant_id, id`).Scan(&id.TenantID, &id.UsuarioID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func envio(dados []byte) Envio {
	return Envio{Arquivo: dados, NomeArquivo: "sintetico.jsonl", Esperado: esperadoDe(dados)}
}

func TestCarregarIdempotenteEVersaoNova(t *testing.T) {
	bc := novaBaseCarga(t)
	var log bytes.Buffer
	antes := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(antes) })
	dados := arquivoSintetico()
	r1, nova, err := bc.m.Carregar(t.Context(), bc.a, envio(dados))
	if err != nil || !nova {
		t.Fatalf("carga: %v nova=%v", err, nova)
	}
	if r1.Fotografia.Linhas != 6 || r1.Fotografia.IDsDistintos != 5 || r1.Fotografia.Estado != "carregada" || r1.RepetidosIdenticos != 1 {
		t.Fatalf("fotografia %+v", r1.Fotografia)
	}
	r2, nova, err := bc.m.Carregar(t.Context(), bc.a, envio(dados))
	if err != nil || nova || r2.Fotografia.ID != r1.Fotografia.ID {
		t.Fatalf("mesmo arquivo tem de devolver a mesma versão: %v %v", err, nova)
	}
	outro := bc.versaoNova(t, dados, r1.Fotografia.ID)
	// Mesmo arquivo em outro escritório: versão própria, sem par no mapa.
	rb, nova, err := bc.m.Carregar(t.Context(), bc.b, envio(dados))
	if err != nil || !nova || rb.Fotografia.ID == r1.Fotografia.ID {
		t.Fatalf("tenant B: %v", err)
	}
	bc.semCredencial(t, &log)
	bc.chaveReusada(t, outro, r1.Fotografia.ID)
	bc.conferirLacunas(t, r1.Fotografia.ID)
	bc.conferirPermissoes(t, r1.Fotografia.ID, rb.Fotografia.ID)
}

// versaoNova carrega um arquivo diferente: versão nova, e a primeira continua idêntica hash por hash.
func (bc *baseCarga) versaoNova(t *testing.T, dados []byte, v1 string) []byte {
	t.Helper()
	hashes1 := bc.hashes(t, v1)
	outro := append(append([]byte{}, dados...), []byte(linhaSintetica("t9", nil)+"\n")...)
	r3, nova, err := bc.m.Carregar(t.Context(), bc.a, envio(outro))
	if err != nil || !nova || r3.Fotografia.ID == v1 {
		t.Fatalf("arquivo novo = versão nova: %v", err)
	}
	if h := bc.hashes(t, v1); h != hashes1 {
		t.Fatal("versão 1 mudou depois da 2")
	}
	return outro
}

func (bc *baseCarga) semCredencial(t *testing.T, log *bytes.Buffer) {
	t.Helper()
	for _, proibido := range []string{senhaFalsa, chaveFalsa} {
		var n int
		_ = bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM registros_historicos_clickup
			WHERE dados::text LIKE '%' || $1 || '%' OR titulo LIKE '%' || $1 || '%' OR metadados_parciais::text LIKE '%' || $1 || '%'`, proibido).Scan(&n)
		if n != 0 || bytes.Contains(log.Bytes(), []byte(proibido)) {
			t.Fatalf("credencial vazou (%d linhas)", n)
		}
	}
}

func (bc *baseCarga) chaveReusada(t *testing.T, outro []byte, qualquer string) {
	t.Helper()
	e := envio(append(append([]byte{}, outro...), []byte(linhaSintetica("t8", nil)+"\n")...))
	_ = e.ChaveIdempotencia.Scan(qualquer) // qualquer uuid: primeiro grava com ela, depois reusa
	if _, _, err := bc.m.Carregar(t.Context(), bc.a, e); err != nil {
		t.Fatalf("carga com chave: %v", err)
	}
	e2 := envio(append(append([]byte{}, outro...), []byte(linhaSintetica("t7", nil)+"\n")...))
	e2.ChaveIdempotencia = e.ChaveIdempotencia
	if _, _, err := bc.m.Carregar(t.Context(), bc.a, e2); !errors.Is(err, errChaveReusada) {
		t.Fatalf("chave reusada com outro arquivo: %v", err)
	}
}

func (bc *baseCarga) hashes(t *testing.T, foto string) string {
	t.Helper()
	var s string
	if err := bc.pool.QueryRow(t.Context(), `SELECT string_agg(id_externo || hash_linha || hmac_linha_original, ',' ORDER BY id_externo)
		FROM registros_historicos_clickup WHERE fotografia_id = $1`, foto).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func (bc *baseCarga) conferirLacunas(t *testing.T, foto string) {
	t.Helper()
	var t1resp, t2resp, t3resp, t3titulo, t2arq, t5aus string
	err := bc.pool.QueryRow(t.Context(), `SELECT
		(SELECT coalesce(responsaveis::text, 'NULO') FROM registros_historicos_clickup WHERE fotografia_id = $1 AND id_externo = 't1'),
		(SELECT coalesce(responsaveis::text, 'NULO') FROM registros_historicos_clickup WHERE fotografia_id = $1 AND id_externo = 't2'),
		(SELECT coalesce(responsaveis::text, 'NULO') FROM registros_historicos_clickup WHERE fotografia_id = $1 AND id_externo = 't3'),
		(SELECT titulo FROM registros_historicos_clickup WHERE fotografia_id = $1 AND id_externo = 't3'),
		(SELECT coalesce(arquivada_historico, 'NULO') FROM registros_historicos_clickup WHERE fotografia_id = $1 AND id_externo = 't2'),
		(SELECT campos_ausentes::text FROM registros_historicos_clickup WHERE fotografia_id = $1 AND id_externo = 't5')`, foto).
		Scan(&t1resp, &t2resp, &t3resp, &t3titulo, &t2arq, &t5aus)
	if err != nil {
		t.Fatal(err)
	}
	if t1resp != `{"Pessoa A"}` || t2resp != "{}" || t3resp != "NULO" || t3titulo != naoRetornado || t2arq != "sim" || t5aus != "{pasta}" {
		t.Errorf("lacunas: %s %s %s %q %s %s", t1resp, t2resp, t3resp, t3titulo, t2arq, t5aus)
	}
}

func (bc *baseCarga) conferirPermissoes(t *testing.T, fotoA, fotoB string) {
	t.Helper()
	var esp, cli, area, dir string
	var rev bool
	if err := bc.pool.QueryRow(t.Context(), `SELECT espaco_estado, cliente_estado, area_estado, direcao_estado, a_revisar
		FROM permissoes_registros_historicos WHERE fotografia_id = $1 AND id_externo = 't1'`, fotoA).Scan(&esp, &cli, &area, &dir, &rev); err != nil {
		t.Fatal(err)
	}
	if esp != identificada || cli != identificada || area != naoIdentificada || dir != naoIdentificada {
		t.Errorf("t1: %s %s %s %s", esp, cli, area, dir)
	}
	var identificadas int
	_ = bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM permissoes_registros_historicos
		WHERE fotografia_id = $1 AND (espaco_estado <> 'nao_identificada' OR cliente_estado <> 'nao_identificada')`, fotoB).Scan(&identificadas)
	if identificadas != 0 {
		t.Errorf("B sem mapa tem de ficar todo nao_identificada: %d", identificadas)
	}
}

func TestCarregarRejeitadaNaoGrava(t *testing.T) {
	bc := novaBaseCarga(t)
	dados := []byte(linhaSintetica("x", map[string]any{"extra": "1", "titulo": "senha: " + senhaFalsa}) + "\n")
	_, _, err := bc.m.Carregar(t.Context(), bc.a, envio(dados))
	rej, ok := errors.AsType[*ErrCargaRejeitada](err)
	if !ok || len(rej.Relatorio.Problemas) != 1 || rej.Relatorio.Problemas[0].Campo != "extra" {
		t.Fatalf("rejeição: %v", err)
	}
	var n int
	_ = bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM fotografias_historicas WHERE tenant_id = $1`, bc.a.TenantID).Scan(&n)
	if n != 0 {
		t.Fatalf("rejeitada gravou %d fotografias", n)
	}
	e := envio(arquivoSintetico())
	e.Esperado.MD5 = "00000000000000000000000000000000"
	if _, _, err := bc.m.Carregar(t.Context(), bc.a, e); !errors.As(err, new(*ErrCargaRejeitada)) {
		t.Fatalf("md5 errado: %v", err)
	}
}
