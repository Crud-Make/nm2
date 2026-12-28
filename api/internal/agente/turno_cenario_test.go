package agente

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// metaFalsa é o canal do WhatsApp no teste: guarda o que sairia para o cliente.
type metaFalsa struct {
	mu     sync.Mutex
	textos []string
	erros  []error // um por tentativa de envio, na ordem; nil ou sem mais nenhum, o envio sai
}

func (m *metaFalsa) Enviar(_ context.Context, _ pgtype.UUID, e conversa.Envio) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.erros) > 0 {
		err := m.erros[0]
		m.erros = m.erros[1:]
		if err != nil {
			return "", err
		}
	}
	m.textos = append(m.textos, e.Texto)
	return fmt.Sprintf("wamid.agente.%d", len(m.textos)), nil
}

func (m *metaFalsa) enviados() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.textos...)
}

// classificador é o modelo rápido dos vetos: devolve sempre o mesmo JSON.
type classificador struct{ json string }

func (c classificador) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{Texto: c.json}, nil
}

const semVeto = `{"promessaJuridica": false, "negaSerAutomatico": false}`

type cenario struct {
	pool           *pgxpool.Pool
	fila           *river.Client[pgx.Tx]
	tenant, numero pgtype.UUID
	meta           *metaFalsa
	modelo         *iateste.Falso
	turno          *Turno
}

// novoCenario cria um escritório com um número do WhatsApp e o Atendimento ligado.
func novoCenario(t *testing.T, roteiro ...iateste.Passo) *cenario {
	t.Helper()
	pool := testebanco.Pool(t)
	fila, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	c := &cenario{pool: pool, fila: fila, meta: &metaFalsa{}, modelo: iateste.Novo(roteiro...)}
	err = pool.QueryRow(t.Context(), `
		WITH t AS (INSERT INTO tenants (nome) VALUES ('Escritório do turno') RETURNING id)
		INSERT INTO canais_whatsapp (tenant_id, waba_id, phone_number_id, token_hash, verify_token_hash)
		SELECT id, 'waba', $1, $2, $3 FROM t RETURNING tenant_id, id`, aleatorio(t), aleatorio(t), aleatorio(t),
	).Scan(&c.tenant, &c.numero)
	if err != nil {
		t.Fatalf("criar escritório: %v", err)
	}
	c.emTx(t, func(tx pgx.Tx) error { return GarantirPapeis(t.Context(), tx, c.tenant, Nicho{}) })
	c.exec(t, `UPDATE agentes SET ligado = true WHERE tenant_id = $1 AND papel = 'atendimento'`, c.tenant)
	conversas := conversa.New(pool, nil)
	conversas.RotasEnvio(nil, map[string]conversa.Enviador{"whatsapp": c.meta, "evolution": c.meta})
	c.turno = NewTurno(Dependencias{Pool: pool, Modelo: c.modelo, Conversas: conversas})
	c.turno.vetos = NewVetos(classificador{semVeto})
	return c
}

func aleatorio(t *testing.T) string {
	t.Helper()
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func (c *cenario) emTx(t *testing.T, f func(pgx.Tx) error) {
	t.Helper()
	if err := pgx.BeginFunc(t.Context(), c.pool, f); err != nil {
		t.Fatal(err)
	}
}

func (c *cenario) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := c.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// receber faz o que o processar do webhook faz: grava a entrada e pede o turno na mesma transação.
func (c *cenario) receber(t *testing.T, cliente, texto string) pgtype.UUID {
	t.Helper()
	return c.receberTipo(t, cliente, "text", texto)
}

func (c *cenario) receberTipo(t *testing.T, cliente, tipo, texto string) pgtype.UUID {
	t.Helper()
	var conv pgtype.UUID
	corpo, err := json.Marshal(map[string]any{"type": tipo, "text": map[string]string{"body": texto}})
	if err != nil {
		t.Fatal(err)
	}
	c.emTx(t, func(tx pgx.Tx) error {
		contatoID, err := contato.Garantir(t.Context(), tx, contato.Dados{TenantID: c.tenant, Canal: "whatsapp", IDExterno: cliente})
		if err != nil {
			return err
		}
		r, err := conversa.RegistrarRecebida(t.Context(), tx, conversa.Mensagem{
			TenantID: c.tenant, ContatoID: contatoID, Canal: "whatsapp", IDExterno: "wamid." + aleatorio(t),
			Tipo: tipo, Previa: texto, Conteudo: corpo, EnviadaEm: time.Now(), CanalWhatsappID: c.numero,
		})
		if err != nil {
			return err
		}
		conv = r.ConversaID
		return PedirTurno(t.Context(), tx, c.fila, c.tenant, conv)
	})
	return conv
}

// rodar roda o turno da conversa como o worker rodaria na tentativa dada.
func (c *cenario) rodar(t *testing.T, conv pgtype.UUID, tentativa int) error {
	t.Helper()
	return c.rodarNa(t.Context(), conv, tentativa)
}

func (c *cenario) rodarCom(ctx context.Context, conv pgtype.UUID) error {
	return c.rodarNa(ctx, conv, 1)
}

func (c *cenario) rodarNa(ctx context.Context, conv pgtype.UUID, tentativa int) error {
	job := &river.Job[TurnoArgs]{
		JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativas},
		Args:   TurnoArgs{TenantID: c.tenant.String(), ConversaID: conv.String()},
	}
	return c.turno.trabalhar(ctx, c.fila, job)
}

type registro struct{ resultado, motivo, vetos string }

// turnos lê o registro dos turnos da conversa, o mais antigo primeiro.
func (c *cenario) turnos(t *testing.T, conv pgtype.UUID) []registro {
	t.Helper()
	linhas, err := c.pool.Query(t.Context(), `SELECT coalesce(resultado, ''), coalesce(motivo, ''), vetos::text
		FROM turnos_agente WHERE tenant_id = $1 AND conversa_id = $2 ORDER BY iniciado_em`, c.tenant, conv)
	if err != nil {
		t.Fatal(err)
	}
	rs, err := pgx.CollectRows(linhas, func(r pgx.CollectableRow) (registro, error) {
		var g registro
		return g, r.Scan(&g.resultado, &g.motivo, &g.vetos)
	})
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func (c *cenario) atendimento(t *testing.T, conv pgtype.UUID) (atendimento, motivo string) {
	t.Helper()
	err := c.pool.QueryRow(t.Context(), `SELECT atendimento, coalesce(motivo, '') FROM conversas
		WHERE tenant_id = $1 AND id = $2`, c.tenant, conv).Scan(&atendimento, &motivo)
	if err != nil {
		t.Fatal(err)
	}
	return atendimento, motivo
}

// jobs conta os jobs do tipo na fila para a conversa.
func (c *cenario) jobs(t *testing.T, kind string, conv pgtype.UUID) int {
	t.Helper()
	var n int
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = $1
		AND (metadata->>'conversa' = $2 OR args->>'conversa_id' = $2)`, kind, conv.String()).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func enviarTexto(id, texto string) ia.Chamada {
	return ia.Chamada{ID: id, Nome: ferramentaResponder, Entrada: json.RawMessage(fmt.Sprintf(`{"texto":%q}`, texto))}
}
