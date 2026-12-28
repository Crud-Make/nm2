package previdenciario

import (
	"fmt"
	"math/big"
)

// linha é uma competência da planilha antes da atualização: devido, recebido e a diferença (Tema 1.207 STJ).
type linha struct {
	competencia string
	descricao   string
	ref         mes // mês que manda na prescrição e nos honorários; o 13º vale como dezembro
	devido      *big.Rat
	recebido    *big.Rat
	diferenca   *big.Rat
	prescrita   bool
}

// montarLinhas junta renda e 13º em ordem, desconta o recebido mês a mês e marca as prescritas.
func montarLinhas(p pedido, rendas []rendaDoMes, decimos []decimo) []linha {
	porAno := map[int]decimo{}
	for _, d := range decimos {
		porAno[d.ano] = d
	}
	out := make([]linha, 0, len(rendas)+len(decimos))
	for i, r := range rendas {
		desc := "Renda mensal"
		if r.dias < 30 {
			desc = fmt.Sprintf("Renda mensal (%d/30 dias)", r.dias)
		}
		out = append(out, novaLinha(p, r.m.String(), desc, r.m, r.devido, p.recebidos[r.m]))
		ultimoDoAno := i == len(rendas)-1 || rendas[i+1].m.ano() != r.m.ano()
		if d, ok := porAno[r.m.ano()]; ok && ultimoDoAno {
			desc := fmt.Sprintf("13º (%d/12)", d.meses)
			out = append(out, novaLinha(p, decimoDe(d.ano), desc, dezembroDe(d.ano), d.devido, p.decimosRecebidos[d.ano]))
		}
	}
	return out
}

// novaLinha calcula a diferença max(devido − recebido, 0): nunca negativa, nem no mês, nem no total.
func novaLinha(p pedido, comp, desc string, ref mes, devido, recebido *big.Rat) linha {
	if recebido == nil {
		recebido = new(big.Rat)
	}
	dif := new(big.Rat).Sub(devido, recebido)
	if dif.Sign() < 0 {
		dif = new(big.Rat)
	}
	return linha{competencia: comp, descricao: desc, ref: ref, devido: devido, recebido: recebido, diferenca: dif,
		prescrita: prescrita(p, ref)}
}
