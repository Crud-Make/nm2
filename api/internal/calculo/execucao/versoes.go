package execucao

import (
	"math/big"
	"time"
)

// Reincidência como o formulário pede: específica é em crime da mesma natureza (hediondo, ou com violência).
const (
	primario              = "primario"
	reincidenteGenerico   = "reincidente"
	reincidenteEspecifico = "reincidente_especifico"
)

// perfil é o que a tabela de criminal.md §2.2 usa para achar o inciso de cada condenação.
type perfil struct {
	hediondo, morte, violencia, feminicidio, comando, milicia, tituloXII, especial bool
	reincidencia                                                                   string
}

func (p perfil) primario() bool      { return p.reincidencia == primario }
func (p perfil) especifico() bool    { return p.reincidencia == reincidenteEspecifico }
func (p perfil) hediondoAmplo() bool { return p.hediondo || p.feminicidio || p.comando }
func (p perfil) hed() bool           { return p.hediondo || p.feminicidio }
func (p perfil) hediondoMorte() bool { return p.hed() && p.morte }

// regra é o requisito objetivo de uma versão para um perfil: fração, texto, inciso e vedação do livramento.
type regra struct {
	pct    *big.Rat
	texto  string
	inciso string
	vedaLC bool
}

// versao é uma linha da tabela datada (regra geral 2): vigência pela data do fato, fonte e o inciso por perfil.
type versao struct {
	chave, nome, fonte string
	de, ate            time.Time
	regra              func(perfil) regra
}

func dia(a int, m time.Month, d int) time.Time { return time.Date(a, m, d, 0, 0, 0, 0, time.UTC) }

func pctDe(num, den int64, texto, inciso string, veda bool) regra {
	return regra{pct: big.NewRat(num, den), texto: texto, inciso: inciso, vedaLC: veda}
}

func porCento(n int64, inciso string, veda bool) regra {
	return pctDe(n, 100, big.NewRat(n, 1).FloatString(0)+"%", inciso, veda)
}

// versoes é a tabela de criminal.md §2.1, conferida no Planalto em 20/12/2026; ate zero é a versão vigente.
var versoes = []versao{
	{chave: "V0", nome: "LEP original / Lei 10.792/2003", ate: dia(2007, 3, 28), regra: regraV0,
		fonte: "LEP art. 112 (texto revogado); Súmula 471 STJ; SV 26"},
	{chave: "V1", nome: "Lei 11.464/2007", de: dia(2007, 3, 29), ate: dia(2020, 1, 22), regra: regraV1,
		fonte: "Lei 8.072 art. 2º §2º (red. Lei 11.464/2007, DOU 29/03/2007)"},
	{chave: "V2", nome: "Lei 13.964/2019 (Pacote Anticrime)", de: dia(2020, 1, 23), ate: dia(2024, 10, 9),
		regra: func(p perfil) regra { return regraV2(p, false) }, fonte: "LEP art. 112 I–VIII (Lei 13.964/2019, art. 20)"},
	{chave: "V2b", nome: "Lei 14.994/2024 (feminicídio, VI-A)", de: dia(2024, 10, 10), ate: dia(2026, 3, 24),
		regra: func(p perfil) regra { return regraV2(p, true) }, fonte: "LEP art. 112 VI-A (Lei 14.994/2024, DOU 10/10/2024)"},
	{chave: "V3", nome: "Lei 15.358/2026", de: dia(2026, 3, 25), ate: dia(2026, 5, 7), regra: regraV3,
		fonte: "LEP art. 112 V–VIII (Lei 15.358/2026, art. 35, DOU 25/03/2026)"},
	{chave: "V4", nome: "Lei 15.402/2026", de: dia(2026, 5, 8), regra: regraV4,
		fonte: "LEP art. 112 caput e I–III (Lei 15.402/2026, DOU 08/05/2026); ADIs 7966 a 7969 julgadas improcedentes (STF, 15/12/2026)"},
}

// regraV0: hediondo de fato anterior à Lei 11.464 progride pelo art. 112 da LEP (Súmula 471 STJ; SV 26).
func regraV0(perfil) regra {
	return pctDe(1, 6, "1/6", "LEP art. 112 caput (red. Lei 10.792/2003)", false)
}

