package prescricaopenal

import "time"

// Vigências do CP art. 111, V: a Lei 12.650/2012 (DOU 18/05/2012, na publicação) criou o marco dos 18 anos para o crime
// contra a dignidade sexual; a Lei 14.344/2022 (DOU 25/05/2022, 45 dias) o estendeu ao crime com violência.
var (
	vigencia12650 = time.Date(2012, 5, 18, 0, 0, 0, 0, time.UTC)
	vigencia14344 = time.Date(2022, 7, 9, 0, 0, 0, 0, time.UTC)
)

const (
	termoAcaoAntes    = "Fato (ação proposta antes dos 18 anos da vítima)"
	condicaoAcaoAntes = "contada do fato, com a ação proposta antes dos 18 anos da vítima (CP art. 111, V, parte final); há " +
		"doutrina que só conta do recebimento da denúncia: confira antes de alegar prescrição entre o fato e a denúncia"
)

// leiDosDezoito é a lei que deu o marco dos 18 anos ao crime informado e desde quando ela vale.
func leiDosDezoito(p pedido) (string, time.Time) {
	if p.naturezaMenor == menorViolencia {
		return "Lei 14.344/2022", vigencia14344
	}
	return "Lei 12.650/2012", vigencia12650
}

// acaoAntesDosDezoito diz se a ação penal foi proposta antes de a vítima completar 18 anos (CP art. 111, V, parte final).
func acaoAntesDosDezoito(p pedido) bool {
	proposta := ultimoNaoZero(p.recebimento, p.propositura) // o oferecimento, se informado
	return !proposta.IsZero() && proposta.Before(p.nascVitima.AddDate(18, 0, 0))
}

// termoContraMenor aplica o CP art. 111, V, com a lei da data do fato: a mais grave não retroage (CF art. 5º, XL).
func termoContraMenor(p pedido) marco {
	dezoito := p.nascVitima.AddDate(18, 0, 0)
	lei, desde := leiDosDezoito(p)
	switch {
	case p.fato.Before(desde):
		return marco{"Consumação (fato anterior à " + lei + ", que não retroage)", p.fato}
	case !dezoito.After(p.fato):
		return marco{"Consumação (vítima já com 18 anos)", p.fato}
	case acaoAntesDosDezoito(p):
		return marco{termoAcaoAntes, p.fato}
	}
	return marco{"18 anos da vítima", dezoito}
}

// avisoNatureza: entre as duas leis o marco dos 18 anos só vale para o crime sexual, então a natureza decide o resultado.
func avisoNatureza(p pedido) (string, bool) {
	if p.tipoFato != contraMenor || !p.fato.Before(vigencia14344) || termoContraMenor(p).data.Equal(p.fato) {
		return "", false
	}
	return "Fato entre 18/05/2012 e 08/07/2022: o prazo corre dos 18 anos da vítima porque o crime foi tratado como contra a " +
		"dignidade sexual (Lei 12.650/2012). Se for outro crime com violência, mude a natureza: o prazo corre do fato.", true
}
