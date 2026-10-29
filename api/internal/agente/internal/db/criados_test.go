package db_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// Spec 029, "Dados": agentes criados, onde atendem, duplicar, arquivar e a escolha do roteador.

var exemplos = []string{"quero me aposentar", "meu INSS negou", "tempo de contribuição"}

func criar(t *testing.T, q *db.Queries, tenant pgtype.UUID, nome string) (pgtype.UUID, error) {
	t.Helper()
	return q.CriarAgente(t.Context(), db.CriarAgenteParams{TenantID: tenant, Nome: nome, Assunto: "previdenciário",
		Exemplos: exemplos, Instrucoes: "atenda a previdência", PalavrasPassagem: []string{"advogado"}})
}

func criarOk(t *testing.T, q *db.Queries, tenant pgtype.UUID, nome string) pgtype.UUID {
	t.Helper()
	id, err := criar(t, q, tenant, nome)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// emSavepoint roda f num savepoint desfeito no fim: o erro esperado não aborta a transação do teste.
func emSavepoint(t *testing.T, tx pgx.Tx, f func(*db.Queries) error) error {
	t.Helper()
	sp, err := tx.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sp.Rollback(t.Context()) }()
	return f(db.New(sp))
}

func numero(t *testing.T, tx pgx.Tx, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := tx.QueryRow(t.Context(), `INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		VALUES ($1, 'waba', uuidv7()::text, convert_to(uuidv7()::text, 'UTF8'), '\x00') RETURNING id`, tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCriadosIsolamentoDeTenant(t *testing.T) {
	tx, q, a, b := preparar(t)
	garantir(t, q, a)
	id := criarOk(t, q, a, "Previdência")
	nb := numero(t, tx, b)
	ctx := t.Context()
	for nome, f := range map[string]func() error{
		"acha pela chave": func() error {
			_, err := q.AgentePorChave(ctx, db.AgentePorChaveParams{TenantID: b, Papel: "criado", ID: id})
			return err
		},
		"lê para o turno": func() error {
			_, err := q.LerCriadoParaTurno(ctx, db.LerCriadoParaTurnoParams{TenantID: b, ID: id})
			return err
		},
		"duplica": func() error {
			_, err := q.DuplicarAgente(ctx, db.DuplicarAgenteParams{TenantID: b, ID: id, Nome: "cópia"})
			return err
		},
		"arquiva": func() error {
			_, err := q.ArquivarAgente(ctx, db.ArquivarAgenteParams{TenantID: b, ID: id})
			return err
		},
		"liga": func() error {
			_, err := q.MudarLigado(ctx, db.MudarLigadoParams{TenantID: b, AgenteID: id, Ligado: true})
			return err
		},
		"edita o cadastro": func() error {
			_, err := q.EditarCadastro(ctx, db.EditarCadastroParams{TenantID: b, ID: id, Nome: "do B", Assunto: "x", Exemplos: exemplos})
			return err
		},
		"liga números": func() error {
			_, err := q.DefinirNumeros(ctx, db.DefinirNumerosParams{TenantID: b, ID: id, Numeros: []pgtype.UUID{nb}})
			return err
		},
	} {
		if err := f(); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("B não %s no agente do A: %v", nome, err)
		}
	}
	if l, err := q.ListarPapeis(ctx, b); err != nil || len(l) != 0 {
		t.Fatalf("B não lista os agentes do A: %v %v", l, err)
	}
	if _, err := q.MudarLigado(ctx, db.MudarLigadoParams{TenantID: a, AgenteID: id, Ligado: true}); err != nil {
		t.Fatal(err)
	}
	if l, err := q.AgentesElegiveis(ctx, db.AgentesElegiveisParams{TenantID: b}); err != nil || len(l) != 0 {
		t.Fatalf("o roteador do B não vê o agente do A: %v %v", l, err)
	}
	if l, err := q.AgentesElegiveis(ctx, db.AgentesElegiveisParams{TenantID: a}); err != nil || len(l) != 1 || l[0].Nome != "Previdência" {
		t.Fatalf("o roteador do A vê o dele: %v %v", l, err)
	}
}

func TestAgentePorChave(t *testing.T) {
	_, q, a, _ := preparar(t)
	garantir(t, q, a)
	id := criarOk(t, q, a, "Previdência")
	if p, err := q.AgentePorChave(t.Context(), db.AgentePorChaveParams{TenantID: a, Papel: "criado", ID: id}); err != nil || p.Nome.String != "Previdência" {
		t.Fatalf("o criado pelo id: %+v %v", p, err)
	}
	if p, err := q.AgentePorChave(t.Context(), db.AgentePorChaveParams{TenantID: a, Papel: "atendimento"}); err != nil || p.Papel != "atendimento" {
		t.Fatalf("o papel do sistema pelo nome: %+v %v", p, err)
	}
	if _, err := q.IDDoPapel(t.Context(), db.IDDoPapelParams{TenantID: a, Papel: "criado"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("IDDoPapel não devolve criado: %v", err)
	}
}

func TestNomeUnicoEntreNaoArquivados(t *testing.T) {
	tx, q, a, b := preparar(t)
	id := criarOk(t, q, a, "Triagem")
	err := emSavepoint(t, tx, func(q *db.Queries) error { _, err := criar(t, q, a, "triagem"); return err })
	if e := (*pgconn.PgError)(nil); !errors.As(err, &e) || e.Code != "23505" || e.ConstraintName != "uq_agentes_nome" {
		t.Fatalf("nome repetido, sem diferença de caixa, é 23505 em uq_agentes_nome: %v", err)
	}
	outro := criarOk(t, q, a, "Cobrança")
	err = emSavepoint(t, tx, func(q *db.Queries) error {
		_, err := q.EditarCadastro(t.Context(), db.EditarCadastroParams{TenantID: a, ID: outro, Nome: "TRIAGEM", Assunto: "x", Exemplos: exemplos})
		return err
	})
	if e := (*pgconn.PgError)(nil); !errors.As(err, &e) || e.ConstraintName != "uq_agentes_nome" {
		t.Fatalf("editar para nome repetido também barra: %v", err)
	}
	criarOk(t, q, b, "Triagem")
	if _, err := q.ArquivarAgente(t.Context(), db.ArquivarAgenteParams{TenantID: a, ID: id}); err != nil {
		t.Fatal(err)
	}
	criarOk(t, q, a, "Triagem")
	if _, err := q.EditarCadastro(t.Context(), db.EditarCadastroParams{TenantID: a, ID: id, Nome: "x", Assunto: "x", Exemplos: exemplos}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("arquivado não se edita: %v", err)
	}
}

func TestLimiteDe20Criados(t *testing.T) {
	_, q, a, b := preparar(t)
	if err := q.TravarCriados(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	var primeiro pgtype.UUID
	for i := range 20 {
		id := criarOk(t, q, a, fmt.Sprintf("Agente %d", i))
		if i == 0 {
			primeiro = id
		}
	}
	if _, err := criar(t, q, a, "o 21º"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("o 21º não nasce: %v", err)
	}
	if _, err := q.DuplicarAgente(t.Context(), db.DuplicarAgenteParams{TenantID: a, ID: primeiro, Nome: "cópia"}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("duplicar também conta no limite: %v", err)
	}
	criarOk(t, q, b, "o 1º do B")
	if _, err := q.ArquivarAgente(t.Context(), db.ArquivarAgenteParams{TenantID: a, ID: primeiro}); err != nil {
		t.Fatal(err)
	}
	criarOk(t, q, a, "no lugar do arquivado")
}

func TestDuplicarCopiaAPublicada(t *testing.T) {
	tx, q, a, _ := preparar(t)
	ana := admin(t, tx, a)
	n1 := numero(t, tx, a)
	origem := criarOk(t, q, a, "Trabalhista")
	salvar(t, q, a, origem, ana, "publicada 2", "chefe")
	if _, err := publicar(t, q, a, origem, ana); err != nil {
		t.Fatal(err)
	}
	salvar(t, q, a, origem, ana, "rascunho 3")
	if _, err := q.MudarLigado(t.Context(), db.MudarLigadoParams{TenantID: a, AgenteID: origem, Ligado: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.DefinirNumeros(t.Context(), db.DefinirNumerosParams{TenantID: a, ID: origem, Numeros: []pgtype.UUID{n1}, AtendeInstagram: false}); err != nil {
		t.Fatal(err)
	}

	copia, err := q.DuplicarAgente(t.Context(), db.DuplicarAgenteParams{TenantID: a, ID: origem, Nome: "Cópia de Trabalhista"})
	if err != nil {
		t.Fatal(err)
	}
	conferirCopia(t, q, a, copia, n1)
}

func conferirCopia(t *testing.T, q *db.Queries, a, copia, n1 pgtype.UUID) {
	t.Helper()
	v, err := q.LerCriadoParaTurno(t.Context(), db.LerCriadoParaTurnoParams{TenantID: a, ID: copia})
	if err != nil || v.Ligado || v.Versao != 1 || v.Instrucoes != "publicada 2" || !slices.Equal(v.PalavrasPassagem, []string{"chefe"}) ||
		v.Nome != "Cópia de Trabalhista" {
		t.Fatalf("a cópia nasce desligada, com a publicada como versão 1: %+v %v", v, err)
	}
	lista, err := q.ListarPapeis(t.Context(), a)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lista {
		if l.ID == copia && (l.TodosOsNumeros || l.AtendeInstagram || !slices.Equal(l.Numeros, []pgtype.UUID{n1}) ||
			l.Assunto.String != "previdenciário" || !slices.Equal(l.Exemplos, exemplos)) {
			t.Fatalf("copia assunto, exemplos e onde atende: %+v", l)
		}
	}
}

func TestArquivarSaiDaEscolhaENaoApaga(t *testing.T) {
	_, q, a, _ := preparar(t)
	garantir(t, q, a)
	ativo, arquivado := criarOk(t, q, a, "Ativo"), criarOk(t, q, a, "Arquivado")
	for _, id := range []pgtype.UUID{ativo, arquivado} {
		if _, err := q.MudarLigado(t.Context(), db.MudarLigadoParams{TenantID: a, AgenteID: id, Ligado: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := q.ArquivarAgente(t.Context(), db.ArquivarAgenteParams{TenantID: a, ID: arquivado}); err != nil {
		t.Fatal(err)
	}
	if _, err := q.ArquivarAgente(t.Context(), db.ArquivarAgenteParams{TenantID: a, ID: arquivado}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("arquivar de novo não acha: %v", err)
	}
	if l, _ := q.AgentesElegiveis(t.Context(), db.AgentesElegiveisParams{TenantID: a}); len(l) != 1 || l[0].ID != ativo {
		t.Fatalf("só o ativo é elegível: %v", l)
	}
	v, err := q.LerCriadoParaTurno(t.Context(), db.LerCriadoParaTurnoParams{TenantID: a, ID: arquivado})
	if err != nil || !v.Arquivado || v.Ligado {
		t.Fatalf("o arquivado segue lá, desligado: %+v %v", v, err)
	}
	lista, err := q.ListarPapeis(t.Context(), a)
	if err != nil || len(lista) != 4 || lista[0].Papel == "criado" || lista[2].ID != ativo || lista[3].ID != arquivado {
		t.Fatalf("sistema, criados ativos e arquivados por último: %+v %v", lista, err)
	}
}
