// Package verba tem os tipos que as peças do cálculo trabalhista trocam entre si (spec 094, etapa 4).
//
// As peças: rescisao (verbas rescisórias, aviso, FGTS rescisório, multas 477 e 467), jornada (horas extras, DSR,
// noturno, insalubridade, periculosidade e reflexos), liquidacao (prescrição, correção, juros, INSS e IRRF) e o
// motor trabalhista, que lê o formulário, chama as três e monta o resultado.
package verba

import (
	"math/big"
	"time"
)

// Contrato são os dados do contrato que todas as peças usam.
type Contrato struct {
	Admissao    time.Time
	Dispensa    time.Time // último dia trabalhado ou data do aviso
	Ajuizamento time.Time
	DataCalculo time.Time // atualizar até
	Modalidade  string    // sem_justa_causa, pedido_demissao, justa_causa, acordo_484A, termino_prazo, rescisao_antecipada_prazo_empregador, rescisao_indireta, culpa_reciproca
	Aviso       string    // indenizado, trabalhado, dispensado_pelo_empregador, nao_cumprido_pelo_empregado
	DiasDeAviso int       // Lei 12.506/2011, preenchido pela rescisao
	// Salarios é o salário-base por competência "aaaa-mm"; o mês sem valor usa o último anterior.
	Salarios        map[string]*big.Rat
	JornadaSemanal  int    // 44, 40, 36 ou 30
	Categoria       string // comum, bancario_6h, bancario_8h, rural, domestico
	SimplesNacional bool
}

// QuinquenalVencida diz se a pretensão nascida em inicio ficou fora dos 5 anos antes da ação (CF art. 7º XXIX); eles
// contam do ajuizamento, não da extinção (Súm. 308 I TST).
func (c Contrato) QuinquenalVencida(inicio time.Time) bool {
	return inicio.Before(c.Ajuizamento.AddDate(-5, 0, 0))
}

// Parcela é um valor devido, com a época própria e onde ele incide.
type Parcela struct {
	Rubrica     string // ex.: saldo_salario, aviso_previo, decimo_terceiro, ferias_vencidas, horas_extras_50, dsr_horas_extras
	Descricao   string
	Competencia string    // "aaaa-mm" do mês a que se refere; "aaaa-13" para o 13º (INSS por competência)
	Vencimento  time.Time // época própria (trabalhista.md §4): início da correção
	Prescricao  time.Time // de quando conta a prescrição, se não é do vencimento (férias, CLT art. 149); zero = Vencimento
	Quantidade  string    // ex.: "36 dias", "4/12", "12,5 h" (só para mostrar)
	Valor       *big.Rat  // nominal, sem correção
	Salarial    bool      // incide INSS (Lei 8.212 art. 28)
	Tributavel  bool      // incide IRRF
	IncideFGTS  bool
	Fundamento  string
}
