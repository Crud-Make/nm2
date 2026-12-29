package formulario

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 055-F contra o Postgres: o formulário nasce despublicado, o token só abre publicado e não apagado, token
// único entre tenants, Idempotency-Key, isolamento de tenant, o limite por ip_hash e o CHECK de origem formulario (0142).

// tokenDeTeste: 32 bytes aleatórios em base64url (43 caracteres), como o do Go; o banco de teste é compartilhado.
func tokenDeTeste() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // Nunca falha (crypto/rand.Read, Go 1.24).
	return base64.RawURLEncoding.EncodeToString(b)
}

// tarefaDeFormulario: origem fora de pessoa exige chave_origem e motivo (CHECK da 0075).
func tarefaDeFormulario(t *testing.T, q *db.Queries, c clicknm, chave string) db.CriarTarefaRow {
	t.Helper()
	return criar(t, q, c.escritorio, db.CriarTarefaParams{Origem: "formulario",
		ChaveOrigem: pgtype.Text{String: chave, Valid: true}, Motivo: pgtype.Text{String: "Formulário Pedido", Valid: true}})
}

func novoFormulario(t *testing.T, q *db.Queries, c clicknm, token string) db.Formulario {
	t.Helper()
	f, err := q.CriarFormulario(t.Context(), db.CriarFormularioParams{TenantID: c.tenant, ListaID: c.lista,
		Nome: "Pedido", Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: token, CriadoPor: c.usuario})
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// naoAbre: o token não acha formulário, igual a token inexistente (404).
func naoAbre(t *testing.T, q *db.Queries, token, caso string) {
	t.Helper()
	if _, err := q.FormularioPublicadoPorToken(t.Context(), token); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("%s: %v, queria sem linha", caso, err)
	}
}

func TestFormularioIdempotencyKey(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a := novoClickNM(t, pool)
	chave := pgtype.UUID{Bytes: [16]byte{5}, Valid: true}
	p := db.CriarFormularioParams{TenantID: a.tenant, ListaID: a.lista, Nome: "Pedido", Perguntas: []byte(`[]`),
		Config: []byte(`{}`), Token: tokenDeTeste(), Chave: chave}
	primeiro, err := q.CriarFormulario(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	p.Token = tokenDeTeste()
	if _, err := q.CriarFormulario(ctx, p); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("mesma chave: %v, queria sem linha", err)
	}
	if f, err := q.FormularioPorChave(ctx, db.FormularioPorChaveParams{TenantID: a.tenant, Chave: chave}); err != nil || f.ID != primeiro.ID {
		t.Fatalf("por chave: %v (%v)", f.ID, err)
	}
	l, err := q.ListarFormularios(ctx, db.ListarFormulariosParams{TenantID: a.tenant, ListaID: a.lista})
	if err != nil || len(l) != 1 {
		t.Fatalf("listar: %d (%v)", len(l), err)
	}
}

func TestFormularioTokenSoAbrePublicado(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a := novoClickNM(t, pool)
	f := novoFormulario(t, q, a, tokenDeTeste())
	if f.PublicadoEm.Valid {
		t.Fatal("formulário nasceu publicado")
	}
	naoAbre(t, q, f.Token, "despublicado pelo token")
	if _, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: a.tenant, ID: f.ID}); err != nil {
		t.Fatal(err)
	}
	if p, err := q.FormularioPublicadoPorToken(ctx, f.Token); err != nil || p.TenantID != a.tenant || p.ID != f.ID {
		t.Fatalf("publicado pelo token: %+v (%v)", p, err)
	}
	// Token novo: o antigo para na hora.
	novo, err := q.TrocarTokenFormulario(ctx, db.TrocarTokenFormularioParams{TenantID: a.tenant, ID: f.ID, Token: tokenDeTeste()})
	if err != nil || !novo.PublicadoEm.Valid {
		t.Fatalf("novo token: %+v (%v)", novo, err)
	}
	naoAbre(t, q, f.Token, "token antigo")
	if _, err := q.DespublicarFormulario(ctx, db.DespublicarFormularioParams{TenantID: a.tenant, ID: f.ID}); err != nil {
		t.Fatal(err)
	}
	naoAbre(t, q, novo.Token, "despublicado")
	// Apagado não abre, nem republicado.
	if _, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: a.tenant, ID: f.ID}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.ApagarFormulario(ctx, db.ApagarFormularioParams{TenantID: a.tenant, ID: f.ID}); err != nil || n != 1 {
		t.Fatalf("apagar: %d (%v)", n, err)
	}
	naoAbre(t, q, novo.Token, "apagado pelo token")
	if _, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: a.tenant, ID: f.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("publicar apagado: %v, queria sem linha", err)
	}
}

