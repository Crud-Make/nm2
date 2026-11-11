package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 033, decisão 10: o agente lê a próxima audiência do cliente da conversa e marca os dois itens que o cliente
// confirma. Sem cliente ou sem audiência, o modelo recebe o aviso e o turno segue.
const (
	ferramentaProximaAudiencia = "consultar_proxima_audiencia"
	ferramentaPreparoAudiencia = "marcar_item_preparo_audiencia"
	audienciaNoEnsaio          = "Teste da tela: não há cliente real. Aqui você leria ou marcaria a próxima audiência do cliente."
	audienciaSemCliente        = "Esta conversa não está ligada a um cliente do escritório; não há audiência para informar."
	audienciaNenhuma           = "O cliente não tem audiência marcada. Não invente data; se ele insistir, passe à equipe."
	audienciaItemFora          = "Só dá para marcar 'Cliente ciente da audiência' ou 'Data e horário confirmados'."
	audienciaItemSumiu         = "Esse item não está no preparo desta audiência; a equipe cuida dele."
	audienciaMarcado           = "Marcado no preparo da audiência."
	audienciaJaMarcado         = "Já estava marcado no preparo da audiência."
	audienciaFalhou            = "Não deu para ler a audiência agora; ofereça passar a conversa à equipe."
)

var consultarProximaAudiencia = ia.Ferramenta{
	Nome: ferramentaProximaAudiencia,
	Descricao: "Lê a próxima audiência do cliente da conversa: data, hora, tipo e local ou link; " +
		"nunca acordo, resultado nem testemunhas",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

var marcarPreparoAudiencia = ia.Ferramenta{
	Nome: ferramentaPreparoAudiencia,
	Descricao: "Marca 'Cliente ciente da audiência' ou 'Data e horário confirmados' quando o cliente confirma " +
		"na conversa; nenhum outro item",
	Esquema: json.RawMessage(`{"type":"object","required":["item"],"additionalProperties":false,"properties":{"item":` +
		`{"type":"string","enum":["` + audiencia.ItemClienteCiente + `","` + audiencia.ItemDataConfirmada + `"]}}}`),
}

// chamarAudiencia executa as duas ferramentas da audiência; os outros nomes seguem para as da consulta.
func (t *Turno) chamarAudiencia(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	switch c.Nome {
	case ferramentaProximaAudiencia:
		return t.lerProximaAudiencia(ctx, e)
	case ferramentaPreparoAudiencia:
		return t.marcarPreparo(ctx, e, c.Entrada)
	}
	return t.chamarConsulta(ctx, e, c)
}

// lerProximaAudiencia devolve só data, hora, tipo e local ou link.
func (t *Turno) lerProximaAudiencia(ctx context.Context, e *execucao) (ia.Resultado, error) {
	if e.ensaio {
		return ok(audienciaNoEnsaio), nil
	}
	p, err := audiencia.ProximaDaConversa(ctx, t.Pool, e.tenant, e.conv)
	if r, tratado := resultadoDaAudiencia(ctx, err); tratado {
		return r, nil
	}
	return emJSON(p)
}

// marcarPreparo conclui um dos dois itens permitidos; repetir não duplica nem emite o evento de novo.
func (t *Turno) marcarPreparo(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Item string }
	if err := json.Unmarshal(entrada, &in); err != nil || !audiencia.ItensDoAgente[in.Item] {
		return recusa(audienciaItemFora), nil
	}
	if e.ensaio {
		return ok(audienciaNoEnsaio), nil
	}
	mudou, err := audiencia.MarcarPeloCliente(ctx, t.Pool, e.tenant, e.conv, in.Item)
	if r, tratado := resultadoDaAudiencia(ctx, err); tratado {
		return r, nil
	}
	if !mudou {
		return ok(audienciaJaMarcado), nil
	}
	return ok(audienciaMarcado), nil
}

// resultadoDaAudiencia traduz o erro em aviso ao modelo; falha técnica vai ao log sem dado pessoal.
func resultadoDaAudiencia(ctx context.Context, err error) (ia.Resultado, bool) {
	switch {
	case err == nil:
		return ia.Resultado{}, false
	case errors.Is(err, audiencia.ErrSemCliente):
		return ok(audienciaSemCliente), true
	case errors.Is(err, audiencia.ErrSemAudiencia):
		return ok(audienciaNenhuma), true
	case errors.Is(err, audiencia.ErrItemNaoPermitido):
		return recusa(audienciaItemFora), true
	case errors.Is(err, audiencia.ErrItemNaoEncontrado):
		return recusa(audienciaItemSumiu), true
	}
	slog.WarnContext(ctx, "agente: audiência do cliente", "erro", err)
	return recusa(audienciaFalhou), true
}
