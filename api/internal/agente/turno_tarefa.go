package agente

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// chamarTarefa é o elo das ferramentas presas ao contato da conversa; o resto segue para a audiência.
func (t *Turno) chamarTarefa(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	switch c.Nome {
	case ferramentaCadastrarCandidato:
		return t.cadastrarCandidato(ctx, e, c.Entrada)
	case ferramentaAgendarEntrevista, ferramentaConvidarEntrevista:
		return t.chamarEntrevistaAgenda(ctx, e, c)
	case ferramentaLinkAgendamento:
		return t.gerarLink(ctx, e)
	case ferramentaParcelas:
		return t.lerParcelas(ctx, e)
	case ferramentaRespostasRapidas:
		return t.lerRespostasRapidas(ctx, e, c.Entrada)
	}
	return t.chamarAudiencia(ctx, e, c)
}
