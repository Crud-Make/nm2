package processo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// EventoConsultado é o evento do x-agente consultar_processos; vai ao log sem número nem CPF.
const EventoConsultado = "processo.consultado.v1"

var eventoConsultado = eventos.Declarar(EventoConsultado)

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

// Resultados da consulta, o campo resultado do processo.consultado.v1 (spec 026, "Valor e medição", cenários 12-18).
const (
	ResultadoAndamento   = "andamento"    // o andamento saiu ao cliente
	ResultadoSemProcesso = "sem_processo" // contato sem processo ligado
	ResultadoSemCPF      = "sem_cpf"      // processo ligado, contato sem CPF no cadastro
	ResultadoBloqueado   = "bloqueado"    // 3ª tentativa errada do dia
	ResultadoCPFPedido   = "cpf_pedido"   // falta confirmar o CPF nesta conversa
	ResultadoSegredo     = "segredo"      // só processo em segredo de justiça
	ResultadoFalha       = "falha"        // erro ao ler (falha 21)
)

// Consulta é o que o contato da conversa pode saber. Sem o CPF confirmado, só Ligados (quantos processos o contato
// tem) vem preenchido; EmSegredo conta os que só o advogado comenta; Resultado é um dos Resultado*.
type Consulta struct {
	Confirmado bool
	Ligados    int
	Itens      []DoCliente
	EmSegredo  int
	Resultado  string
}

// Consultar lê os processos do contato da conversa; o andamento só sai com o CPF confirmado (cenários 12 e 15).
// Processo em segredo de justiça fica fora dos itens (cenário 18). Conversa de outro tenant: conversa.ErrNaoEncontrada.
// Emite o processo.consultado.v1 com o resultado, sem número nem CPF.
func Consultar(ctx context.Context, b *pgxpool.Pool, tenant, conversaID pgtype.UUID) (Consulta, error) {
	c, err := consultar(ctx, b, tenant, conversaID)
	if errors.Is(err, conversa.ErrNaoEncontrada) {
		return c, err
	}
	resultado := c.Resultado
	if err != nil {
		resultado = ResultadoFalha
	}
	slog.InfoContext(ctx, EventoConsultado, "tenant_id", tenant.String(), "conversa_id", conversaID.String(),
		"resultado", resultado, "processos", len(c.Itens), "em_segredo", c.EmSegredo)
	if e := publicarConsultado(ctx, b, tenant, conversaID, resultado); e != nil { // a falha não vira passagem ao advogado
		slog.WarnContext(ctx, "processo: publicar consulta", "erro", e)
	}
	return c, err
}

// publicarConsultado: a consulta só lê, então o evento vai numa transação curta e própria; cada consulta é um fato,
// e a chave leva o instante.
func publicarConsultado(ctx context.Context, b *pgxpool.Pool, tenant, conversaID pgtype.UUID, resultado string) error {
	return pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
			Nome: eventoConsultado, Chave: conversaID.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano),
			Dados: eventos.Dados{"conversaId": conversaID.String(), "resultado": resultado},
		})
	})
}

func consultar(ctx context.Context, b *pgxpool.Pool, tenant, conversaID pgtype.UUID) (Consulta, error) {
	d, err := conversa.ContatoDaConsulta(ctx, b, tenant, conversaID)
	if err != nil {
		return Consulta{}, err
	}
	q := db.New(b)
	processos, err := q.ProcessosDoContato(ctx, db.ProcessosDoContatoParams{TenantID: tenant, ContatoID: d.ContatoID})
	if err != nil {
		return Consulta{}, fmt.Errorf("ler processos do contato: %w", err)
	}
	c := Consulta{Confirmado: d.Confirmado, Ligados: len(processos), Itens: []DoCliente{}, Resultado: antesDoAndamento(d, len(processos))}
	if c.Resultado != "" {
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
	c.Resultado = ResultadoAndamento
	if len(c.Itens) == 0 {
		c.Resultado = ResultadoSegredo
	}
	return c, nil
}

// antesDoAndamento decide a consulta que para antes de ler movimentação; vazio quando o andamento pode sair.
// Sem CPF no cadastro ou com o dia bloqueado, nem adianta pedir o CPF (cenários 13 e 14).
func antesDoAndamento(d conversa.CPFDaConsulta, ligados int) string {
	switch {
	case ligados == 0:
		return ResultadoSemProcesso
	case d.Confirmado:
		return ""
	case d.Bloqueado:
		return ResultadoBloqueado
	case !d.TemCPF:
		return ResultadoSemCPF
	}
	return ResultadoCPFPedido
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
