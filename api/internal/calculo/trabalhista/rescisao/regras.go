package rescisao

import (
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Modalidades de rescisão (verba.Contrato.Modalidade).
const (
	SemJustaCausa      = "sem_justa_causa"
	PedidoDemissao     = "pedido_demissao"
	JustaCausa         = "justa_causa"
	Acordo484A         = "acordo_484A"
	TerminoPrazo       = "termino_prazo"
	RescisaoAntecipada = "rescisao_antecipada_prazo_empregador"
	RescisaoIndireta   = "rescisao_indireta"
	CulpaReciproca     = "culpa_reciproca"
)

// Tipos de aviso prévio (verba.Contrato.Aviso).
const (
	AvisoIndenizado  = "indenizado"
	AvisoTrabalhado  = "trabalhado"
	AvisoDispensado  = "dispensado_pelo_empregador"
	AvisoNaoCumprido = "nao_cumprido_pelo_empregado"
)

// regras é a linha da matriz de trabalhista.md §2.1 para uma modalidade.
type regras struct {
	avisoDoEmpregador bool     // o empregador deve o aviso (indenizado ou trabalhado)
	fator             *big.Rat // fração do aviso, 13º e férias proporcionais (Súm. 14; 484-A só no aviso)
	soNoAviso         bool     // o fator vale só para o aviso (484-A: 13º e férias integrais)
	decimo            bool     // 13º proporcional devido
	proporcionais     bool     // férias proporcionais devidas
	multaFGTS         int64    // % da multa sobre o FGTS
	fundamento        string
}

// matriz são as regras por modalidade (trabalhista.md §2.1).
var matriz = map[string]regras{
	SemJustaCausa:      {true, rat(1), false, true, true, 40, "CLT arts. 477 e 487; Lei 8.036 art. 18 §1º"},
	RescisaoIndireta:   {true, rat(1), false, true, true, 40, "CLT art. 483 (= sem justa causa); Lei 8.036 art. 18 §1º"},
	PedidoDemissao:     {false, rat(1), false, true, true, 0, "CLT art. 487 §2º; Súmula 261 TST"},
	JustaCausa:         {false, rat(1), false, false, false, 0, "CLT art. 482; Lei 4.090 art. 3º; Súmula 171 TST"},
	Acordo484A:         {true, fracao(1, 2), true, true, true, 20, "CLT art. 484-A I e §1º"},
	TerminoPrazo:       {false, rat(1), false, true, true, 0, "CLT art. 479 a contrario"},
	RescisaoAntecipada: {false, rat(1), false, true, true, 40, "CLT art. 479; Decreto 99.684/1990 art. 14"},
	CulpaReciproca:     {true, fracao(1, 2), false, true, true, 20, "CLT art. 484; Súmula 14 TST; Lei 8.036 art. 18 §2º"},
}

// fatorDasProporcionais é a fração do 13º e das férias proporcionais na modalidade.
func (r regras) fatorDasProporcionais() *big.Rat {
	if r.soNoAviso {
		return rat(1)
	}
	return r.fator
}

// salarioEm é o salário da competência do dia, ou o do último mês anterior com valor; nil se não há.
func salarioEm(c verba.Contrato, t time.Time) *big.Rat {
	alvo, achado := competencia(t), ""
	for mes := range c.Salarios {
		if mes <= alvo && mes > achado {
			achado = mes
		}
	}
	if achado == "" {
		return nil
	}
	return c.Salarios[achado]
}
