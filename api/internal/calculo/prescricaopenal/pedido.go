package prescricaopenal

import (
	"math/big"
	"time"
)

// pedido é o formulário validado.
type pedido struct {
	crime                     string
	maxima, aplicada          penaAMD
	restante                  penaAMD
	tipoFato                  string
	fato                      time.Time
	acrescimo                 *big.Rat // fração do art. 71 no continuado; nil nos demais
	naturezaMenor             string
	nascVitima, propositura   time.Time
	nascReu                   time.Time
	reincidente, violSexual   bool
	referencia                time.Time
	recebimento, pronuncia    time.Time
	confirmacao               time.Time
	sentenca, acordao         time.Time
	transitoAcus, transitoAmb time.Time
	inicioCumpr, interrupcao  time.Time
	continuacao, reincidencia time.Time
	suspensoes                []suspensao
	limitadas366              bool // alguma suspensão do art. 366 passou do limite do Tema 438
}

// validar confere o formulário e devolve o pedido, ou o ErroDeCampo do primeiro problema (cenário 4).
func validar(f formulario, hoje time.Time) (pedido, error) {
	var p pedido
	var err error
	p.crime = f.Crime
	if p.maxima, err = lerPena("penaMaxima", f.PenaMaximaAnos, f.PenaMaximaMeses, f.PenaMaximaDias); err != nil {
		return p, err
	}
	if p.maxima.vazia() {
		return p, erro("penaMaximaAnos", "obrigatório: informe a pena máxima em abstrato")
	}
	if p.aplicada, err = lerPena("penaAplicada", f.PenaAplicadaAnos, f.PenaAplicadaMeses, f.PenaAplicadaDias); err != nil {
		return p, err
	}
	if p.restante, err = lerPena("penaRestante", f.PenaRestanteAnos, f.PenaRestanteMeses, f.PenaRestanteDias); err != nil {
		return p, err
	}
	if err = validarFato(&p, f, hoje); err != nil {
		return p, err
	}
	if err = lerMarcos(&p, f); err != nil {
		return p, err
	}
	if err = validarMarcos(p); err != nil {
		return p, err
	}
	if p.suspensoes, err = lerSuspensoes(f.Suspensoes, p.fato, p.referencia); err != nil {
		return p, err
	}
	if err = conferirSuspensoes(p); err != nil {
		return p, err
	}
	limitar366(&p)
	return p, nil
}

func lerPena(prefixo string, a, m, d numero) (penaAMD, error) {
	var p penaAMD
	var err error
	if p.anos, err = inteiro(prefixo+"Anos", a); err != nil {
		return p, err
	}
	if p.meses, err = inteiro(prefixo+"Meses", m); err != nil {
		return p, err
	}
	p.dias, err = inteiro(prefixo+"Dias", d)
	return p, err
}

// validarFato lê o tipo e a data do fato, a data de referência e os dados do réu e da vítima.
func validarFato(p *pedido, f formulario, hoje time.Time) error {
	var err error
	if p.tipoFato, err = opcao("tipoFato", f.TipoFato, consumado, consumado, tentado, permanente, continuado,
		contraMenor); err != nil {
		return err
	}
	if p.fato, err = obrigatoria("dataFato", f.DataFato); err != nil {
		return err
	}
	p.referencia = time.Date(hoje.Year(), hoje.Month(), hoje.Day(), 0, 0, 0, 0, time.UTC)
	if f.DataReferencia != "" {
		if p.referencia, err = dataEm("dataReferencia", f.DataReferencia); err != nil {
			return err
		}
	}
	if p.fato.After(p.referencia) {
		return erro("dataFato", "depois da data de referência")
	}
	if p.nascReu, err = dataEm("dataNascimentoReu", f.DataNascimentoReu); err != nil {
		return err
	}
	if !p.nascReu.IsZero() && !p.nascReu.Before(p.fato) {
		return erro("dataNascimentoReu", "precisa ser anterior ao fato")
	}
	p.reincidente, p.violSexual = f.Reincidente, f.ViolenciaSexualMulher
	return lerTipoFato(p, f)
}

// lerTipoFato lê os campos que só valem para o continuado e o crime contra criança ou adolescente (cenário 5).
func lerTipoFato(p *pedido, f formulario) error {
	var err error
	switch p.tipoFato {
	case continuado:
		fr, err := opcao("acrescimoContinuidade", f.AcrescimoContinuidade, "1/6", "1/6", "1/5", "1/4", "1/3", "1/2", "2/3")
		if err != nil {
			return err
		}
		p.acrescimo, _ = new(big.Rat).SetString(fr)
	case contraMenor:
		if p.naturezaMenor, err = opcao("naturezaContraMenor", f.NaturezaContraMenor, menorSexual, menorSexual,
			menorViolencia); err != nil {
			return err
		}
		if p.nascVitima, err = obrigatoria("dataNascimentoVitima", f.DataNascimentoVitima); err != nil {
			return err
		}
		if p.nascVitima.After(p.fato) {
			return erro("dataNascimentoVitima", "depois do fato")
		}
		if p.propositura, err = dataEm("dataPropositura", f.DataPropositura); err != nil {
			return err
		}
	}
	return nil
}

func obrigatoria(campo, s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, erro(campo, "obrigatório")
	}
	return dataEm(campo, s)
}
