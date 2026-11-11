package contato

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, cenários 11, 14, 23 e 29a do lado do contato.

const (
	cpfDeTeste  = "529.982.247-25"
	outroCPFOK  = "111.444.777-35"
	digitosTest = "52998224725"
)

func chaveDeTeste(t *testing.T) ChaveCPF {
	t.Helper()
	k, err := NovaChaveCPF(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("c"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestCPFValido(t *testing.T) {
	casos := map[string]bool{
		cpfDeTeste: true, digitosTest: true, " 111 444 777 35 ": true, "123.456.789-09": true,
		"529.982.247-24": false, "11111111111": false, "5299822472": false, "529982247250": false,
		"52998224a25": false, "": false, "529/982/247-25": false,
	}
	for cpf, quero := range casos {
		if got := CPFValido(cpf); got != quero {
			t.Errorf("CPFValido(%q) = %v, quero %v", cpf, got, quero)
		}
	}
}

func TestHMAC_MesmoCPFComOuSemPontuacaoEDiferentePorTenant(t *testing.T) {
	k := chaveDeTeste(t)
	a, b := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}, pgtype.UUID{Bytes: [16]byte{2}, Valid: true}
	com, err1 := k.HMAC(a, cpfDeTeste)
	sem, err2 := k.HMAC(a, digitosTest)
	outro, err3 := k.HMAC(a, outroCPFOK)
	deB, err4 := k.HMAC(b, cpfDeTeste)
	if err := errors.Join(err1, err2, err3, err4); err != nil || !bytes.Equal(com, sem) || bytes.Equal(com, outro) || len(com) != 32 {
		t.Errorf("HMAC: com=%x sem=%x outro=%x (%v)", com, sem, outro, err)
	}
	if bytes.Equal(com, deB) {
		t.Error("o mesmo CPF deu o mesmo HMAC em dois escritórios; o tenant tem de entrar na mensagem")
	}
	if _, err := k.HMAC(a, "123"); !errors.Is(err, ErrCPFInvalido) {
		t.Errorf("HMAC de CPF inválido = %v, quero ErrCPFInvalido", err)
	}
}

func TestNovaChaveCPF(t *testing.T) {
	if k, err := NovaChaveCPF(""); err != nil || len(k.chave) != 0 {
		t.Errorf("vazia = %v, %v; quero chave zero sem erro", k, err)
	}
	if _, err := NovaChaveCPF("não é base64"); err == nil {
		t.Error("base64 inválido = nil, quero erro")
	}
	if _, err := NovaChaveCPF(base64.StdEncoding.EncodeToString([]byte("curta"))); err == nil {
		t.Error("chave de 5 bytes = nil, quero erro")
	}
	if _, err := DefinirCPF(t.Context(), nil, ChaveCPF{}, pgtype.UUID{}, pgtype.UUID{}, cpfDeTeste); !errors.Is(err, ErrSemChaveCPF) {
		t.Errorf("gravar sem chave = %v, quero ErrSemChaveCPF", err)
	}
}

type escritorioCPF struct {
	pool   *pgxpool.Pool
	tenant pgtype.UUID
}

func novoEscritorioCPF(t *testing.T, pool *pgxpool.Pool) escritorioCPF {
	t.Helper()
	e := escritorioCPF{pool: pool}
	if err := pool.QueryRow(t.Context(), `INSERT INTO tenants (nome) VALUES ('Escritório de teste') RETURNING id`).Scan(&e.tenant); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e escritorioCPF) contato(t *testing.T, numero string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := e.pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', $2, 'Ana') RETURNING id`, e.tenant, numero).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func putCPF(t *testing.T, h http.Handler, token string, contato pgtype.UUID, corpo string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/v1/contatos/"+contato.String()+"/cpf", strings.NewReader(corpo))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestDefinirCPF_RotaGuardaSoHMACEFinal(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorioCPF(t, pool), novoEscritorioCPF(t, pool)
	contato := a.contato(t, "5511980260001")
	s := sessoesFalsas{
		"ana":     {TenantID: a.tenant, Papel: sessao.Atendente},
		"de-fora": {TenantID: b.tenant, Papel: sessao.Admin},
	}
	h := servidor.New(pool, "teste", RotasCPF(s, pool, chaveDeTeste(t))...)
	corpo := `{"cpf":"` + cpfDeTeste + `"}`
	for _, c := range []struct {
		token, corpo string
		quero        int
	}{
		{"", corpo, 401}, {"de-fora", corpo, 404}, {"ana", `{"cpf":"529.982.247-24"}`, 400},
		{"ana", `{"cpf":"` + cpfDeTeste + `","nome":"x"}`, 400}, {"ana", `{"cpf":"` + strings.Repeat("1", 300) + `"}`, 413},
	} {
		if st, _ := putCPF(t, h, c.token, contato, c.corpo); st != c.quero {
			t.Errorf("PUT como %q com %.40s = %d, quero %d", c.token, c.corpo, st, c.quero)
		}
	}
	st, resp := putCPF(t, h, "ana", contato, corpo)
	if st != http.StatusOK || strings.TrimSpace(resp) != `{"cpfFinal":"25"}` || strings.Contains(resp, digitosTest) {
		t.Fatalf("PUT = %d %s, quero 200 só com o final 25", st, resp)
	}
	var hash []byte
	var final string
	if err := pool.QueryRow(t.Context(), `SELECT cpf_hash, cpf_final FROM contatos WHERE id = $1`, contato).Scan(&hash, &final); err != nil {
		t.Fatal(err)
	}
	if final != "25" || len(hash) != 32 || bytes.Contains(hash, []byte(digitosTest)) {
		t.Errorf("gravado: final=%q hash de %d bytes; quero 25 e HMAC de 32 bytes sem o CPF puro", final, len(hash))
	}
}

func TestProcurarPeloCPF_SoNoTenantESemChutar(t *testing.T) {
	pool := testebanco.Pool(t)
	ctx, k := t.Context(), chaveDeTeste(t)
	a, b := novoEscritorioCPF(t, pool), novoEscritorioCPF(t, pool)
	ana, outroCanal := a.contato(t, "5511980260002"), a.contato(t, "5511980260003")
	if _, err := DefinirCPF(ctx, pool, k, a.tenant, ana, cpfDeTeste); err != nil {
		t.Fatal(err)
	}
	if _, err := DefinirCPF(ctx, pool, k, b.tenant, ana, cpfDeTeste); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("B gravando CPF no contato de A = %v, quero ErrNaoEncontrado", err)
	}
	if id, err := PeloCPF(ctx, pool, k, a.tenant, cpfDeTeste); err != nil || id != ana {
		t.Errorf("PeloCPF em A = %v, %v; quero o contato", id, err)
	}
	if _, err := PeloCPF(ctx, pool, k, b.tenant, cpfDeTeste); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("PeloCPF em B = %v, quero ErrNaoEncontrado", err)
	}
	if _, err := DefinirCPF(ctx, pool, k, a.tenant, outroCanal, cpfDeTeste); err != nil {
		t.Fatal(err)
	}
	if _, err := PeloCPF(ctx, pool, k, a.tenant, cpfDeTeste); !errors.Is(err, ErrNaoEncontrado) {
		t.Errorf("dois contatos com o CPF = %v, quero ErrNaoEncontrado (não chuta)", err)
	}
}
