package processo

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// EventoConsultado é o evento do x-agente consultar_processos; vai ao log sem número nem CPF.
const EventoConsultado = "processo.consultado.v1"

// DoCliente é o schema ProcessoDoCliente do contrato: sem prazo, segredo nem nota interna (cenário 15).
type DoCliente struct {
	NumeroFinal    string                  `json:"numeroFinal"`
	Situacao       string                  `json:"situacao"`
	ParteContraria string                  `json:"parteContraria,omitempty"`
	Movimentacoes  []MovimentacaoDoCliente `json:"movimentacoes"`
}

// MovimentacaoDoCliente é uma das 3 últimas movimentações: o resumo ao cliente ou o começo do texto.
type MovimentacaoDoCliente struct {
	Data  string `json:"data"`
	Tipo  string `json:"tipo,omitempty"`
	Texto string `json:"texto"`
}

// Consulta é o que o contato da conversa pode saber. Sem o CPF confirmado, só Ligados (quantos processos o contato
// tem) vem preenchido; EmSegredo conta os que só o advogado comenta.
type Consulta struct {
	Confirmado bool
	Ligados    int
	Itens      []DoCliente
	EmSegredo  int
}

// Consultar lê os processos do contato da conversa; o andamento só sai com o CPF confirmado (cenários 12 e 15).
// Processo em segredo de justiça fica fora dos itens (cenário 18). Conversa de outro tenant: conversa.ErrNaoEncontrada.
func Consultar(ctx context.Context, b *pgxpool.Pool, tenant, conversaID pgtype.UUID) (Consulta, error) {
	contatoID, confirmado, err := conversa.ContatoDaConsulta(ctx, b, tenant, conversaID)
	if err != nil {
		return Consulta{}, err
	}
	q := db.New(b)
	processos, err := q.ProcessosDoContato(ctx, db.ProcessosDoContatoParams{TenantID: tenant, ContatoID: contatoID})
	if err != nil {
		return Consulta{}, fmt.Errorf("ler processos do contato: %w", err)
	}
	c := Consulta{Confirmado: confirmado, Ligados: len(processos), Itens: []DoCliente{}}
	if !confirmado {
		return c, nil
	}
	var ids []pgtype.UUID
	indice := map[pgtype.UUID]int{}
	for _, p := range processos {
		if p.SegredoJustica {
			c.EmSegredo++
			continue
		}
		indice[p.ID] = len(c.Itens)
		ids = append(ids, p.ID)
		c.Itens = append(c.Itens, DoCliente{
			NumeroFinal: NumeroFinal(p.NumeroCnj), Situacao: p.Situacao, ParteContraria: p.ParteContraria.String,
			Movimentacoes: []MovimentacaoDoCliente{},
		})
	}
	if err := ultimasMovimentacoes(ctx, q, tenant, ids, indice, c.Itens); err != nil {
		return Consulta{}, err
	}
	slog.InfoContext(ctx, EventoConsultado, "tenant_id", tenant.String(), "conversa_id", conversaID.String(),
		"processos", len(c.Itens), "em_segredo", c.EmSegredo)
	return c, nil
}

// ultimasMovimentacoes põe em cada item as 3 últimas movimentações; a query já limita a 3, põe na ordem (a mais
// recente primeiro) e troca o texto pelo resumo ao cliente ou pelos primeiros 2.000 caracteres (falha 20).
func ultimasMovimentacoes(ctx context.Context, q *db.Queries, tenant pgtype.UUID, ids []pgtype.UUID, indice map[pgtype.UUID]int, itens []DoCliente) error {
	if len(ids) == 0 {
		return nil
	}
	movs, err := q.UltimasMovimentacoesDosProcessos(ctx, db.UltimasMovimentacoesDosProcessosParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return fmt.Errorf("ler movimentações dos processos: %w", err)
	}
	for _, m := range movs {
		i := indice[m.ProcessoID]
		itens[i].Movimentacoes = append(itens[i].Movimentacoes, MovimentacaoDoCliente{
			Data: m.DataMovimento.Time.Format(time.DateOnly), Tipo: m.Tipo, Texto: m.Texto,
		})
	}
	return nil
}

// NumeroFinal são os 4 últimos dígitos do número sequencial (NNNNNNN) do CNJ, como o cliente reconhece o processo.
func NumeroFinal(numeroCNJ string) string {
	if len(numeroCNJ) != 20 {
		return ""
	}
	return numeroCNJ[3:7]
}
