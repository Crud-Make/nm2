package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/financeiro"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 038-D: o agente lê as parcelas em aberto do cliente da conversa, só depois do CPF confirmado, como o andamento
// do processo (026-D). Baixar e cobrar à mão não são dele (decisão do Thiago, 31/10).
const (
	ferramentaParcelas  = "consultar_parcelas"
	parcelasPedirCPF    = "Peça o CPF ao cliente e chame confirmar_cpf; depois chame consultar_parcelas de novo."
	parcelasNenhuma     = "O cliente não tem parcela em aberto. Não invente valor nem data; dúvida sobre pagamento é da equipe."
	parcelasSemConversa = "Esta conversa não está neste escritório; não há parcela para informar."
	parcelasNoEnsaio    = "Teste da tela: não há cliente real. Aqui você leria as parcelas em aberto do cliente, " +
		"depois do CPF confirmado."
)

var (
	fimParcelasSemCPF = motivo{"sem_cpf", "Pediu as parcelas; sem CPF no cadastro"}
	fimParcelasFalhou = motivo{"consulta_parcelas_falhou", motivoFalhou}
)

var consultarParcelas = ia.Ferramenta{
	Nome: ferramentaParcelas,
	Descricao: "Lê as parcelas em aberto do cliente desta conversa (parcela, valor, vencimento e situação), " +
		"depois do CPF confirmado; nunca dá baixa nem cobra",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// lerParcelas segue a trava do CPF: sem CPF no cadastro ou bloqueado no dia, passa à equipe; sem confirmar, pede.
func (t *Turno) lerParcelas(ctx context.Context, e *execucao) (ia.Resultado, error) {
	if e.ensaio {
		return ok(parcelasNoEnsaio), nil
	}
	d, err := conversa.ContatoDaConsulta(ctx, t.Pool, e.tenant, e.conv)
	switch {
	case errors.Is(err, conversa.ErrNaoEncontrada):
		return recusa(parcelasSemConversa), nil
	case err != nil:
		slog.WarnContext(ctx, "agente: cpf das parcelas", "erro", err)
		return ok(passada), t.passar(ctx, e, fimParcelasFalhou)
	case d.Bloqueado:
		return ok(passada), t.passar(ctx, e, fimCPFNaoConfere)
	case !d.TemCPF:
		return ok(passada), t.passar(ctx, e, fimParcelasSemCPF)
	case !d.Confirmado:
		return ok(parcelasPedirCPF), nil
	}
	parcelas, err := financeiro.ParcelasDoCliente(ctx, t.Pool, e.tenant, d.ContatoID, t.agora())
	if err != nil {
		slog.WarnContext(ctx, "agente: consultar parcelas", "erro", err)
		return ok(passada), t.passar(ctx, e, fimParcelasFalhou)
	}
	if len(parcelas) == 0 {
		return ok(parcelasNenhuma), nil
	}
	return emJSON(parcelas)
}
