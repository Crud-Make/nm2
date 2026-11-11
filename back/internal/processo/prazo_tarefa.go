package processo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Eventos do processo no barramento (spec 043; assinados pelos agentes da spec 045): só ids e o tipo do aviso.
var (
	EventoPrazoCriado    = eventos.Declarar("prazo.criado.v1")
	EventoPrazoVencendo  = eventos.Declarar("prazo.vencendo.v1")
	EventoProcessoParado = eventos.Declarar("processo.parado.v1")
)

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// Tipos do prazo.vencendo.v1 (campo tipo): 3 dias úteis antes ou no dia (cenário 9).
const (
	VencendoAntes = "antes"
	VencendoNoDia = "no_dia"
)

// PrazoDaTarefa é o que a tarefa do prazo precisa (spec 045, itens 9, 10 e 14).
type PrazoDaTarefa struct {
	ID, MovimentacaoID, ProcessoID, ResponsavelID pgtype.UUID
	NumeroCNJ                                     string
	DataLimite                                    time.Time
	Cumprido                                      bool
}

// PrazoParaTarefa lê o prazo do tenant; de outro escritório é ErrNaoEncontrada.
func PrazoParaTarefa(ctx context.Context, b Banco, tenant, id pgtype.UUID) (PrazoDaTarefa, error) {
	l, err := db.New(b).PrazoParaTarefa(ctx, db.PrazoParaTarefaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return PrazoDaTarefa{}, ErrNaoEncontrada
	}
	if err != nil {
		return PrazoDaTarefa{}, fmt.Errorf("prazo para tarefa: %w", err)
	}
	return PrazoDaTarefa{ID: l.ID, MovimentacaoID: l.MovimentacaoID, ProcessoID: l.ProcessoID, ResponsavelID: l.ResponsavelID,
		NumeroCNJ: FormatarCNJ(l.NumeroCnj), DataLimite: l.DataLimite.Time, Cumprido: l.CumpridoEm.Valid}, nil
}

// publicarPrazoCriado sai na transação que gravou o prazo; a chave é o id, então corrigir o mesmo prazo não repete.
func publicarPrazoCriado(ctx context.Context, tx pgx.Tx, tenant, prazo, movimentacao, processo pgtype.UUID) error {
	dados := eventos.Dados{"prazoId": prazo.String(), "movimentacaoId": movimentacao.String()}.ComID("processoId", processo)
	err := eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: EventoPrazoCriado, Chave: prazo.String(), Dados: dados})
	if err != nil {
		return fmt.Errorf("publicar prazo criado: %w", err)
	}
	return nil
}
