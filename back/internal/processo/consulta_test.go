package processo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, cenários 15, 17, 18 e 23 pela rota GET /v1/conversas/{id}/processos.

func TestNumeroFinal(t *testing.T) {
	for numero, quero := range map[string]string{"00012345620268260100": "1234", "123": ""} {
		if got := NumeroFinal(numero); got != quero {
			t.Errorf("NumeroFinal(%q) = %q, quero %q", numero, got, quero)
		}
	}
}

// conversaComProcessos grava uma conversa do contato e liga a ele um processo ativo, um arquivado e um em segredo.
func conversaComProcessos(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var conv pgtype.UUID
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		contatoID, err := contato.Garantir(t.Context(), tx, contato.Dados{TenantID: tenant, Canal: "whatsapp", IDExterno: "5511960260001"})
		if err != nil {
			return err
		}
		r, err := conversa.RegistrarRecebida(t.Context(), tx, conversa.Mensagem{TenantID: tenant, ContatoID: contatoID,
			Canal: "whatsapp", IDExterno: "wamid.consulta", Tipo: "text", Previa: "oi", Conteudo: []byte(`{}`), EnviadaEm: time.Now()})
		if err != nil {
			return err
		}
		conv = r.ConversaID
		_, err = tx.Exec(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por, situacao, segredo_justica)
			VALUES ($1, '00012345620268260100', $2, 'equipe', 'ativo', false), ($1, '00056785620268260100', $2, 'equipe', 'arquivado', false),
			($1, '00099995620268260100', $2, 'equipe', 'ativo', true)`, tenant, contatoID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func TestConsultarProcessos_Rota(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoTenant(t, pool), novoTenant(t, pool)
	conv := conversaComProcessos(t, pool, a)
	s := sessoesFalsas{"ana": {TenantID: a, Papel: sessao.Atendente}, "de-fora": {TenantID: b, Papel: sessao.Admin}}
	h := servidor.New(pool, "teste", RotasConsulta(s, pool)...)
	get := func(token string) (int, []byte) {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/conversas/"+conv.String()+"/processos", nil)
		if token != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.Bytes()
	}
	for token, quero := range map[string]int{"": 401, "de-fora": 404, "ana": 403} {
		if st, _ := get(token); st != quero {
			t.Errorf("GET como %q sem CPF confirmado = %d, quero %d", token, st, quero)
		}
	}
	if _, err := pool.Exec(t.Context(), `UPDATE conversas SET cpf_confirmado_ate = now() + interval '1 day' WHERE id = $1`, conv); err != nil {
		t.Fatal(err)
	}
	if st, _ := get("de-fora"); st != http.StatusNotFound {
		t.Errorf("B com a conversa de A confirmada = %d, quero 404", st)
	}
	st, corpo := get("ana")
	var resp struct{ Itens []DoCliente }
	if err := json.Unmarshal(corpo, &resp); st != http.StatusOK || err != nil {
		t.Fatalf("GET confirmado = %d %s", st, corpo)
	}
	situacoes := map[string]string{}
	for _, p := range resp.Itens {
		situacoes[p.NumeroFinal] = p.Situacao
	}
	if len(situacoes) != 2 || situacoes["1234"] != "ativo" || situacoes["5678"] != "arquivado" {
		t.Errorf("itens = %+v, quero o ativo e o arquivado, sem o de segredo", resp.Itens)
	}
}