func TestFormularioTokenUnicoEntreTenants(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	fa := novoFormulario(t, q, a, tokenDeTeste())
	_, err := q.CriarFormulario(t.Context(), db.CriarFormularioParams{TenantID: b.tenant, ListaID: b.lista,
		Nome: "Outro", Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: fa.Token})
	if !violou(err, "uq_formularios_token") {
		t.Fatalf("token repetido em outro tenant: %v, queria uq_formularios_token", err)
	}
	f := novoFormulario(t, q, b, tokenDeTeste())
	if _, err := q.TrocarTokenFormulario(t.Context(), db.TrocarTokenFormularioParams{TenantID: b.tenant, ID: f.ID,
		Token: fa.Token}); !violou(err, "uq_formularios_token") {
		t.Fatalf("novo token repetido: %v, queria uq_formularios_token", err)
	}
}

func TestFormularioTenantANaoVeNemMexeEmB(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a, b := novoClickNM(t, pool), novoClickNM(t, pool)
	fb := novoFormulario(t, q, b, tokenDeTeste())

	if _, err := q.BuscarFormulario(ctx, db.BuscarFormularioParams{TenantID: a.tenant, ID: fb.ID}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A busca o de B: %v", err)
	}
	if l, err := q.ListarFormularios(ctx, db.ListarFormulariosParams{TenantID: a.tenant, ListaID: b.lista}); err != nil || len(l) != 0 {
		t.Fatalf("A lista os de B: %d (%v)", len(l), err)
	}
	if _, err := q.EditarFormulario(ctx, db.EditarFormularioParams{TenantID: a.tenant, ID: fb.ID,
		Nome: pgtype.Text{String: "Invadido", Valid: true}}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("A edita o de B: %v", err)
	}
	for nome, mexer := range map[string]func() error{
		"publicar": func() error {
			_, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: a.tenant, ID: fb.ID})
			return err
		},
		"despublicar": func() error {
			_, err := q.DespublicarFormulario(ctx, db.DespublicarFormularioParams{TenantID: a.tenant, ID: fb.ID})
			return err
		},
		"novo token": func() error {
			_, err := q.TrocarTokenFormulario(ctx, db.TrocarTokenFormularioParams{TenantID: a.tenant, ID: fb.ID, Token: tokenDeTeste()})
			return err
		},
	} {
		if err := mexer(); !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("A faz %s no de B: %v", nome, err)
		}
	}
	if n, err := q.ApagarFormulario(ctx, db.ApagarFormularioParams{TenantID: a.tenant, ID: fb.ID}); err != nil || n != 0 {
		t.Fatalf("A apaga o de B: %d (%v)", n, err)
	}
	// Formulário em lista de outro tenant, e envio de A no formulário de B: FK composta.
	if _, err := q.CriarFormulario(ctx, db.CriarFormularioParams{TenantID: a.tenant, ListaID: b.lista, Nome: "X",
		Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: tokenDeTeste()}); !violou(err, "formularios_tenant_id_lista_id_fkey") {
		t.Fatalf("A cria na lista de B: %v", err)
	}
	if _, err := q.CriarEnvioFormulario(ctx, db.CriarEnvioFormularioParams{TenantID: a.tenant, FormularioID: fb.ID,
		IpHash: bytes.Repeat([]byte{1}, 32)}); !violou(err, "formularios_envios_tenant_id_formulario_id_fkey") {
		t.Fatalf("envio de A no formulário de B: %v", err)
	}
	if v, err := q.BuscarFormulario(ctx, db.BuscarFormularioParams{TenantID: b.tenant, ID: fb.ID}); err != nil || v.Nome != "Pedido" || v.PublicadoEm.Valid {
		t.Fatalf("o de B mudou: %+v (%v)", v, err)
	}
}

