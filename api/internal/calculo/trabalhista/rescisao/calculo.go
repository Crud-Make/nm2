package rescisao

import (
	"math/big"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// calculo é o estado de uma rescisão em andamento.
type calculo struct {
	c          verba.Contrato
	e          Entrada
	r          regras
	salario    *big.Rat  // salário-base da competência da dispensa (remuneração das rescisórias)
	projetada  time.Time // fim do contrato com o aviso indenizado projetado (OJ 82/83)
	vencimento time.Time // término + 10 dias (CLT art. 477 §6º; trabalhista.md §4)
	parcelas   []verba.Parcela
	criterios  []motor.Criterio
}

// natureza é onde a parcela incide (trabalhista.md §6.1 e §6.2).
type natureza struct{ salarial, tributavel, fgts bool }

var (
	salarialPlena = natureza{true, true, true} // saldo e 13º
	soFGTS        = natureza{false, false, true}
	indenizatoria = natureza{}
)

// rescisoria acrescenta uma parcela rescisória: competência da dispensa e vencimento das rescisórias.
func (k *calculo) rescisoria(rubrica, descricao, qtd string, valor *big.Rat, n natureza, fundamento string) {
	k.parcela(verba.Parcela{Rubrica: rubrica, Descricao: descricao, Competencia: competencia(k.c.Dispensa),
		Vencimento: k.vencimento, Quantidade: qtd, Valor: valor, Fundamento: fundamento}, n)
}

// parcela acrescenta a parcela com a natureza, em centavos; valor zero não entra.
func (k *calculo) parcela(p verba.Parcela, n natureza) {
	p.Valor = centavos(p.Valor)
	if p.Valor.Sign() == 0 {
		return
	}
	p.Salarial, p.Tributavel, p.IncideFGTS = n.salarial, n.tributavel, n.fgts
	k.parcelas = append(k.parcelas, p)
}

// criterio registra uma linha do quadro "Critérios adotados"; conferido=false marca a fonte "não conferido".
func (k *calculo) criterio(chave, rotulo, escolha, fonte string, padrao, conferido bool) {
	if !conferido {
		fonte += " (não conferido)"
	}
	k.criterios = append(k.criterios, motor.Criterio{Chave: chave, Rotulo: rotulo, Escolha: escolha, Fonte: fonte,
		Padrao: padrao})
}

// liquido é a soma das parcelas das rubricas, já com as linhas negativas do TRCT e sem as férias prescritas.
func (k *calculo) liquido(rubricas ...string) *big.Rat {
	t := new(big.Rat)
	for _, p := range k.parcelas {
		if slices.Contains(rubricas, p.Rubrica) && (!k.e.PrescricaoQuinquenal || !k.prescrita(p)) {
			t.Add(t, p.Valor)
		}
	}
	return t
}

// prescrita diz se a parcela tem prescrição própria (férias) e ela passou dos 5 anos.
func (k *calculo) prescrita(p verba.Parcela) bool {
	return !p.Prescricao.IsZero() && k.c.QuinquenalVencida(p.Prescricao)
}
