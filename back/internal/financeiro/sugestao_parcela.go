package financeiro

import "github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"

// SugestaoParcela é a parcela que o confirmar baixa quando a pessoa não escolhe outra (schema SugestaoParcela).
type SugestaoParcela struct {
	ParcelaID     string `json:"parcelaId"`
	HonorarioID   string `json:"honorarioId"`
	Descricao     string `json:"descricao"`
	Numero        int32  `json:"numero"`
	ValorCentavos int64  `json:"valorCentavos"`
	Vencimento    string `json:"vencimento"`
}

// Motivos da sugestão (item 25, PagamentosAConfirmar.tsx:51-66 do NM ONE).
const (
	motivoValorIgual = "Valor igual ao da parcela em aberto"
	motivoMaisAntiga = "Parcela mais antiga em aberto deste cliente"
	motivoAvulso     = "Sem parcela em aberto: confirmar registra como recebimento avulso"
)

// sugestaoDa monta a sugestão calculada na query e diz o motivo; sem parcela aberta, só o motivo.
func sugestaoDa(l db.ListarComprovantesRow) (*SugestaoParcela, string) {
	if !l.SugeridaID.Valid {
		return nil, motivoAvulso
	}
	s := &SugestaoParcela{
		ParcelaID: l.SugeridaID.String(), HonorarioID: l.SugeridaHonorarioID.String(), Descricao: l.SugeridaDescricao,
		Numero: l.SugeridaNumero, ValorCentavos: l.SugeridaValorCentavos, Vencimento: dataISO(l.SugeridaVencimento),
	}
	if l.SugeridaValorIgual {
		return s, motivoValorIgual
	}
	return s, motivoMaisAntiga
}