func TestFormularioEnviosRecentes(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	ctx := t.Context()
	a := novoClickNM(t, pool)
	f := novoFormulario(t, q, a, tokenDeTeste())
	ip, outro := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32)
	tarefa := tarefaDeFormulario(t, q, a, "envio-1")
	for _, h := range [][]byte{ip, ip, outro} {
		if _, err := q.CriarEnvioFormulario(ctx, db.CriarEnvioFormularioParams{TenantID: a.tenant, FormularioID: f.ID,
			TarefaID: tarefa.ID, IpHash: h}); err != nil {
			t.Fatal(err)
		}
	}
	// Um envio antigo, fora da janela de 10 min.
	if _, err := pool.Exec(ctx, `INSERT INTO formularios_envios (tenant_id, formulario_id, ip_hash, criado_em)
		VALUES ($1, $2, $3, now() - interval '11 minutes')`, a.tenant, f.ID, ip); err != nil {
		t.Fatal(err)
	}
	desde := pgtype.Timestamptz{Time: time.Now().Add(-10 * time.Minute), Valid: true}
	if n, err := q.ContarEnviosRecentes(ctx, db.ContarEnviosRecentesParams{TenantID: a.tenant, FormularioID: f.ID,
		IpHash: ip, Desde: desde}); err != nil || n != 2 {
		t.Fatalf("envios do IP na janela: %d (%v), queria 2", n, err)
	}
	if _, err := q.CriarEnvioFormulario(ctx, db.CriarEnvioFormularioParams{TenantID: a.tenant, FormularioID: f.ID,
		IpHash: []byte{1}}); !violou(err, "formularios_envios_ip_hash_check") {
		t.Fatalf("ip_hash fora de 32 bytes: %v", err)
	}
}

func TestFormularioChecks(t *testing.T) {
	pool := testebanco.Pool(t)
	q := db.New(pool)
	a := novoClickNM(t, pool)
	casos := map[string]db.CriarFormularioParams{
		"formularios_token_check":     {Nome: "X", Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: "curto"},
		"formularios_nome_check":      {Nome: " ", Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: tokenDeTeste()},
		"formularios_descricao_check": {Nome: "X", Descricao: strings.Repeat("a", 2001), Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: tokenDeTeste()},
		"formularios_perguntas_check": {Nome: "X", Perguntas: []byte(`[` + strings.Repeat(`{},`, 50) + `{}]`), Config: []byte(`{}`), Token: tokenDeTeste()},
		"formularios_config_check":    {Nome: "X", Perguntas: []byte(`[]`), Config: []byte(`[]`), Token: tokenDeTeste()},
	}
	for constraint, p := range casos {
		p.TenantID, p.ListaID = a.tenant, a.lista
		if _, err := q.CriarFormulario(t.Context(), p); !violou(err, constraint) {
			t.Fatalf("%s: %v", constraint, err)
		}
	}
	// origem formulario cabe no CHECK novo; outra não.
	tarefaDeFormulario(t, q, a, "envio-1")
	if _, err := q.CriarTarefa(t.Context(), db.CriarTarefaParams{TenantID: a.tenant, Descricao: "T", Prioridade: "media",
		Origem: "site", ChaveOrigem: pgtype.Text{String: "x", Valid: true}, Motivo: pgtype.Text{String: "x", Valid: true}}); !violou(err, "tarefas_origem_check") {
		t.Fatalf("origem fora do CHECK: %v", err)
	}
}

// Correção do QA da 055-A2: o formulário público de uma lista apagada para de abrir pelo token.
func TestFormularioDeListaApagadaNaoAbreMaisPeloToken(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx := t.Context()
	c := novoClickNM(t, pool)
	a := novaArvoreCheia(t, pool, c)
	q := db.New(pool)
	token := tokenDeTeste()
	f, err := q.CriarFormulario(ctx, db.CriarFormularioParams{TenantID: c.tenant, ListaID: a.lista, Nome: "Pedido",
		Perguntas: []byte(`[]`), Config: []byte(`{}`), Token: token, CriadoPor: c.usuario})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.PublicarFormulario(ctx, db.PublicarFormularioParams{TenantID: c.tenant, ID: f.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := VerFormularioPublico(ctx, pool, token); err != nil {
		t.Fatalf("publicado e vivo abre: %v", err)
	}
	if err := tarefa.ApagarNo(ctx, pool, c.quem(), tarefa.NoEspaco, a.espaco, true); err != nil {
		t.Fatal(err)
	}
	if _, err := VerFormularioPublico(ctx, pool, token); !errors.Is(err, ErrFormularioNaoEncontrado) {
		t.Fatalf("lista apagada pela cascata: queria ErrFormularioNaoEncontrado, veio %v", err)
	}
}
