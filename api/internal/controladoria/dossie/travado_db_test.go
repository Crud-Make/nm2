package dossie

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

// contador conta as consultas que o pool faz.
type contador struct{ n atomic.Int32 }

func (c *contador) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.n.Add(1)
	return ctx
}

func (*contador) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

// contando troca o pool do cenário por um que conta as consultas.
func (c *cenario) contando(t *testing.T) *contador {
	t.Helper()
	cfg, n := c.pool.Config(), &contador{}
	cfg.ConnConfig.Tracer = n
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	c.pool = pool
	return n
}

// Decisão do Thiago (spec 094, 20/12/2026, item 1): o histórico do cliente com processamento travado é só do admin. Os
// outros recebem o nome e o aviso, por qualquer termo, e nenhuma leitura além da busca e da pasta roda.
func TestLer_ProcessamentoTravado(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	c.gravar(t, `UPDATE clientes SET processamento_autorizado = false WHERE tenant_id = $1 AND id = $2`, c.maria)
	atendente := importadateste.Atendente(t, c.pool, c.tenant)
	gestor := atendente
	gestor.Papel = sessao.Gestor
	consultas := c.contando(t)
	const quer = `{"pasta":{"nome":"Maria Souza","restrito":"cliente com processamento travado: o histórico dele é só da direção"}}`
	for _, quem := range []sessao.Identidade{atendente, gestor} {
		for _, termo := range []string{"Maria Souza", cpfDaMaria, cnjDaMaria, linkDaPasta + c.maria.String()} {
			consultas.n.Store(0)
			h := c.ler(t, quem, termo)
			if bruto, _ := json.Marshal(h); string(bruto) != quer || consultas.n.Load() > 2 {
				t.Errorf("%s, %q, %d consultas: %s", quem.Papel, termo, consultas.n.Load(), bruto)
			}
			c.conferirAlvo(t, h, c.maria.String()) // a direção vê quem tentou ler o travado (spec 116, item 13)
		}
	}
	h := c.ler(t, c.admin, "Maria Souza")
	c.conferirAlvo(t, h, c.maria.String())
	bruto, _ := json.Marshal(h)
	if !strings.Contains(string(bruto), `"processamentoTravado":true`) || strings.Contains(string(bruto), "restrito") ||
		h.Feito.Total != 6 || h.TarefasAbertas.Total != 1 || h.UltimaProvidencia == nil {
		t.Errorf("admin: %s", bruto)
	}
}

// conferirAlvo confere de quem o registro do Caco diz que foi a consulta, no chat e na voz; id vazio é de ninguém.
func (c *cenario) conferirAlvo(t *testing.T, h Historico, id string) {
	t.Helper()
	for onde, h := range map[string]Historico{"chat": h, "voz": h.ParaVoz()} {
		if tipo, veio := h.AlvoDaConsulta(); tipo != "cliente" || veio != id {
			t.Errorf("%s: o alvo é %s %q, quer %q", onde, tipo, veio, id)
		}
	}
}

// Entre homônimos o travado aparece só com nome e link, e não restringe o que está liberado; a direção vê o que separa os dois.
func TestLer_TravadoEntreHomonimos(t *testing.T) {
	c := escritorio(t)
	liberada := c.id(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`)
	c.gravar(t, `UPDATE clientes SET processamento_autorizado = false WHERE tenant_id = $1 AND id = $2`, c.maria)
	atendente := importadateste.Atendente(t, c.pool, c.tenant)
	homonimos := c.ler(t, atendente, "Maria Souza")
	c.conferirAlvo(t, homonimos, "")
	bruto, _ := json.Marshal(homonimos)
	travada := `{"nome":"Maria Souza","link":"` + linkDaPasta + c.maria.String() + `"}`
	if s := string(bruto); !strings.Contains(s, travada) || !strings.Contains(s, liberada.String()) || strings.Count(s, "clienteDesde") != 1 {
		t.Errorf("candidatos: %s", s)
	}
	if bruto, _ := json.Marshal(c.ler(t, c.admin, "Maria Souza")); strings.Count(string(bruto), "clienteDesde") != 2 || !strings.Contains(string(bruto), `"cpfFinal"`) {
		t.Errorf("candidatos para a direção: %s", bruto)
	}
	h := c.ler(t, atendente, linkDaPasta+liberada.String())
	bruto, _ = json.Marshal(h)
	if s := string(bruto); h.Feito == nil || strings.Contains(s, "restrito") || strings.Contains(s, "processamentoTravado") {
		t.Errorf("a liberada: %s", s)
	}
}