func regraV1(p perfil) regra {
	switch {
	case p.hediondoAmplo() && !p.primario():
		return pctDe(3, 5, "3/5", "Lei 8.072 art. 2º §2º (reincidente)", false)
	case p.hediondoAmplo():
		return pctDe(2, 5, "2/5", "Lei 8.072 art. 2º §2º (primário)", false)
	}
	return pctDe(1, 6, "1/6", "LEP art. 112 caput", false)
}

// regraV2 é a Lei 13.964; comVIA liga o inciso VI-A da Lei 14.994 (feminicídio de primário, 55%).
func regraV2(p perfil, comVIA bool) regra {
	if p.especial && !p.violencia {
		return pctDe(1, 8, "1/8", "LEP art. 112 §3º", false)
	}
	if r, ok := hediondoV2(p, comVIA); ok {
		return r
	}
	return comumV2(p)
}

// hediondoV2: reincidente genérico em hediondo fica no V sem morte (Tema 1.084 STJ) e no VI a com morte (padrão,
// a favor do réu); ok falso se o perfil é comum.
func hediondoV2(p perfil, comVIA bool) (regra, bool) {
	switch {
	case comVIA && p.feminicidio && !p.especifico():
		return porCento(55, "LEP art. 112 VI-A", true), true
	case p.hediondoMorte() && p.especifico():
		return porCento(70, "LEP art. 112 VIII", true), true
	case p.hediondoMorte():
		return porCento(50, "LEP art. 112 VI a", true), true
	case p.comando:
		return porCento(50, "LEP art. 112 VI b", false), true
	case p.milicia:
		return porCento(50, "LEP art. 112 VI c", false), true
	case p.hed() && p.especifico():
		return porCento(60, "LEP art. 112 VII", false), true
	case p.hed():
		return porCento(40, "LEP art. 112 V", false), true
	}
	return regra{}, false
}

// comumV2: reincidente genérico em crime violento vai ao IV (30%), pelo texto; não há tese vinculante.
func comumV2(p perfil) regra {
	switch {
	case p.violencia && p.primario():
		return porCento(25, "LEP art. 112 III", false)
	case p.violencia:
		return porCento(30, "LEP art. 112 IV", false)
	case p.primario():
		return porCento(16, "LEP art. 112 I", false)
	}
	return porCento(20, "LEP art. 112 II", false)
}

// hediondoV3 são os incisos V a VIII da Lei 15.358, mantidos pela Lei 15.402; ok falso se o perfil é comum.
func hediondoV3(p perfil) (regra, bool) {
	switch {
	case p.especial && !p.violencia:
		return pctDe(1, 8, "1/8", "LEP art. 112 §3º", false), true
	case p.hediondoMorte() && p.especifico():
		return porCento(85, "LEP art. 112 VIII", true), true
	case p.feminicidio && !p.especifico():
		return porCento(75, "LEP art. 112 VI d", true), true
	case p.hediondoMorte():
		return porCento(75, "LEP art. 112 VI a", true), true
	case p.comando:
		return porCento(75, "LEP art. 112 VI b", true), true
	case p.milicia:
		return porCento(75, "LEP art. 112 VI c", false), true
	case p.hed() && p.especifico():
		return porCento(80, "LEP art. 112 VII", false), true
	case p.hed():
		return porCento(70, "LEP art. 112 V", false), true
	}
	return regra{}, false
}

func regraV3(p perfil) regra {
	if r, ok := hediondoV3(p); ok {
		return r
	}
	return comumV2(p)
}

// regraV4: caput de 1/6 e incisos I a III da Lei 15.402; o Título XII fica fora de I e II.
func regraV4(p perfil) regra {
	if r, ok := hediondoV3(p); ok {
		return r
	}
	switch {
	case !p.primario() && p.violencia && !p.tituloXII:
		return porCento(30, "LEP art. 112 II (red. Lei 15.402/2026)", false)
	case !p.primario():
		return porCento(20, "LEP art. 112 III (red. Lei 15.402/2026)", false)
	case p.violencia && !p.tituloXII:
		return porCento(25, "LEP art. 112 I (red. Lei 15.402/2026)", false)
	}
	return pctDe(1, 6, "1/6", "LEP art. 112 caput (red. Lei 15.402/2026)", false)
}
