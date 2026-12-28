package evolution

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// usos lê o que ficou guardado do celular: o telefone e a hora (unix).
func (c cenario) usos(t *testing.T) map[string]int64 {
	t.Helper()
	linhas, err := c.m.pool.Query(t.Context(), `SELECT telefone, extract(epoch FROM usado_em)::bigint FROM evolution_uso_celular WHERE tenant_id = $1`, c.tenant)
	if err != nil {
		t.Fatal(err)
	}
	usos := map[string]int64{}
	var fone string
	var em int64
	if _, err := pgx.ForEachRow(linhas, []any{&fone, &em}, func() error { usos[fone] = em; return nil }); err != nil {
		t.Fatal(err)
	}
	return usos
}

func (c cenario) eco(t *testing.T, id, jid, texto string, em int64) {
	t.Helper()
	corpo := upsert(id, jid, true)
	dados := corpo["data"].(map[string]any)
	dados["message"], dados["messageTimestamp"] = map[string]any{"conversation": texto}, em
	if code := c.postar(t, c.segredo, corpo); code != http.StatusOK {
		t.Fatalf("eco %s: %d", id, code)
	}
}

// Spec 068, item 2: uma linha por telefone, com ou sem o 9º dígito, e o aviso atrasado não apaga o uso mais novo.
func TestUsoDoCelular_UmaLinhaPorTelefone(t *testing.T) {
	a, b := novoCenario(t, ""), novoCenario(t, "")
	a.eco(t, "C1", "5511999990000@s.whatsapp.net", "bom dia", 1700000100)
	a.eco(t, "C2", "551199990000@s.whatsapp.net", "tudo certo?", 1700000300)
	a.eco(t, "C3", "5511999990000@s.whatsapp.net", "atrasada", 1700000200)
	if usos := a.usos(t); len(usos) != 1 || usos["551199990000"] != 1700000300 {
		t.Errorf("usos = %v, quero uma linha com a hora mais nova", usos)
	}
	if n := a.mensagens(t); n != 0 {
		t.Errorf("a mensagem do celular foi gravada: %d linhas", n)
	}
	if usos := b.usos(t); len(usos) != 0 {
		t.Errorf("o uso vazou para outro escritório: %v", usos)
	}
}

// O que o NM 2.0 mandou volta pelo mesmo aviso e não é uso do celular, mesmo antes de o id do envio ser gravado.
func TestUsoDoCelular_EnvioNossoNaoConta(t *testing.T) {
	const jid = "5511999990000@s.whatsapp.net"
	c := novoCenario(t, "")
	if code := c.postar(t, c.segredo, upsert("B1", jid, false)); code != http.StatusOK {
		t.Fatalf("recebida: %d", code)
	}
	saida := func(id pgtype.Text, status, texto string) {
		t.Helper()
		_, err := c.m.pool.Exec(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em, autor)
			SELECT tenant_id, id, canal, $2, 'saida', 'text', jsonb_build_object('text', $4::text), $3, now(), 'ia' FROM conversas WHERE tenant_id = $1`,
			c.tenant, id, status, texto)
		if err != nil {
			t.Fatal(err)
		}
	}
	saida(pgtype.Text{String: "S1", Valid: true}, "enviada", "gravada com id")
	saida(pgtype.Text{}, "enviando", "ainda sem id")
	c.eco(t, "S1", jid, "gravada com id", 1700000100)
	c.eco(t, "S2", "551199990000@s.whatsapp.net", "ainda sem id", 1700000200)
	if usos := c.usos(t); len(usos) != 0 {
		t.Fatalf("o envio do sistema contou como celular: %v", usos)
	}
	c.eco(t, "S3", jid, "escrita no celular", 1700000300)
	if usos := c.usos(t); usos["551199990000"] != 1700000300 {
		t.Errorf("usos = %v, quero a escrita no celular", usos)
	}
}
