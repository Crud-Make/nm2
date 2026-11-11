package main

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/agenda"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/whatsapp"
)

// metaFalsa guarda o que a confirmação mandou ao canal.
type metaFalsa struct {
	mu     sync.Mutex
	envios []conversa.Envio
}

func (m *metaFalsa) Enviar(_ context.Context, _ pgtype.UUID, e conversa.Envio) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.envios = append(m.envios, e)
	return "wamid.teste", nil
}

// novaConfirmacao cria escritório, número, contato e conversa com a janela aberta ou fechada.
func novaConfirmacao(t *testing.T, pool *pgxpool.Pool, janelaAberta bool) agenda.Confirmacao {
	t.Helper()
	c := agenda.Confirmacao{Texto: "Prontinho!", Template: "confirma_agenda", Valores: map[string]string{}}
	err := pool.QueryRow(t.Context(), `
		WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id),
		n AS (INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
			SELECT id, 'waba', uuidv7()::text, uuidv7()::text::bytea, uuidv7()::text::bytea FROM t RETURNING tenant_id, id),
		ct AS (INSERT INTO contatos (tenant_id, canal, id_externo) SELECT tenant_id, 'whatsapp', '5511900000047' FROM n RETURNING tenant_id, id),
		v AS (INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, canal_whatsapp_id, janela_aberta_ate)
			SELECT ct.tenant_id, ct.id, 'whatsapp', now(), n.id, now() + CASE WHEN $1 THEN interval '1 hour' ELSE interval '-1 hour' END
			FROM ct, n RETURNING tenant_id, id)
		SELECT tenant_id, id, uuidv7() FROM v`, janelaAberta).Scan(&c.TenantID, &c.ConversaID, &c.Chave)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func confirmadorDeTeste(pool *pgxpool.Pool) (confirmadorAgenda, *metaFalsa) {
	m := &metaFalsa{}
	conversas := conversa.New(pool, nil)
	conversas.RotasEnvio(nil, map[string]conversa.Enviador{"whatsapp": m})
	return confirmadorAgenda{pool: pool, conversas: conversas, templates: whatsapp.NovoTemplates(pool, nil)}, m
}

// Spec 047, cenário 6: texto dentro da janela, template fora dela, e sem template a recusa que vira nota.
func TestConfirmadorAgenda_JanelaETemplate(t *testing.T) {
	pool := testebanco.Pool(t)
	conf, meta := confirmadorDeTeste(pool)

	if err := conf.Confirmar(t.Context(), novaConfirmacao(t, pool, true)); err != nil {
		t.Fatal(err)
	}
	if len(meta.envios) != 1 || meta.envios[0].Template != nil || meta.envios[0].Texto != "Prontinho!" {
		t.Errorf("na janela = %+v, quero o texto", meta.envios)
	}

	fora := novaConfirmacao(t, pool, false)
	fora.Template = ""
	_, recusou := errors.AsType[*agenda.ConfirmacaoRecusadaError](conf.Confirmar(t.Context(), fora))
	if !recusou {
		t.Error("fora da janela sem template devia ser recusa")
	}

	com := novaConfirmacao(t, pool, false)
	_, err := pool.Exec(t.Context(), `INSERT INTO templates_whatsapp (tenant_id, waba_id, meta_id, nome, idioma, categoria,
		situacao, componentes, contrato_hash) VALUES ($1, 'waba', 'm1', 'confirma_agenda', 'pt_BR', 'utilidade', 'aprovado',
		'{"components":[{"type":"BODY","text":"Marcado para {{1}}"}]}', 'h')`, com.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	if err := conf.Confirmar(t.Context(), com); err != nil {
		t.Fatal(err)
	}
	if len(meta.envios) != 2 || meta.envios[1].Template == nil || meta.envios[1].Template.Nome != "confirma_agenda" {
		t.Errorf("fora da janela = %+v, quero o template", meta.envios)
	}
}
