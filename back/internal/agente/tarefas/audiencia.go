package tarefas

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// diasUteisDoAcordo: a conversa sobre o acordo fica 5 dias úteis antes da audiência (spec 045, A DEFINIR 2).
const diasUteisDoAcordo = 5

// tiposComAcordo são as audiências em que cabe proposta de acordo (item 8), com o nome para o motivo.
var tiposComAcordo = map[string]string{"conciliacao": "conciliação", "mediacao": "mediação", "una": "una"}

// AudienciaCadastrada (item 8): audiência de conciliação, mediação ou una agendada cria "Falar com o cliente sobre
// proposta de acordo", alta, para o advogado da audiência (ou o colaborador da preparação). Outro tipo, audiência
// apagada ou fora de "agendada" não cria nada.
func (a *Agente) AudienciaCadastrada(ctx context.Context, r eventos.Recebido) error {
	nome, ok := tiposComAcordo[r.Dados["tipo"]]
	if !ok {
		return nil
	}
	au, err := audiencia.Ver(ctx, a.pool, r.TenantID, r.Dados.ID("audienciaId"))
	if errors.Is(err, audiencia.ErrNaoEncontrada) || (err == nil && au.Status != "agendada") {
		return nil
	}
	if err != nil {
		return err
	}
	return a.criar(ctx, r, pedidoDoAcordo(au, nome))
}

func pedidoDoAcordo(au audiencia.Detalhe, nomeDoTipo string) tarefa.Pedido {
	quando := au.DataHora.In(tarefa.FusoSP)
	dia := time.Date(quando.Year(), quando.Month(), quando.Day(), 0, 0, 0, 0, time.UTC)
	responsavel := ""
	switch {
	case au.Advogado != nil:
		responsavel = au.Advogado.ID
	case au.Colaborador != nil:
		responsavel = au.Colaborador.ID
	}
	return tarefa.Pedido{
		Origem: tarefa.OrigemAgenteTarefas, ChaveOrigem: "audiencia_acordo:" + au.ID, Prioridade: "alta",
		Descricao: "Falar com o cliente sobre proposta de acordo — audiência de " + quando.Format("02/01"),
		Motivo:    fmt.Sprintf("Audiência de %s marcada para %s: o acordo se conversa antes", nomeDoTipo, quando.Format("02/01 às 15:04")),
		Prazo:     tarefa.FimDoDia(diasUteisAntes(dia, diasUteisDoAcordo)), ResponsavelID: uuidDe(responsavel),
		Vinculos: tarefa.Vinculos{ClienteID: uuidDe(au.Cliente.ID), ProcessoID: uuidDe(au.ProcessoID), AudienciaID: uuidDe(au.ID)},
	}
}
