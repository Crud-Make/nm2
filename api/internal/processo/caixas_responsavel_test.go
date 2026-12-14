package processo

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Spec 069: a caixa por onde o aviso chegou dá o responsável e o filtro; o encaminhamento acha a caixa pelo remetente.

func TestCaixaDoRemetente(t *testing.T) {
	ligada, desligada := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
	caixas := map[string]caixaLida{
		"dra.ana@gmail.com":    {id: ligada, ativa: true},
		"dr.bruno@outlook.com": {id: desligada, ativa: false},
	}
	for _, c := range []struct {
		nome    string
		origens []string
		id      pgtype.UUID
		aceita  bool
	}{
		{"remetente da caixa, com caixa e espaço", []string{" Dra.Ana@Gmail.com "}, ligada, true},
		{"From do tribunal e caixa no X-Forwarded-For", []string{"intimacao@tjsp.jus.br", "dra.ana@gmail.com"}, ligada, true},
		{"caixa desligada é ignorada", []string{"dr.bruno@outlook.com"}, desligada, false},
		{"sem caixa segue sem dono", []string{"intimacao@tjsp.jus.br"}, pgtype.UUID{}, true},
	} {
		t.Run(c.nome, func(t *testing.T) {
			id, aceita := caixaDoRemetente(caixas, c.origens...)
			if id != c.id || aceita != c.aceita {
				t.Fatalf("caixaDoRemetente = %v, %v; quer %v, %v", id, aceita, c.id, c.aceita)
			}
		})
	}
}

func TestFiltroCaixaID(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/v1/movimentacoes?caixaId=nao-e-uuid", nil)
	if _, err := filtroDaCaixa(r); err == nil {
		t.Fatal("caixaId inválido passou")
	}
	r = httptest.NewRequest(http.MethodGet, "/v1/movimentacoes?caixaId=0190f0a0-0000-7000-8000-000000000001", nil)
	f, err := filtroDaCaixa(r)
	if err != nil || !f.CaixaID.Valid {
		t.Fatalf("caixaId válido: %+v, %v", f.CaixaID, err)
	}
}

func TestCaixas_SemSessao401(t *testing.T) {
	for _, rt := range RotasCaixas(sessoesFalsas{}, nil) {
		w := httptest.NewRecorder()
		rt.Handler(w, httptest.NewRequest(rt.Metodo, "/v1/conexoes/outlook/caixas", nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s sem sessão = %d, quer 401", rt.Metodo, w.Code)
		}
	}
}

// Cenário 5: o responsável da caixa vence o advogado do cliente (aqui o processo nem tem cliente), o filtro por
// caixa recorta e outro escritório não vê nada.
func TestMovimentacao_ResponsavelDaCaixa(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	dra := novoUsuario(t, pool, a)
	caixa := caixaComResponsavel(t, pool, a, dra)
	gravarComCaixa(t, pool, a, caixa, "069-a-1")
	gravarComCaixa(t, pool, a, pgtype.UUID{}, "069-a-2")

	p, err := ListarMovimentacoes(t.Context(), pool, a, FiltroDaCaixa{CaixaID: caixa})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Itens) != 1 {
		t.Fatalf("filtro por caixa: %d itens, quer 1", len(p.Itens))
	}
	m := p.Itens[0]
	if m.Advogado == nil || m.Advogado.ID != dra || m.Advogado.Nome != "Ana" {
		t.Fatalf("advogado = %+v, quer o responsável da caixa", m.Advogado)
	}
	if m.Caixa == nil || m.Caixa.ID != caixa || m.Caixa.Nome != "Dra. Ana" {
		t.Fatalf("caixa = %+v", m.Caixa)
	}
	por, err := db.New(pool).MovimentacoesPorAdvogado(t.Context(), a)
	if err != nil {
		t.Fatal(err)
	}
	achou := false
	for _, l := range por {
		achou = achou || (l.AdvogadoID == dra && l.Total == 1)
	}
	if !achou {
		t.Fatalf("por advogado sem a responsável da caixa: %+v", por)
	}
	outro, err := ListarMovimentacoes(t.Context(), pool, b, FiltroDaCaixa{CaixaID: caixa})
	if err != nil || len(outro.Itens) != 0 {
		t.Fatalf("outro escritório viu %d itens (%v)", len(outro.Itens), err)
	}
	cs, err := ListarCaixas(t.Context(), pool, a)
	if err != nil || len(cs.Caixas) != 1 || cs.Caixas[0].ResponsavelNome != "Ana" || cs.Caixas[0].TotalRecebidas != 1 {
		t.Fatalf("caixas = %+v (%v)", cs, err)
	}
}

func caixaComResponsavel(t *testing.T, pool *pgxpool.Pool, tenant, responsavel pgtype.UUID) pgtype.UUID {
	t.Helper()
	id, err := db.New(pool).CriarCaixaMovimentacao(t.Context(), db.CriarCaixaMovimentacaoParams{
		TenantID: tenant, Nome: "Dra. Ana", EmailOrigem: "dra.ana@gmail.com", ResponsavelID: responsavel,
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func gravarComCaixa(t *testing.T, pool *pgxpool.Pool, tenant, caixa pgtype.UUID, emailID string) {
	t.Helper()
	q := db.New(pool)
	p, err := q.GarantirProcesso(t.Context(), db.GarantirProcessoParams{TenantID: tenant, NumeroCnj: cnjAleatorio(t)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = q.GravarMovimentacaoEmail(t.Context(), db.GravarMovimentacaoEmailParams{
		TenantID: tenant, ProcessoID: p.ID, EmailIDExterno: emailID, Remetente: "dra.ana@gmail.com",
		Assunto: "Intimação", Texto: "Juntada", RecebidoEm: pgtype.Timestamptz{Time: time.Now(), Valid: true}, CaixaID: caixa,
	})
	if err != nil {
		t.Fatal(err)
	}
}
