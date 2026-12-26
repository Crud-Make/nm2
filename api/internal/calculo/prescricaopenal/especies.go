package prescricaopenal

import (
	"math/big"
	"time"
)

// Chaves das espécies, na ordem do resultado (criminal.md §5.2).
const (
	abstrata      = "abstrata"
	retroativa    = "retroativa"
	intercorrente = "intercorrente"
	executoria    = "executoria"
	restanteCP113 = "executoriaRestante"
)

// marco é um ato com data: termo inicial, causa interruptiva ou o fim da contagem.
type marco struct {
	nome string
	data time.Time
}

// intervalo é o trecho entre dois marcos com o prazo contado a partir do primeiro.
type intervalo struct {
	de, ate   marco
	aberto    bool // ate é a data de referência, não um marco
	c         contagem
	prescreve bool
}

// especie é uma prescrição contada: pena, prazo, intervalos e, se não calculada, o porquê.
type especie struct {
	chave, nome string
	motivo      string // não calculada: o que falta
	condicao    string // calculada, mas depende de um ato ainda não informado
	pena        *big.Rat
	prazo       prazo
	intervalos  []intervalo
}

// calcularEspecies conta as quatro espécies e, com fuga ou revogação, a executória pelo restante.
func calcularEspecies(p pedido) []especie {
	out := []especie{especieAbstrata(p), especieRetroativa(p), especieIntercorrente(p), especieExecutoria(p)}
	if !p.interrupcao.IsZero() {
		out = append(out, especieRestante(p))
	}
	return out
}

// correr monta os intervalos de inicio até fim (ou a data de referência), cortados pelos marcos do meio.
func correr(p pedido, meses int, inicio marco, meio []marco, fim marco) []intervalo {
	pts := []marco{inicio}
	for _, m := range meio {
		if !m.data.IsZero() && m.data.After(pts[len(pts)-1].data) && (fim.data.IsZero() || m.data.Before(fim.data)) {
			pts = append(pts, m)
		}
	}
	aberto := fim.data.IsZero()
	if aberto {
		fim = marco{nome: "Data de referência", data: p.referencia}
	}
	pts = append(pts, fim)
	out := make([]intervalo, 0, len(pts)-1)
	for i := 0; i+1 < len(pts); i++ {
		de, ate := pts[i], pts[i+1]
		c := contar(de.data, meses, ate.data, p.suspensoes)
		out = append(out, intervalo{de: de, ate: ate, aberto: aberto && i+2 == len(pts), c: c, prescreve: c.fim.Before(ate.data)})
	}
	return out
}

// termoInicial é o começo da prescrição antes do trânsito (CP art. 111).
func termoInicial(p pedido) marco {
	switch p.tipoFato {
	case tentado:
		return marco{"Último ato da tentativa", p.fato}
	case permanente:
		return marco{"Cessação da permanência", p.fato}
	case continuado:
		return marco{"Fato (crime isolado)", p.fato}
	case contraMenor:
		if p.fato.Before(vigencia14344) {
			return marco{"Consumação (fato anterior à redação atual do CP art. 111, V)", p.fato}
		}
		dezoito := p.nascVitima.AddDate(18, 0, 0)
		proposta := ultimoNaoZero(p.recebimento, p.propositura) // o oferecimento, se informado
		if (!proposta.IsZero() && proposta.Before(dezoito)) || !dezoito.After(p.fato) {
			return marco{"Fato (ação proposta antes dos 18 anos da vítima)", p.fato}
		}
		return marco{"18 anos da vítima", dezoito}
	}
	return marco{"Consumação", p.fato}
}

// penaAplicada é a pena da condenação; no continuado, sem o acréscimo do art. 71 (CP art. 119).
func penaAplicada(p pedido) *big.Rat {
	r := p.aplicada.emMeses()
	if p.acrescimo != nil {
		r.Quo(r, new(big.Rat).Add(big.NewRat(1, 1), p.acrescimo))
	}
	return r
}

func marcosDoProcesso(p pedido) []marco {
	return []marco{
		{"Recebimento da denúncia", p.recebimento}, {"Pronúncia", p.pronuncia},
		{"Confirmação da pronúncia", p.confirmacao}, {"Sentença condenatória", p.sentenca},
		{"Acórdão condenatório", p.acordao},
	}
}
