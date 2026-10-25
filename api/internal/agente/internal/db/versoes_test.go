package db_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

func admin(t *testing.T, tx pgx.Tx, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := tx.QueryRow(t.Context(), `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@teste.local', 'Ana', 'admin', 'x') RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// atendimento garante os papéis do tenant e devolve o id do Atendimento, já travado na transação do teste.
func atendimento(t *testing.T, q *db.Queries, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	garantir(t, q, tenant)
	a, err := q.TravarAgente(t.Context(), db.TravarAgenteParams{TenantID: tenant, Papel: "atendimento"})
	if err != nil {
		t.Fatal(err)
	}
	return a.ID
}

func salvar(t *testing.T, q *db.Queries, tenant, agente, por pgtype.UUID, instrucoes string, palavras ...string) int32 {
	t.Helper()
	n, err := q.SalvarRascunho(t.Context(), db.SalvarRascunhoParams{TenantID: tenant, AgenteID: agente,
		Instrucoes: instrucoes, PalavrasPassagem: palavras, CriadaPor: por})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func publicar(t *testing.T, q *db.Queries, tenant, agente, por pgtype.UUID) (int32, error) {
	t.Helper()
	return q.PublicarRascunho(t.Context(), db.PublicarRascunhoParams{TenantID: tenant, AgenteID: agente, PublicadaPor: por})
}

type versao struct {
	status, instrucoes string
	palavras           []string
}

func lerVersao(t *testing.T, tx pgx.Tx, agente pgtype.UUID, numero int) versao {
	t.Helper()
	var v versao
	err := tx.QueryRow(t.Context(), `SELECT status, instrucoes, palavras_passagem FROM versoes_agente
		WHERE agente_id = $1 AND numero = $2`, agente, numero).Scan(&v.status, &v.instrucoes, &v.palavras)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Cenário 27: um rascunho por agente; salvar de novo troca o mesmo, e a publicada segue intacta.
func TestRascunhoUmPorAgente(t *testing.T) {
	tx, q, a, _ := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)

	if n := salvar(t, q, a, agente, ana, "primeiro texto"); n != 2 {
		t.Fatalf("rascunho nasce com o número seguinte: %d", n)
	}
	if n := salvar(t, q, a, agente, ana, "segundo texto", "prazo"); n != 2 {
		t.Fatalf("salvar de novo troca o mesmo rascunho: %d", n)
	}
	if v := lerVersao(t, tx, agente, 2); v.status != "rascunho" || v.instrucoes != "segundo texto" || len(v.palavras) != 1 {
		t.Fatalf("vale o último salvo: %+v", v)
	}
	if v := lerVersao(t, tx, agente, 1); v.status != "publicada" || v.instrucoes != "atenda" {
		t.Fatalf("a publicada continua atendendo: %+v", v)
	}
	atuais, err := q.LerVersoesAtuais(t.Context(), a)
	if err != nil {
		t.Fatal(err)
	}
	var status []string
	for _, v := range atuais {
		status = append(status, v.Papel+"/"+v.Status)
	}
	if !slices.Equal(status, []string{"atendimento/publicada", "atendimento/rascunho", "operador/publicada"}) {
		t.Fatalf("publicada e rascunho de cada papel: %v", status)
	}
	if atuais[0].CriadaPor.Valid || !atuais[1].CriadaPor.Valid || atuais[1].CriadaPor != ana {
		t.Fatalf("versão do sistema sem autor, rascunho com o admin: %+v", atuais[:2])
	}
}

// Cenário 28: publicar troca as três coisas num comando; sem rascunho, nada muda.
func TestPublicarTrocaAsTresCoisas(t *testing.T) {
	tx, q, a, _ := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)
	salvar(t, q, a, agente, ana, "texto novo")

	if n, err := publicar(t, q, a, agente, ana); err != nil || n != 2 {
		t.Fatalf("publica o rascunho 2: %d %v", n, err)
	}
	if v := lerVersao(t, tx, agente, 1); v.status != "superada" {
		t.Fatalf("a anterior vira superada: %+v", v)
	}
	turno, err := q.LerPapelParaTurno(t.Context(), db.LerPapelParaTurnoParams{TenantID: a, Papel: "atendimento"})
	if err != nil || turno.Versao != 2 || turno.Instrucoes != "texto novo" {
		t.Fatalf("o próximo turno usa a nova: %+v %v", turno, err)
	}
	versoes, err := q.ListarVersoes(t.Context(), db.ListarVersoesParams{TenantID: a, Papel: "atendimento"})
	if err != nil || len(versoes) != 2 || versoes[0].Status != "publicada" || versoes[0].PublicadaPor != ana ||
		!versoes[0].PublicadaEm.Valid {
		t.Fatalf("a 2 publicada pelo admin: %+v %v", versoes, err)
	}
	if _, err := publicar(t, q, a, agente, ana); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("sem rascunho não publica: %v", err)
	}
	if v := lerVersao(t, tx, agente, 2); v.status != "publicada" {
		t.Fatalf("publicar sem rascunho não mexe na publicada: %+v", v)
	}
}

// Só o rascunho aceita mudança de conteúdo: salvar e copiar depois de publicar criam outro, e as antigas ficam.
func TestPublicadaESuperadaNaoMudam(t *testing.T) {
	tx, q, a, _ := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)
	salvar(t, q, a, agente, ana, "versao dois", "prazo")
	if _, err := publicar(t, q, a, agente, ana); err != nil {
		t.Fatal(err)
	}
	antes := []versao{lerVersao(t, tx, agente, 1), lerVersao(t, tx, agente, 2)}

	if n := salvar(t, q, a, agente, ana, "versao tres"); n != 3 {
		t.Fatalf("depois de publicar, salvar cria a 3: %d", n)
	}
	n, err := q.CopiarParaRascunho(t.Context(), db.CopiarParaRascunhoParams{TenantID: a, AgenteID: agente, Numero: 1, CriadaPor: ana})
	if err != nil || n != 3 {
		t.Fatalf("copiar a 1 troca o rascunho 3: %d %v", n, err)
	}
	if v := lerVersao(t, tx, agente, 3); v.status != "rascunho" || v.instrucoes != "atenda" ||
		!slices.Equal(v.palavras, antes[0].palavras) {
		t.Fatalf("o rascunho fica igual à 1: %+v", v)
	}
	for i, v := range antes {
		if depois := lerVersao(t, tx, agente, i+1); depois.status != v.status || depois.instrucoes != v.instrucoes ||
			!slices.Equal(depois.palavras, v.palavras) {
			t.Fatalf("versão %d mudou: %+v -> %+v", i+1, v, depois)
		}
	}
}

func TestCopiarVersaoInexistente(t *testing.T) {
	tx, q, a, _ := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)
	_, err := q.CopiarParaRascunho(t.Context(), db.CopiarParaRascunhoParams{TenantID: a, AgenteID: agente, Numero: 99, CriadaPor: ana})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("versão que não existe não vira rascunho: %v", err)
	}
}

// Cenário 29: igual é mesmas instruções e o mesmo conjunto de palavras, sem contar ordem nem repetição.
func TestCompararRascunho(t *testing.T) {
	tx, q, a, _ := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)
	comparar := func() (bool, error) {
		return q.CompararRascunho(t.Context(), db.CompararRascunhoParams{TenantID: a, AgenteID: agente})
	}
	if _, err := comparar(); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("sem rascunho: %v", err)
	}
	salvar(t, q, a, agente, ana, "atenda", "falar com o advogado", "falar com o advogado")
	if igual, err := comparar(); err != nil || !igual {
		t.Fatalf("mesmo texto e mesmas palavras é igual: %v %v", igual, err)
	}
	salvar(t, q, a, agente, ana, "atenda", "prazo", "falar com o advogado")
	if igual, err := comparar(); err != nil || igual {
		t.Fatalf("palavra a mais não é igual: %v %v", igual, err)
	}
	salvar(t, q, a, agente, ana, "atenda bem", "falar com o advogado")
	if igual, err := comparar(); err != nil || igual {
		t.Fatalf("texto diferente não é igual: %v %v", igual, err)
	}
}

func TestHistoricoAs50MaisNovas(t *testing.T) {
	tx, q, a, _ := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)
	for range 55 {
		salvar(t, q, a, agente, ana, "outra versao")
		if _, err := publicar(t, q, a, agente, ana); err != nil {
			t.Fatal(err)
		}
	}
	versoes, err := q.ListarVersoes(t.Context(), db.ListarVersoesParams{TenantID: a, Papel: "atendimento"})
	if err != nil || len(versoes) != 50 || versoes[0].Numero != 56 || versoes[49].Numero != 7 {
		t.Fatalf("50 mais novas, da 56 à 7: %d %v", len(versoes), err)
	}
}

// O tenant B não lê, não salva, não copia, não compara e não publica nada do agente do A.
func TestVersoesIsolamentoDeTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	agente, ana := atendimento(t, q, a), admin(t, tx, a)
	beto := admin(t, tx, b)
	salvar(t, q, a, agente, ana, "rascunho do A")

	if _, err := q.TravarAgente(t.Context(), db.TravarAgenteParams{TenantID: b, Papel: "atendimento"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B não trava o agente do A: %v", err)
	}
	_, err := q.SalvarRascunho(t.Context(), db.SalvarRascunhoParams{TenantID: b, AgenteID: agente, Instrucoes: "do B", CriadaPor: beto})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B não salva no agente do A: %v", err)
	}
	_, err = q.CopiarParaRascunho(t.Context(), db.CopiarParaRascunhoParams{TenantID: b, AgenteID: agente, Numero: 1, CriadaPor: beto})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B não copia versão do A: %v", err)
	}
	if _, err := q.CompararRascunho(t.Context(), db.CompararRascunhoParams{TenantID: b, AgenteID: agente}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B não compara o rascunho do A: %v", err)
	}
	if _, err := publicar(t, q, b, agente, beto); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("B não publica o rascunho do A: %v", err)
	}
	if v := lerVersao(t, tx, agente, 2); v.status != "rascunho" || v.instrucoes != "rascunho do A" {
		t.Fatalf("o rascunho do A segue intacto: %+v", v)
	}
	if atuais, err := q.LerVersoesAtuais(t.Context(), b); err != nil || len(atuais) != 0 {
		t.Fatalf("B não lê as versões do A: %v %v", atuais, err)
	}
	versoes, err := q.ListarVersoes(t.Context(), db.ListarVersoesParams{TenantID: b, Papel: "atendimento"})
	if err != nil || len(versoes) != 0 {
		t.Fatalf("B não lista o histórico do A: %v %v", versoes, err)
	}
}
