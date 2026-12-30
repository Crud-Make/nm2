package tarefa

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EventoImportacaoConcluida sai no fim da importação (spec 055-K); as contagens ficam no relatório, o evento só leva ids.
var EventoImportacaoConcluida = eventos.Declarar("importacao.concluida.v1")

// Motivos da importação que falhou (contrato, Importacao.motivo).
const (
	motivoTokenInvalido = "token_invalido"
	motivoClickUpFora   = "clickup_fora"
	motivoFalha         = "falha"
)

// desfecho traduz o resultado da rodada: fim conclui, 429 e rodada acabada adiam, token recusado ou apagado falha na
// hora, e o resto tenta de novo até a última tentativa, quando falha.
func (i *ImportadorClickUp) desfecho(ctx context.Context, job *river.Job[ImportarClickUpArgs], e *execucao, err error) error {
	if limite, ok := errors.AsType[*clickup.ErrLimite](err); ok {
		return river.JobSnooze(max(time.Until(limite.Reset), time.Second))
	}
	switch {
	case err == nil && !e.confirmada:
		return i.concluirPrevia(ctx, e)
	case err == nil:
		return i.concluir(ctx, e)
	case errors.Is(err, errImportacaoParada):
		return nil
	case errors.Is(err, errRodadaAcabou):
		return river.JobSnooze(time.Second)
	case errors.Is(err, clickup.ErrTokenInvalido), errors.Is(err, errTokenApagado):
		return i.falhar(ctx, e, motivoTokenInvalido)
	case job.Attempt < job.MaxAttempts && !errors.Is(err, clickup.ErrSemMascara): // esta não muda na próxima tentativa
		return err
	case errors.Is(err, clickup.ErrForaDoAr):
		return i.falhar(ctx, e, motivoClickUpFora)
	}
	slog.ErrorContext(ctx, "tarefa: importação do ClickUp falhou", "importacao", e.id.String(), "erro", err)
	return i.falhar(ctx, e, motivoFalha)
}

// concluir marca concluída e publica o evento na mesma transação; o relatório já foi gravado com o último cursor. O marco
// do incremental só avança sem falha que deixou dado para trás (spec 102, cenário 5).
func (i *ImportadorClickUp) concluir(ctx context.Context, e *execucao) error {
	return pgx.BeginFunc(ctx, i.banco, func(tx pgx.Tx) error {
		n, err := db.New(tx).MudarEstadoImportacao(ctx, db.MudarEstadoImportacaoParams{
			Estado: "concluida", TenantID: e.tenant, ID: e.id, De: []string{"rodando"},
			AvancarMarco: !e.relatorio.impede,
		})
		if err != nil || n == 0 {
			return err
		}
		id := e.id.String()
		return eventos.Publicar(ctx, tx, e.tenant, eventos.Evento{
			Nome: EventoImportacaoConcluida, Chave: id, Dados: eventos.Dados{"importacaoId": id},
		})
	})
}

// falhar marca falhou com o motivo e abre o aviso importacao_falhou para o gestor; o relatório fica o do último passo
// gravado (o da memória pode ter itens de uma transação desfeita). Grava mesmo com o prazo do job vencido: senão a
// importação ficaria rodando para sempre e impediria outra.
func (i *ImportadorClickUp) falhar(ctx context.Context, e *execucao, motivo string) error {
	ctx = context.WithoutCancel(ctx)
	return pgx.BeginFunc(ctx, i.banco, func(tx pgx.Tx) error {
		n, err := db.New(tx).MudarEstadoImportacao(ctx, db.MudarEstadoImportacaoParams{
			Estado: "falhou", Motivo: pgtype.Text{String: motivo, Valid: true}, TenantID: e.tenant, ID: e.id,
			De: []string{"na_fila", "rodando"},
		})
		if err != nil || n == 0 {
			return err
		}
		return aviso.Abrir(ctx, tx, aviso.Novo{
			TenantID: e.tenant, Tipo: aviso.ImportacaoFalhou, Gravidade: aviso.Atencao,
			Titulo: "A importação do ClickUp parou", Corpo: corpoDoAviso(motivo), RefTipo: "importacao", RefID: e.id,
		})
	})
}

// corpoDoAviso diz ao gestor o que fazer em cada motivo.
func corpoDoAviso(motivo string) string {
	switch motivo {
	case motivoTokenInvalido:
		return "O ClickUp recusou o token. O administrador troca o token no topo da tela Importar do ClickUp; depois, retome a importação."
	case motivoClickUpFora:
		return "O ClickUp não respondeu depois de várias tentativas. Retome a importação mais tarde."
	}
	return "A importação parou por um erro. Retome para continuar de onde parou."
}
