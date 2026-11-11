package agente

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// Cenário dos agentes de movimentação (spec 026, partes E e F): escritório, processo e movimentação gravados como o
// e-mail da 004 grava, contra o Postgres.

// diaDeTeste é uma quarta-feira útil; as movimentações dos testes são desse dia.
var diaDeTeste = time.Date(2026, 10, 28, 0, 0, 0, 0, time.UTC)

func (c *cenario) ligarPapeis(t *testing.T, papeis ...string) {
	t.Helper()
	c.exec(t, `UPDATE agentes SET ligado = true WHERE tenant_id = $1 AND papel = ANY($2)`, c.tenant, papeis)
}

func (c *cenario) novoContato(t *testing.T, nome string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `INSERT INTO contatos (tenant_id, canal, id_externo, nome)
		VALUES ($1, 'whatsapp', $2, $3) RETURNING id`, c.tenant, "5511"+aleatorioNumerico(t, 9), nome).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// novoProcesso cria o processo ativo; contato inválido é "sem cliente".
func (c *cenario) novoProcesso(t *testing.T, cliente pgtype.UUID) (id pgtype.UUID, numero string) {
	t.Helper()
	numero = aleatorioNumerico(t, 20)
	ligado := "ninguem"
	if cliente.Valid {
		ligado = "equipe"
	}
	err := c.pool.QueryRow(t.Context(), `INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por)
		VALUES ($1, $2, $3, $4) RETURNING id`, c.tenant, numero, cliente, ligado).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id, numero
}

func (c *cenario) novaMovimentacao(t *testing.T, proc pgtype.UUID, texto string) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := c.pool.QueryRow(t.Context(), `INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo,
		remetente, assunto, recebido_em, data_movimento, texto)
		VALUES ($1, $2, 'email', gen_random_uuid()::text, 'tj@tj.jus.br', 'Intimação', now(), $3, $4) RETURNING id`,
		c.tenant, proc, diaDeTeste, texto).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// leitura é a linha gravada; tipo e prazo vazios quando não há.
type leituraGravada struct {
	situacao, tipo, resumoCliente string
	custo                         float64
	prazoDias                     int
	dataLimite                    time.Time
}

func (c *cenario) leitura(t *testing.T, mov pgtype.UUID) (leituraGravada, bool) {
	t.Helper()
	var l leituraGravada
	var limite pgtype.Date
	err := c.pool.QueryRow(t.Context(), `SELECT count(*) OVER (), l.situacao, coalesce(l.tipo, ''), coalesce(l.resumo_cliente, ''),
		l.custo_centavos::float8, coalesce(pz.dias, 0), pz.data_limite
		FROM leituras_movimentacao l LEFT JOIN prazos pz ON pz.tenant_id = l.tenant_id AND pz.movimentacao_id = l.movimentacao_id
		WHERE l.tenant_id = $1 AND l.movimentacao_id = $2`, c.tenant, mov).Scan(new(int), &l.situacao, &l.tipo, &l.resumoCliente,
		&l.custo, &l.prazoDias, &limite)
	if err != nil {
		return leituraGravada{}, false
	}
	l.dataLimite = limite.Time
	return l, true
}

func (c *cenario) contar(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := c.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (c *cenario) jobsDaMovimentacao(t *testing.T, kind string, mov pgtype.UUID) int {
	t.Helper()
	return c.contar(t, `SELECT count(*) FROM river_job WHERE kind = $1 AND args->>'movimentacao_id' = $2`, kind, mov.String())
}

// avisosDoTipo são os títulos dos avisos abertos daquele tipo no escritório.
func (c *cenario) avisosDoTipo(t *testing.T, tipo string) []string {
	t.Helper()
	linhas, err := c.pool.Query(t.Context(), `SELECT titulo || ' | ' || coalesce(corpo, '') FROM avisos
		WHERE tenant_id = $1 AND tipo = $2 ORDER BY criado_em`, c.tenant, tipo)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var titulos []string
	for linhas.Next() {
		var s string
		if err := linhas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		titulos = append(titulos, s)
	}
	return titulos
}

func (c *cenario) ler(t *testing.T, l *Leitor, mov pgtype.UUID) error {
	t.Helper()
	return l.ler(t.Context(), c.fila, processo.LerMovimentacaoArgs{TenantID: c.tenant.String(), MovimentacaoID: mov.String()}, false)
}

func novoLeitor(c *cenario) *Leitor {
	l := NewLeitor(c.pool, c.modelo, 0, contato.ChaveCPF{})
	l.agora = func() time.Time { return horaUtil }
	return l
}

// lido é a resposta do modelo com a leitura, com custo para conferir o gasto.
func lido(t *testing.T, v map[string]any) iateste.Passo {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return iateste.Passo{Resposta: ia.Resposta{Texto: string(b), Uso: ia.Uso{Modelo: ia.ModeloRapido, Entrada: 300, Saida: 80, CustoCentavos: 2}}}
}

func leituraOK(tipo string) map[string]any {
	return map[string]any{"descartar": false, "entendeu": true, "tipo": tipo, "resumoEquipe": "Intimação para manifestação.",
		"resumoCliente": "O juiz pediu que o escritório se manifeste no processo.", "prazo": nil, "partes": []string{}}
}

func aleatorioNumerico(t *testing.T, n int) string {
	t.Helper()
	s := ""
	for range n {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			t.Fatal(err)
		}
		s += fmt.Sprint(d)
	}
	return s
}
