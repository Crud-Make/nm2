package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // o prazo das 18 h é de São Paulo, não do fuso do contêiner

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// ErrNaoDoAgente é o concluir_tarefa do agente numa tarefa que uma pessoa criou (spec 045, Agente integrado).
var ErrNaoDoAgente = errors.New("o agente só conclui tarefa criada por agente")

// FusoSP é o fuso do escritório: o prazo da tarefa é o fim do expediente do dia, em São Paulo.
var FusoSP = func() *time.Location {
	if fuso, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return fuso
	}
	return time.FixedZone("-03", -3*60*60)
}()

// FimDoDia é o prazo da tarefa de um dia: 18 h de São Paulo (o dia vem como data, sem hora).
func FimDoDia(dia time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: time.Date(dia.Year(), dia.Month(), dia.Day(), 18, 0, 0, 0, FusoSP), Valid: true}
}

// ChavePrazo é a chave do fato "prazo": a mesma no prazo criado, no prazo vencendo e na R2 aprovada.
func ChavePrazo(prazo pgtype.UUID) string { return "prazo:" + prazo.String() }

// PedidoDoPrazo monta a tarefa do prazo (itens 9, 10 e 14): responsável de quem lançou, prazo no dia limite e o
// vínculo com a movimentação.
func PedidoDoPrazo(pz processo.PrazoDaTarefa, origem, motivo, prioridade string) Pedido {
	return Pedido{
		Origem: origem, ChaveOrigem: ChavePrazo(pz.ID), Motivo: motivo, Prioridade: prioridade,
		Descricao:     fmt.Sprintf("Cumprir o prazo do processo %s, que vence em %s", pz.NumeroCNJ, pz.DataLimite.Format("02/01/2006")),
		ResponsavelID: pz.ResponsavelID, Prazo: FimDoDia(pz.DataLimite),
		Vinculos: Vinculos{ProcessoID: pz.ProcessoID, MovimentacaoID: pz.MovimentacaoID},
	}
}

// SubirPrioridade põe a tarefa pendente do agente na prioridade pedida, só para cima (item 14); false: não mudou
// (em andamento, concluída ou já tão alta).
func SubirPrioridade(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID, prioridade string) (bool, error) {
	if !prioridades[prioridade] {
		return false, ErrPedidoInvalido
	}
	antes, err := travarLinha(ctx, tx, tenant, id)
	if err != nil {
		return false, err
	}
	n, err := db.New(tx).SubirPrioridade(ctx, db.SubirPrioridadeParams{TenantID: tenant, ID: id, Prioridade: prioridade})
	if err != nil {
		return false, fmt.Errorf("subir prioridade: %w", err)
	}
	if n == 0 {
		return false, nil
	}
	return true, registrarEscrita(ctx, tx, identidadeDoAgente(tenant), antes)
}

// AbertaDoAgente diz se há tarefa de agente ainda aberta cuja chave começa pelo prefixo (item 13).
func AbertaDoAgente(ctx context.Context, b Banco, tenant pgtype.UUID, prefixo string) (bool, error) {
	ok, err := db.New(b).AbertaDoAgentePorPrefixo(ctx, db.AbertaDoAgentePorPrefixoParams{TenantID: tenant, Prefixo: prefixo})
	if err != nil {
		return false, fmt.Errorf("tarefa aberta do agente: %w", err)
	}
	return ok, nil
}

// ConcluirPeloAgente é o concluir_tarefa quando quem chama é o agente: só a tarefa de origem agente_* ou orquestrador
// (a origem nunca muda depois de criada); a de pessoa é ErrNaoDoAgente. Concluir sem usuário grava concluida_por nulo.
func ConcluirPeloAgente(ctx context.Context, b Transacional, tenant, id pgtype.UUID) (Tarefa, error) {
	t, err := Ver(ctx, b, tenant, id)
	if err != nil {
		return Tarefa{}, err
	}
	if !origensDeAgente[t.Origem] {
		return Tarefa{}, ErrNaoDoAgente
	}
	return MudarStatus(ctx, b, sessao.Identidade{TenantID: tenant}, id, "concluida")
}
