package previdenciario

import "time"

// limitePrescricao é a data antes da qual a prestação está prescrita: ajuizamento − 5 anos (Súmula 85 STJ),
// recuado pelo tempo do processo administrativo, da DER à decisão (Decreto 20.910/32, art. 4º).
func limitePrescricao(p pedido) time.Time {
	limite := p.ajuizamento.AddDate(-5, 0, 0)
	if !p.der.IsZero() {
		limite = limite.Add(-p.decisao.Sub(p.der))
	}
	return limite
}

// prescrita diz se a competência m (o 13º vale como dezembro) prescreveu: o pagamento devido, no 1º dia de
// m+1, é anterior ao limite. Contra incapaz a prescrição não corre (Lei 8.213/91, art. 103, par. único).
func prescrita(p pedido, m mes) bool {
	if p.f.Incapaz {
		return false
	}
	return (m + 1).primeiroDia().Before(limitePrescricao(p))
}
