package previdenciario

import (
	"math/big"
	"time"
	"unicode/utf8"
)

// Limites da spec 094 (cenário 42) e do v1 (previdenciario.md §1.1: sem tabela anterior a set./2006).
const (
	maxCompetencias = 600
	maxAnos         = 51 // 600 competências tocam no máximo 51 anos
	maxObservacoes  = 4000
)

var inicioDasRegras = time.Date(2006, time.September, 1, 0, 0, 0, 0, time.UTC)

// pedido é o formulário validado, com os critérios já resolvidos para o padrão quando vazios.
type pedido struct {
	f                     formulario
	assistencial          bool
	dib, fim              time.Time
	rmi                   *big.Rat
	conta                 mes
	ajuizamento           time.Time
	citacao, inicioJuros  string
	der, decisao          time.Time
	recebidos             map[mes]*big.Rat
	decimosRecebidos      map[int]*big.Rat
	posAgo                PosAgosto2025
	proRata, reajusteProp bool
	soAposCitacao         bool
	honorarios            *big.Rat
	marco                 time.Time
	truncar, decimoProp   bool
}

// validar confere o formulário campo a campo e devolve o primeiro erro, sem calcular nada (cenário 4).
func validar(f formulario, hoje time.Time) (pedido, error) {
	p := pedido{f: f}
	passos := []func(*pedido, time.Time) error{validarPeriodo, validarConta, validarProcesso, validarSuspensao,
		validarCriterios, validarJuros, validarHonorarios, validarRecebidos, validarDecimosRecebidos,
		validarObservacoes}
	for _, passo := range passos {
		if err := passo(&p, hoje); err != nil {
			return pedido{}, err
		}
	}
	return p, nil
}

// data lê uma data do formulário; obrigatória vazia é erro.
func data(campo, s string, obrigatoria bool) (time.Time, error) {
	if s == "" {
		if obrigatoria {
			return time.Time{}, erro(campo, "obrigatório")
		}
		return time.Time{}, nil
	}
	d, ok := lerData(s)
	if !ok {
		return time.Time{}, erro(campo, "data inválida (AAAA-MM-DD)")
	}
	return d, nil
}

func validarPeriodo(p *pedido, _ time.Time) error {
	nat, err := opcao("natureza", p.f.Natureza, naturezaPrevidenciaria, naturezaPrevidenciaria, naturezaAssistencial)
	if err != nil {
		return err
	}
	p.assistencial = nat == naturezaAssistencial
	if p.dib, err = data("dib", p.f.DIB, true); err != nil {
		return err
	}
	if p.dib.Before(inicioDasRegras) {
		return erro("dib", "DIB anterior a set./2006 ainda não é calculada")
	}
	if p.fim, err = data("dataFinal", p.f.DataFinal, true); err != nil {
		return err
	}
	if p.fim.Before(p.dib) {
		return erro("dataFinal", "anterior à DIB")
	}
	if n := int(mesDe(p.fim)-mesDe(p.dib)) + 1; n > maxCompetencias {
		return erro("dataFinal", "o limite é de 600 competências (50 anos)")
	}
	if p.assistencial {
		return nil
	}
	rmi, ok := p.f.RMI.rat()
	switch {
	case !ok:
		return erro("rmi", "valor inválido")
	case rmi == nil:
		return erro("rmi", "obrigatório")
	case rmi.Sign() <= 0:
		return erro("rmi", "deve ser maior que zero")
	}
	p.rmi = rmi
	return nil
}

func validarConta(p *pedido, hoje time.Time) error {
	if p.f.DataConta == "" {
		p.conta = mesDe(hoje) - 1
	} else {
		m, ok := lerMes(p.f.DataConta)
		if !ok {
			return erro("dataConta", "mês inválido (AAAA-MM)")
		}
		p.conta = m
	}
	if p.conta < mesDe(p.fim) {
		return erro("dataConta", "anterior ao último mês devido")
	}
	return nil
}

func validarProcesso(p *pedido, _ time.Time) error {
	var err error
	if p.ajuizamento, err = data("dataAjuizamento", p.f.DataAjuizamento, true); err != nil {
		return err
	}
	if _, err = data("dataCitacao", p.f.DataCitacao, false); err != nil {
		return err
	}
	p.citacao = p.f.DataCitacao
	_, err = data("dataSentenca", p.f.DataSentenca, false)
	return err
}

// validarSuspensao: a DER e a decisão administrativa vêm juntas (Decreto 20.910/32, art. 4º).
func validarSuspensao(p *pedido, _ time.Time) error {
	var err error
	if p.der, err = data("der", p.f.DER, false); err != nil {
		return err
	}
	if p.decisao, err = data("decisaoAdministrativa", p.f.DecisaoAdministrativa, false); err != nil {
		return err
	}
	switch {
	case p.der.IsZero() && !p.decisao.IsZero():
		return erro("der", "informe a DER junto com a decisão administrativa")
	case !p.der.IsZero() && p.decisao.IsZero():
		return erro("decisaoAdministrativa", "informe a decisão junto com a DER")
	case p.decisao.Before(p.der):
		return erro("decisaoAdministrativa", "anterior à DER")
	}
	return nil
}

func validarObservacoes(p *pedido, _ time.Time) error {
	if utf8.RuneCountInString(p.f.Observacoes) > maxObservacoes {
		return erro("observacoes", "até 4000 caracteres")
	}
	return nil
}
