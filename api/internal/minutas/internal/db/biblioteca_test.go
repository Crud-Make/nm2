package db_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Spec 056-D: Biblioteca com pastas, itens e compartilhamento herdado da pasta.

func novaPasta(t *testing.T, q *db.Queries, e escritorio, dono, pai pgtype.UUID, nome string, chave byte) pgtype.UUID {
	t.Helper()
	p, err := q.CriarPastaBiblioteca(t.Context(), db.CriarPastaBibliotecaParams{TenantID: e.tenant, DonoID: dono, PaiID: pai,
		Nome: nome, ChaveIdempotencia: uuid(chave)})
	if err != nil {
		t.Fatal(err)
	}
	return p.ID
}

func novoItemLegislacao(t *testing.T, q *db.Queries, e escritorio, pasta, dono pgtype.UUID, chave byte) pgtype.UUID {
	t.Helper()
	id, err := q.CriarItemBiblioteca(t.Context(), db.CriarItemBibliotecaParams{TenantID: e.tenant, PastaID: pasta,
		Tipo: "legislacao", Nome: "Art. 186", Norma: texto("CC"), Numero: texto("186"), DonoID: dono,
		ChaveIdempotencia: uuid(chave)})
	if err != nil {
		t.Fatal(err)
	}
	return id
}


func permissaoItem(t *testing.T, q *db.Queries, e escritorio, usuario, item pgtype.UUID) string {
	t.Helper()
	r, err := q.PermissaoItemBiblioteca(t.Context(), db.PermissaoItemBibliotecaParams{TenantID: e.tenant, UsuarioID: usuario, ID: item})
	if errors.Is(err, pgx.ErrNoRows) {
		return ""
	} else if err != nil {
		t.Fatal(err)
	}
	return r.Permissao
}

func TestBibliotecaCompartilhamentoHerdado(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	ver, editar, fora := novoUsuario(t, tx, a.tenant), novoUsuario(t, tx, a.tenant), novoUsuario(t, tx, a.tenant)
	raiz := novaPasta(t, q, a, a.usuario, pgtype.UUID{}, "Contratos", 1)
	sub := novaPasta(t, q, a, a.usuario, raiz, "2026", 2)
	item := novoItemLegislacao(t, q, a, sub, a.usuario, 3)
	_, err := q.InserirCompartilhamentos(t.Context(), db.InserirCompartilhamentosParams{TenantID: a.tenant, PastaID: raiz,
		UsuarioIds: []pgtype.UUID{ver, editar}, Permissoes: []string{"ver", "editar"}})
	if err != nil {
		t.Fatal(err)
	}
	for usuario, quer := range map[pgtype.UUID]string{a.usuario: "dono", ver: "ver", editar: "editar", fora: ""} {
		if got := permissaoItem(t, q, a, usuario, item); got != quer {
			t.Errorf("item na subpasta: quer %q, veio %q", quer, got)
		}
	}
	if l, _ := q.ListarPastasBiblioteca(t.Context(), db.ListarPastasBibliotecaParams{TenantID: a.tenant, UsuarioID: fora}); len(l) != 0 {
		t.Errorf("sem compartilhamento viu %d pastas", len(l))
	}
	l, err := q.ListarItensBiblioteca(t.Context(), db.ListarItensBibliotecaParams{TenantID: a.tenant, UsuarioID: ver, Q: texto("art")})
	if err != nil || len(l) != 1 || l[0].Permissao != "ver" {
		t.Errorf("busca de quem vê: %+v %v", l, err)
	}
	// O item compartilhado sozinho com a equipe aparece para quem não vê a pasta.
	if _, err := q.InserirCompartilhamentos(t.Context(), db.InserirCompartilhamentosParams{TenantID: a.tenant, ItemID: item,
		UsuarioIds: []pgtype.UUID{{}}, Permissoes: []string{"ver"}}); err != nil {
		t.Fatal(err)
	}
	if got := permissaoItem(t, q, a, fora, item); got != "ver" {
		t.Errorf("item com a equipe: %q", got)
	}
	if d, err := q.PastaDescendeDe(t.Context(), db.PastaDescendeDeParams{TenantID: a.tenant, ID: sub, AncestralID: raiz}); err != nil || !d {
		t.Errorf("subpasta sob a raiz: %v %v", d, err)
	}
}

