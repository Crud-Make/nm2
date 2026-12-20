package alimentos

import (
	"slices"
	"time"
)

// prestacoesDaPrisao: "até as 3 prestações anteriores ao ajuizamento e as que se vencerem no curso" (CPC 528 §7º;
// Súmula 309). A que vence no próprio dia do ajuizamento não é anterior: entra como vincenda, no bloco da prisão.
const prestacoesDaPrisao = 3

// corteDaPrisao é o vencimento mais antigo do bloco da prisão: o 3º último vencimento antes da referência.
func corteDaPrisao(ps []*prestacao, ref time.Time) time.Time {
	var datas []time.Time
	for _, x := range ps {
		if x.vencimento.Before(ref) && !slices.ContainsFunc(datas, x.vencimento.Equal) {
			datas = append(datas, x.vencimento)
		}
	}
	slices.SortFunc(datas, time.Time.Compare)
	if len(datas) == 0 {
		return ref
	}
	return datas[max(len(datas)-prestacoesDaPrisao, 0)]
}

// separarRitos põe cada prestação não prescrita no bloco PRISÃO ou PENHORA (B.5, passo 5); fora do rito pedido,
// a prestação fica sem bloco.
func separarRitos(p pedido, ps []*prestacao) {
	corte := corteDaPrisao(ps, p.referencia())
	for _, x := range ps {
		bloco := ritoPenhora
		if !x.vencimento.Before(corte) {
			bloco = ritoPrisao
		}
		switch {
		case x.prescrita:
			bloco = ""
		case p.rito == ritoPenhora:
			bloco = ritoPenhora
		case p.rito == ritoPrisao && bloco == ritoPenhora:
			bloco = ""
		}
		x.rito = bloco
	}
}
