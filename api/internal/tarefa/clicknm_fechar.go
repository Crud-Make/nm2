package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Avisos de fechar (contrato AvisoTarefa): avisam e não bloqueiam (spec 055, itens 11 e 13).
const avisoSubtarefasAbertas = "subtarefas_abertas"

// aoFechar roda na transação que levou a tarefa para concluída (PUT status, PUT lugar e o agente): o aviso das
// subtarefas abertas que quem fecha vê, mais o que o aoFecharTarefa devolve (dependência, recorrência e desbloqueio).
func aoFechar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID) ([]string, error) {
	avisos := []string{}
	q := db.New(tx)
	aberta, err := q.TemSubtarefaAberta(ctx, db.TemSubtarefaAbertaParams{TenantID: quem.TenantID, ID: tarefa,
		VePrivado: podeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("subtarefa aberta: %w", err)
	}
	if aberta { // a função aviso_incompleta desligada na lista da tarefa cala o aviso (spec 055-A2)
		if aberta, err = funcaoNaTarefa(ctx, q, quem.TenantID, tarefa, funcaoAvisoIncompleta); err != nil {
			return nil, err
		}
	}
	if aberta {
		avisos = append(avisos, avisoSubtarefasAbertas)
	}
	mais, err := aoFecharTarefa(ctx, tx, quem, tarefa)
	if err != nil {
		return nil, err
	}
	return append(avisos, mais...), nil
}

// fechou diz se a escrita levou a tarefa para concluída agora.
func fechou(antes, depois string) bool { return depois == "concluida" && antes != "concluida" }