func TestBibliotecaIsolamentoDeTenant(t *testing.T) {
	tx, a, b := prepararTx(t)
	q := db.New(tx)
	pasta := novaPasta(t, q, a, a.usuario, pgtype.UUID{}, "Minha", 1)
	item := novoItemLegislacao(t, q, a, pasta, a.usuario, 2)
	if _, err := q.InserirCompartilhamentos(t.Context(), db.InserirCompartilhamentosParams{TenantID: a.tenant, PastaID: pasta,
		UsuarioIds: []pgtype.UUID{{}}, Permissoes: []string{"editar"}}); err != nil {
		t.Fatal(err)
	}
	be := escritorio{tenant: b.tenant}
	if got := permissaoItem(t, q, be, b.usuario, item); got != "" {
		t.Errorf("tenant B achou item do A: %q", got)
	}
	if _, err := q.PermissaoPastaBiblioteca(t.Context(), db.PermissaoPastaBibliotecaParams{TenantID: b.tenant, UsuarioID: b.usuario, ID: pasta}); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("tenant B achou pasta do A: %v", err)
	}
	if l, _ := q.ListarItensBiblioteca(t.Context(), db.ListarItensBibliotecaParams{TenantID: b.tenant, UsuarioID: b.usuario}); len(l) != 0 {
		t.Errorf("tenant B listou %d itens", len(l))
	}
	if n, _ := q.ApagarItemBiblioteca(t.Context(), db.ApagarItemBibliotecaParams{TenantID: b.tenant, ID: item}); n != 0 {
		t.Errorf("tenant B apagou item do A")
	}
	cases := map[string]func(q *db.Queries) error{
		"pasta de outro tenant": func(q *db.Queries) error {
			_, err := q.CriarItemBiblioteca(t.Context(), db.CriarItemBibliotecaParams{TenantID: b.tenant, PastaID: pasta,
				Tipo: "legislacao", Nome: "x", Norma: texto("CC"), Numero: texto("1"), ChaveIdempotencia: uuid(9)})
			return err
		},
		"compartilhar com usuário de outro tenant": func(q *db.Queries) error {
			_, err := q.InserirCompartilhamentos(t.Context(), db.InserirCompartilhamentosParams{TenantID: a.tenant,
				PastaID: pasta, UsuarioIds: []pgtype.UUID{b.usuario}, Permissoes: []string{"ver"}})
			return err
		},
	}
	for nome, f := range cases {
		if cod := violacao(t, tx, f); cod != "23503" {
			t.Errorf("%s: 23503, veio %q", nome, cod)
		}
	}
}

