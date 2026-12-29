package acao

import (
	"context"
	"errors"
	"net"
	"net/url"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// metaFalsa guarda o que a Meta receberia; erro não nil faz a Meta recusar ou cair.
type metaFalsa struct {
	mu     sync.Mutex
	envios []conversa.Envio
	erro   error
}

func (f *metaFalsa) Enviar(_ context.Context, _ pgtype.UUID, e conversa.Envio) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.envios = append(f.envios, e)
	if f.erro != nil {
		return "", f.erro
	}
	return "wamid.falso", nil
}

func (f *metaFalsa) quantos() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.envios)
}

type modelosFalsos map[pgtype.UUID]conversa.Modelo

func (m modelosFalsos) Modelo(_ context.Context, _, id pgtype.UUID) (conversa.Modelo, error) {
	if x, ok := m[id]; ok {
		return x, nil
	}
	return conversa.Modelo{}, conversa.ErrModeloNaoEncontrado
}

// ambiente é um escritório com um contato "Maria Silva", a conversa com a janela aberta e o executor ligado à Meta falsa.
type ambiente struct {
	ex                        *Executor
	meta                      *metaFalsa
	modelos                   modelosFalsos
	tenant, contato, conversa pgtype.UUID
}

func novoAmbiente(t *testing.T) ambiente {
	t.Helper()
	pool := testebanco.Pool(t)
	ctx := t.Context()
	a := ambiente{meta: &metaFalsa{}, modelos: modelosFalsos{}}
	err := pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('Escritório') RETURNING id`).Scan(&a.tenant)
	if err == nil {
		err = pool.QueryRow(ctx, `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
			VALUES ($1, 'whatsapp', '5511999990000', 'Maria Silva') RETURNING id`, a.tenant).Scan(&a.contato)
	}
	if err == nil {
		err = pool.QueryRow(ctx, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, janela_aberta_ate)
			VALUES ($1, $2, 'whatsapp', now(), now() + interval '1 hour') RETURNING id`, a.tenant, a.contato).Scan(&a.conversa)
	}
	if err != nil {
		t.Fatal(err)
	}
	conversas := conversa.New(pool, nil)
	conversas.RotasEnvio(nil, map[string]conversa.Enviador{"whatsapp": a.meta})
	conversas.RotasEnvioTemplate(nil, a.modelos)
	a.ex = New(pool, conversas)
	return a
}

// contexto é uma execução nova da regra sobre a conversa do ambiente.
func (a ambiente) contexto(t *testing.T) Contexto {
	t.Helper()
	var execucao, regra pgtype.UUID
	if err := a.ex.pool.QueryRow(t.Context(), `SELECT uuidv7(), uuidv7()`).Scan(&execucao, &regra); err != nil {
		t.Fatal(err)
	}
	return Contexto{TenantID: a.tenant, RegraID: regra, ExecucaoID: execucao, ConversaID: a.conversa, ContatoID: a.contato, RegraNome: "Boas-vindas"}
}

func (a ambiente) sql(t *testing.T, comando string, args ...any) {
	t.Helper()
	if _, err := a.ex.pool.Exec(t.Context(), comando, args...); err != nil {
		t.Fatal(err)
	}
}

func (a ambiente) executar(t *testing.T, c Config) Resultado {
	t.Helper()
	r, err := a.ex.Executar(t.Context(), a.contexto(t), c)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (a ambiente) novoModelo(t *testing.T, situacao string, variaveis ...string) pgtype.UUID {
	t.Helper()
	id := a.contexto(t).ExecucaoID
	a.modelos[id] = conversa.Modelo{ID: id, Nome: "lembrete", Idioma: "pt_BR", Situacao: situacao,
		Texto: "Oi {{primeiro_nome}}", Variaveis: variaveis, Suportado: true}
	return id
}

func esperar(t *testing.T, r Resultado, status, motivo string) {
	t.Helper()
	if r.Status != status || r.Motivo != motivo {
		t.Errorf("resultado = %+v, quero %s/%s", r, status, motivo)
	}
}

// errMetaFora é o erro do net/http quando a conexão nem abre.
var errMetaFora = &url.Error{Op: "Post", Err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}}
