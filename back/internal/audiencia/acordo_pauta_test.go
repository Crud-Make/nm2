package audiencia

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/cifra"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 033-C (itens 21 a 23) e 033-D (itens 25 e 26).

func acordoDe(t *testing.T, corpo string) Acordo {
	t.Helper()
	var a Acordo
	if err := json.Unmarshal([]byte(corpo), &a); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAcordo_Validar(t *testing.T) {
	casos := map[string]string{
		`{"valorMinimo": 5000, "valorMaximo": 12000.5}`: "",
		`{"valorMinimo": null, "valorMaximo": null}`:    "",
		`{"valorMinimo": 100, "valorMaximo": 100}`:      "",
		`{"valorMinimo": 12000, "valorMaximo": 5000}`:   tituloMinimoAcimaDoMaximo,
		`{"valorMinimo": -1, "valorMaximo": 10}`:        "Valor do acordo inválido: nunca negativo e com até 2 casas",
		`{"valorMinimo": 1.555, "valorMaximo": 10}`:     "Valor do acordo inválido: nunca negativo e com até 2 casas",
		`{"valorMinimo": 1e15, "valorMaximo": 1e15}`:    "Valor do acordo inválido: nunca negativo e com até 2 casas",
		`{"valorMinimo": 1.50, "valorMaximo": 1.5000}`:  "",
	}
	for corpo, quer := range casos {
		if got := acordoDe(t, corpo).validar(); got != quer {
			t.Errorf("%s: %q, quer %q", corpo, got, quer)
		}
	}
}

func TestPosAudiencia_PrazoInvalido(t *testing.T) {
	ruim := "31/12/2026"
	if _, titulo := (PosAudiencia{PrazoProximaProvidencia: &ruim}).validar(); titulo == "" {
		t.Fatal("prazo fora de AAAA-MM-DD passou")
	}
}

func TestPauta_SoPDFPeloConteudo(t *testing.T) {
	e := EnvioPauta{Sistema: "PJe", Mes: "2026-11", NomeArquivo: "pauta.pdf", PDF: []byte("PK\x03\x04 não é pdf")}
	if _, err := e.validar(); !errors.Is(err, ErrPautaInvalida) {
		t.Fatalf("zip com nome .pdf: %v", err)
	}
	e.PDF = make([]byte, PautaMaxima+1)
	if _, err := e.validar(); !errors.Is(err, ErrPautaGrande) {
		t.Fatalf("grande: %v", err)
	}
	e.PDF, e.Sistema = []byte("%PDF-1.7"), " "
	if _, err := e.validar(); !errors.Is(err, ErrPautaInvalida) {
		t.Fatalf("sem sistema: %v", err)
	}
}

func TestAcordoEPos_ContraOBanco(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	aud := criarComBarema(t, pool, a, "")
	acordo := acordoDe(t, `{"possuiProposta": true, "valorMinimo": 5000, "valorMaximo": 12000.5}`)
	if _, err := SalvarAcordo(t.Context(), pool, b.tenant, aud.ID, acordo); !errors.Is(err, ErrNaoEncontrada) {
		t.Fatalf("B gravou o acordo de A: %v", err)
	}
	if _, err := SalvarAcordo(t.Context(), pool, a.tenant, aud.ID, acordoDe(t, `{"valorMinimo": 9, "valorMaximo": 1}`)); !errors.Is(err, ErrMinimoAcimaDoMaximo) {
		t.Fatalf("mín > máx: %v", err)
	}
	if _, err := SalvarAcordo(t.Context(), pool, a.tenant, aud.ID, acordo); err != nil {
		t.Fatal(err)
	}
	houve := true
	if _, err := SalvarPosAudiencia(t.Context(), pool, a.tenant, aud.ID, PosAudiencia{HouveAcordo: &houve}, pgtype.Date{}); err != nil {
		t.Fatal(err)
	}
	d, err := Ver(t.Context(), pool, a.tenant, aud.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != "agendada" || d.PosAudiencia.HouveAcordo == nil || d.Acordo.PossuiProposta == nil {
		t.Fatalf("status %s, pós %+v, acordo %+v: o pós não muda o status e os dois voltam no detalhe", d.Status, d.PosAudiencia, d.Acordo)
	}
}

func TestPautas_ImportarRepetirETenant(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	c, err := cifra.New(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("k"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	p, err := NovoPautas(pool, c, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := EnvioPauta{Sistema: "PJe", Mes: "2026-11", NomeArquivo: "pauta.pdf", PDF: []byte("%PDF-1.7 pauta")}
	quem := sessao.Identidade{TenantID: a.tenant, UsuarioID: a.usuario}
	chave := "0193a0b0-0000-7000-8000-000000000001"
	um, err := p.Importar(t.Context(), quem, chave, e)
	if err != nil {
		t.Fatal(err)
	}
	dois, err := p.Importar(t.Context(), quem, chave, e)
	if err != nil || dois.ID != um.ID || um.Status != "aguardando_leitura" || um.MesReferencia != "2026-11-01" {
		t.Fatalf("repetir a chave: %+v %+v %v", um, dois, err)
	}
	if itens, err := p.ListarPautas(t.Context(), b.tenant); err != nil || len(itens) != 0 {
		t.Fatalf("B viu pauta de A: %v %v", itens, err)
	}
	if itens, err := p.ListarPautas(t.Context(), a.tenant); err != nil || len(itens) != 1 {
		t.Fatalf("A: %v %v", itens, err)
	}
}
