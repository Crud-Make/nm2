package prescricaopenal

import (
	"strings"
	"time"
)

const condicaoTransito = "depende do trânsito em julgado para a acusação ou do improvimento do seu recurso (CP art. 110, §1º)"

// especieAbstrata: pela pena máxima, do termo inicial até o trânsito para a acusação, quando a pena aplicada passa a
// regular a prescrição (CP art. 110, §1º).
func especieAbstrata(p pedido) especie {
	e := especie{chave: abstrata, nome: "Abstrata (pretensão punitiva pela pena máxima)", pena: p.maxima.emMeses()}
	e.prazo = calcularPrazo(p, e.pena, false)
	inicio := termoInicial(p)
	if inicio.data.After(p.referencia) {
		e.motivo = "o prazo só começa em " + dataBR(inicio.data) + " (" + inicio.nome + ")"
		return e
	}
	fim := marco{"Trânsito para a acusação", p.transitoAcus}
	if fim.data.IsZero() {
		fim = marco{"Trânsito para ambas as partes", p.transitoAmb}
	}
	e.intervalos = correr(p, e.prazo.meses, inicio, marcosDoProcesso(p), fim)
	if inicio.nome == termoAcaoAntes {
		e.condicao = condicaoAcaoAntes
	}
	return e
}

// especieRetroativa: pela pena aplicada, entre os marcos até a primeira condenação; para fato a partir da Lei
// 12.234/2010, sem o período anterior à denúncia ou queixa.
func especieRetroativa(p pedido) especie {
	e := especie{chave: retroativa, nome: "Retroativa (pena aplicada, para trás)"}
	cond := primeiraCondenacao(p)
	if cond.IsZero() {
		e.motivo = "sem sentença ou acórdão condenatório"
		return e
	}
	e.pena = penaAplicada(p)
	e.prazo = calcularPrazo(p, e.pena, false)
	proc := marcosDoProcesso(p)[:3] // recebimento, pronúncia e confirmação
	inicio, meio := proc[0], proc[1:]
	if p.fato.Before(vigencia12234) {
		inicio, meio = termoInicial(p), proc
	}
	e.intervalos = correr(p, e.prazo.meses, inicio, meio, marco{nomeCondenacao(p), cond})
	if p.transitoAcus.IsZero() {
		e.condicao = condicaoTransito
	}
	return e
}

// especieIntercorrente: pela pena aplicada, da primeira condenação ao trânsito para ambas as partes.
func especieIntercorrente(p pedido) especie {
	e := especie{chave: intercorrente, nome: "Intercorrente (pena aplicada, depois da sentença)"}
	cond := primeiraCondenacao(p)
	if cond.IsZero() {
		e.motivo = "sem sentença ou acórdão condenatório"
		return e
	}
	e.pena = penaAplicada(p)
	e.prazo = calcularPrazo(p, e.pena, false)
	var meio []marco
	if !p.sentenca.IsZero() {
		meio = []marco{{"Acórdão condenatório", p.acordao}}
	}
	e.intervalos = correr(p, e.prazo.meses, marco{nomeCondenacao(p), cond}, meio,
		marco{"Trânsito para ambas as partes", p.transitoAmb})
	if p.transitoAcus.IsZero() {
		e.condicao = condicaoTransito
	}
	return e
}

func nomeCondenacao(p pedido) string {
	if p.sentenca.IsZero() {
		return "Acórdão condenatório"
	}
	return "Sentença condenatória"
}

// modulacao788 é o corte do Tema 788 STF: com o trânsito para a acusação depois dele, a executória só corre do
// trânsito para ambas as partes; antes, do trânsito para a acusação (CP art. 112, I, literal).
var modulacao788 = time.Date(2020, 11, 12, 0, 0, 0, 0, time.UTC)

// termoExecutoria escolhe o termo inicial da executória pelo Tema 788.
func termoExecutoria(p pedido) marco {
	if p.transitoAcus.After(modulacao788) {
		return marco{"Trânsito para ambas as partes", p.transitoAmb}
	}
	return marco{"Trânsito para a acusação", p.transitoAcus}
}

// especieExecutoria: pela pena aplicada (+1/3 do reincidente), do termo do Tema 788 até o início do cumprimento,
// interrompida pela reincidência.
func especieExecutoria(p pedido) especie {
	e := especie{chave: executoria, nome: "Executória (pretensão executória)"}
	inicio := termoExecutoria(p)
	if p.transitoAcus.IsZero() || inicio.data.IsZero() {
		e.motivo = "sem " + strings.ToLower(inicio.nome[:1]) + inicio.nome[1:]
		return e
	}
	e.pena = penaAplicada(p)
	e.prazo = calcularPrazo(p, e.pena, true)
	e.intervalos = correr(p, e.prazo.meses, inicio, []marco{{"Reincidência", p.reincidencia}},
		marco{"Início do cumprimento", p.inicioCumpr})
	return e
}

// especieRestante: depois da fuga ou da revogação, pelo restante da pena (CP arts. 112, II, e 113).
func especieRestante(p pedido) especie {
	e := especie{chave: restanteCP113, nome: "Executória pelo restante da pena (CP art. 113)", pena: p.restante.emMeses()}
	e.prazo = calcularPrazo(p, e.pena, true)
	e.intervalos = correr(p, e.prazo.meses, marco{"Fuga ou revogação", p.interrupcao},
		[]marco{{"Reincidência", p.reincidencia}}, marco{"Continuação do cumprimento", p.continuacao})
	return e
}

func dataBR(d time.Time) string { return d.Format("02/01/2006") }
