package alimentos

import (
	"math/big"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/calculo/civel"
)

// Limites da spec 094 (cenário 42) e da peça comum do cível (juros legais desde 11/01/2003).
const (
	maxCompetencias = 600
	maxPagamentos   = 1200
	maxObservacoes  = 4000
)

var inicioDasRegras = time.Date(2003, time.January, 11, 0, 0, 0, 0, time.UTC)

// pago é um pagamento validado; indicada vale só com temIndicada.
type pago struct {
	ordem       int
	data        time.Time
	valor       *big.Rat
	indicada    mes
	temIndicada bool
	capital     bool
}

// pedido é o formulário validado, com os padrões já resolvidos.
type pedido struct {
	f                          formulario
	hoje                       time.Time
	nascimento, titulo         time.Time
	vinculo                    string
	emancipacao                time.Time
	inicio, fim, ajuizamento   time.Time
	modalidade                 string
	valor, percentual          *big.Rat
	dia                        int
	incide13, incideFerias     bool
	mesFerias                  time.Month
	rendimentos                map[mes]*big.Rat
	pagamentos                 []pago
	rito                       string
	prescricao                 bool
	honorariosPrisao, multaPen bool
	criterios                  civel.Criterios
}

// referencia é a data que separa os ritos e mede a prescrição: o ajuizamento ou, sem ele, a data final.
func (p pedido) referencia() time.Time {
	if p.ajuizamento.IsZero() {
		return p.fim
	}
	return p.ajuizamento
}

// validar confere o formulário campo a campo e devolve o primeiro erro, sem calcular nada (cenário 4).
func validar(f formulario, hoje time.Time) (pedido, error) {
	p := pedido{f: f, hoje: hoje}
	passos := []func(*pedido) error{validarProcesso, validarPeriodo, validarModalidade, validarExtras,
		validarRendimentos, validarPagamentos, validarExecucao, validarCriterios, validarObservacoes}
	for _, passo := range passos {
		if err := passo(&p); err != nil {
			return pedido{}, err
		}
	}
	return p, nil
}

func validarProcesso(p *pedido) error {
	var err error
	if p.nascimento, err = data("dataNascimentoAlimentando", p.f.DataNascimentoAlimentando, false); err != nil {
		return err
	}
	if p.titulo, err = data("tituloData", p.f.TituloData, true); err != nil {
		return err
	}
	if p.vinculo, err = opcao("vinculoAlimentante", p.f.VinculoAlimentante, vinculoPoderFamiliar,
		vinculoPoderFamiliar, vinculoOutro); err != nil {
		return err
	}
	if p.emancipacao, err = data("dataEmancipacao", p.f.DataEmancipacao, false); err != nil {
		return err
	}
	if !p.emancipacao.IsZero() && p.emancipacao.Before(p.nascimento) {
		return erro("dataEmancipacao", "anterior ao nascimento")
	}
	return nil
}

func validarPeriodo(p *pedido) error {
	var err error
	if p.inicio, err = data("inicio", p.f.Inicio, true); err != nil {
		return err
	}
	if p.inicio.Before(inicioDasRegras) {
		return erro("inicio", "período anterior a 11/01/2003 ainda não é calculado")
	}
	if p.fim, err = data("fim", p.f.Fim, true); err != nil {
		return err
	}
	switch {
	case p.fim.Before(p.inicio):
		return erro("fim", "anterior ao início do período")
	case int(mesDe(p.fim)-mesDe(p.inicio))+1 > maxCompetencias:
		return erro("fim", "o limite é de 600 competências (50 anos)")
	case !p.nascimento.IsZero() && p.nascimento.After(p.fim):
		return erro("dataNascimentoAlimentando", "posterior à data final do cálculo")
	}
	return nil
}

func validarModalidade(p *pedido) error {
	var err error
	p.modalidade, err = opcao("modalidade", p.f.Modalidade, "", valorFixo, percentualSM, percentualRendiment)
	switch {
	case err != nil:
		return err
	case p.modalidade == "":
		return erro("modalidade", "obrigatório")
	case p.modalidade == valorFixo:
		p.valor, err = positivo("valor", p.f.Valor)
	default:
		p.percentual, err = positivo("percentual", p.f.Percentual)
		if err == nil && p.percentual.Cmp(rat(100)) > 0 {
			err = erro("percentual", "até 100%")
		}
	}
	if err != nil {
		return err
	}
	p.dia, err = inteiro("diaVencimento", p.f.DiaVencimento, 1, 31, true)
	return err
}

func validarObservacoes(p *pedido) error {
	if utf8.RuneCountInString(p.f.Observacoes) > maxObservacoes {
		return erro("observacoes", "até 4000 caracteres")
	}
	return nil
}

// positivo lê um número obrigatório maior que zero.
func positivo(campo string, n numero) (*big.Rat, error) {
	v, ok := n.rat()
	switch {
	case !ok:
		return nil, erro(campo, "valor inválido")
	case v == nil:
		return nil, erro(campo, "obrigatório")
	case v.Sign() <= 0:
		return nil, erro(campo, "deve ser maior que zero")
	}
	return v, nil
}

// inteiro lê um inteiro entre lo e hi; vazio opcional é 0.
func inteiro(campo string, n numero, lo, hi int64, obrigatorio bool) (int, error) {
	v, ok := n.rat()
	switch {
	case !ok:
		return 0, erro(campo, "valor inválido")
	case v == nil && obrigatorio:
		return 0, erro(campo, "obrigatório")
	case v == nil:
		return 0, nil
	case !v.IsInt() || v.Num().Int64() < lo || v.Num().Int64() > hi:
		return 0, erro(campo, "inteiro entre "+itoa(int(lo))+" e "+itoa(int(hi)))
	}
	return int(v.Num().Int64()), nil
}