func TestBibliotecaReferenciaPorTipo(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	pasta := novaPasta(t, q, a, a.usuario, pgtype.UUID{}, "P", 1)
	arq, err := q.CriarArquivo(t.Context(), db.CriarArquivoParams{TenantID: a.tenant, Tipo: "biblioteca", NomeArquivo: "d.pdf",
		Mime: "application/pdf", Tamanho: 1, Sha256: "s", CriadoPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]db.CriarItemBibliotecaParams{
		"documento sem arquivo":     {Tipo: "documento", Norma: texto("CC"), Numero: texto("1")},
		"legislacao sem número":     {Tipo: "legislacao", Norma: texto("CC")},
		"modelo com arquivo":        {Tipo: "modelo", ArquivoID: arq.ID},
		"peca com arquivo e artigo": {Tipo: "peca", ArquivoID: arq.ID, Norma: texto("CC"), Numero: texto("1")},
	}
	for nome, p := range cases {
		p.TenantID, p.PastaID, p.Nome, p.ChaveIdempotencia = a.tenant, pasta, "x", uuid(5)
		if cod := violacao(t, tx, func(q *db.Queries) error { _, err := q.CriarItemBiblioteca(t.Context(), p); return err }); cod != "23514" {
			t.Errorf("%s: 23514, veio %q", nome, cod)
		}
	}
	doc, err := q.CriarItemBiblioteca(t.Context(), db.CriarItemBibliotecaParams{TenantID: a.tenant, PastaID: pasta,
		Tipo: "documento", Nome: "Contrato", ArquivoID: arq.ID, DonoID: a.usuario, ChaveIdempotencia: uuid(6)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), `UPDATE arquivos_minuta SET estado = 'pronto', texto = 'cláusula' WHERE id = $1`, arq.ID); err != nil {
		t.Fatal(err)
	}
	ts, err := q.ListarTextosBiblioteca(t.Context(), db.ListarTextosBibliotecaParams{TenantID: a.tenant, Ids: []pgtype.UUID{doc}})
	if err != nil || len(ts) != 1 || ts[0].Texto != "cláusula" {
		t.Errorf("texto do item pronto: %+v %v", ts, err)
	}
}

func TestPastaComConteudoNaoApaga(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	raiz := novaPasta(t, q, a, a.usuario, pgtype.UUID{}, "Raiz", 1)
	sub := novaPasta(t, q, a, a.usuario, raiz, "Sub", 2)
	item := novoItemLegislacao(t, q, a, sub, a.usuario, 3)
	for nome, id := range map[string]pgtype.UUID{"com subpasta": raiz, "com item": sub} {
		if n, err := q.ApagarPastaBibliotecaVazia(t.Context(), db.ApagarPastaBibliotecaVaziaParams{TenantID: a.tenant, ID: id}); err != nil || n != 0 {
			t.Errorf("pasta %s apagou: %d %v", nome, n, err)
		}
	}
	if _, err := q.ApagarItemBiblioteca(t.Context(), db.ApagarItemBibliotecaParams{TenantID: a.tenant, ID: item}); err != nil {
		t.Fatal(err)
	}
	if n, err := q.ApagarPastaBibliotecaVazia(t.Context(), db.ApagarPastaBibliotecaVaziaParams{TenantID: a.tenant, ID: sub}); err != nil || n != 1 {
		t.Errorf("pasta vazia não apagou: %d %v", n, err)
	}
	if cod := violacao(t, tx, func(q *db.Queries) error {
		_, err := q.CriarPastaBiblioteca(t.Context(), db.CriarPastaBibliotecaParams{TenantID: a.tenant, DonoID: a.usuario,
			Nome: "Raiz", ChaveIdempotencia: uuid(9)})
		return err
	}); cod != "23505" {
		t.Errorf("nome repetido no mesmo pai: 23505, veio %q", cod)
	}
}

func TestPastaModelosDoEscritorio(t *testing.T) {
	tx, a, _ := prepararTx(t)
	q := db.New(tx)
	colega := novoUsuario(t, tx, a.tenant)
	p1, err := q.GarantirPastaModelos(t.Context(), a.tenant)
	if err != nil {
		t.Fatal(err)
	}
	if p2, err := q.GarantirPastaModelos(t.Context(), a.tenant); err != nil || p2 != p1 {
		t.Errorf("repetir devolve a mesma: %v %v", p2, err)
	}
	arq, err := q.CriarArquivo(t.Context(), db.CriarArquivoParams{TenantID: a.tenant, Tipo: "modelo", NomeArquivo: "m.docx",
		Mime: "application/msword", Tamanho: 1, Sha256: "m", CriadoPor: a.usuario})
	if err != nil {
		t.Fatal(err)
	}
	m, err := q.CriarModelo(t.Context(), db.CriarModeloParams{TenantID: a.tenant, Nome: "Inicial", ArquivoID: arq.ID})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := q.CriarItemModeloBiblioteca(t.Context(), db.CriarItemModeloBibliotecaParams{TenantID: a.tenant, PastaID: p1,
			ModeloID: m.ID, Nome: m.Nome}); err != nil {
			t.Fatal(err)
		}
	}
	l, err := q.ListarItensBiblioteca(t.Context(), db.ListarItensBibliotecaParams{TenantID: a.tenant, UsuarioID: colega, PastaID: p1})
	if err != nil || len(l) != 1 || l[0].Permissao != "ver" {
		t.Errorf("equipe vê o modelo uma vez: %+v %v", l, err)
	}
	if _, err := q.DesativarModelo(t.Context(), db.DesativarModeloParams{TenantID: a.tenant, ID: m.ID}); err != nil {
		t.Fatal(err)
	}
	if l, _ := q.ListarItensBiblioteca(t.Context(), db.ListarItensBibliotecaParams{TenantID: a.tenant, UsuarioID: colega}); len(l) != 0 {
		t.Errorf("modelo desativado ainda aparece")
	}
}
