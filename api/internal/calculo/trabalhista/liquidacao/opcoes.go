package liquidacao

import (
	"math/big"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Regimes de correção e juros (trabalhista.md §5).
const (
	RegimeTST713 = "TST_SDI1_713" // padrão: ADC 58 + E-ED-RR-713-03.2010.5.04.0029 (§5.3)
	RegimeTitulo = "titulo"       // índices fixados no título: sobrepõem tudo (regra geral 3)
)

// Opções da fase pré-judicial a partir de 30/08/2024 (§5.2); até 29/08/2024 é sempre IPCA-E + TR.
const (
	PreIPCAETR        = "IPCAE_TR"       // literal SBDI-1
	PreIPCATR         = "IPCA_TR"        // padrão (TRT9 OJ EX SE 06, XVI)
	PreIPCATaxaLegal  = "IPCA_TAXALEGAL" // tese minoritária
	BienalAlerta      = "alerta"         // padrão: só avisa (§8 item 15)
	BienalAplicar     = "aplicar"        // todas as parcelas saem prescritas
	IRRFRRA           = "rra"            // padrão: art. 12-A da Lei 7.713
	IRRFSem           = "sem_ir"         // estimativa bruta, sem IR
	ProRataDie        = "pro_rata_die"   // padrão: mês parcial proporcional aos dias
	ProRataMesCheio   = "mes_cheio"      // mês parcial conta inteiro
	PatronalMemoria   = "memoria_separada"
	PatronalOmitir    = "omitir"
	honorariosPadrao  = 10
	honorariosMinimo  = 5
	honorariosMaximo  = 15
	rubricaDanoMoral  = "dano_moral" // igual a rescisao.RubricaDanoMoral
	prefixoRubricaFGT = "fgts"
)

// Valores dos índices e dos juros do título (iguais aos do cível).
const (
	IndiceINPC   = "inpc"
	IndiceIPCA   = "ipca"
	IndiceIPCAE  = "ipcae"
	IndiceTR     = "tr"
	IndiceNenhum = "nenhuma"
	JurosSELIC   = "selic"
	JurosLegal   = "legal" // SELIC até 29/08/2024, depois taxa legal
	JurosUm      = "um_por_cento"
	JurosMensal  = "mensal"
)

// IndicesDoTitulo é o critério fixado no título: correção mês cheio do vencimento à data do cálculo e juros simples
// do ajuizamento à data do cálculo (CLT art. 883).
type IndicesDoTitulo struct {
	Correcao    string   // inpc, ipca, ipcae, tr ou nenhuma
	Juros       string   // selic, legal, um_por_cento ou mensal
	JurosMensal *big.Rat // % ao mês, quando Juros = mensal
}

// Opcoes são as escolhas do advogado na liquidação (trabalhista.md §1.3 e §8); o motor preenche os padrões do
// formulário (vazio vale o padrão nos campos de texto e números).
type Opcoes struct {
	Regime               string          // RegimeTST713 (padrão) ou RegimeTitulo
	PrePosLei            string          // PreIPCATR (padrão), PreIPCAETR ou PreIPCATaxaLegal
	Titulo               IndicesDoTitulo // só com RegimeTitulo
	PrescricaoQuinquenal bool            // padrão true no formulário: parcelas antes de ajuizamento − 5 anos saem
	PrescricaoBienal     string          // BienalAlerta (padrão) ou BienalAplicar
	DeduzirINSS          bool            // padrão true: cota do empregado (Súm. 368)
	IRRF                 string          // IRRFRRA (padrão) ou IRRFSem
	Dependentes          int             // dependentes para o IRRF
	// HonorariosContratuais é o valor pago pelo reclamante ao advogado: dedução proporcional no RRA (art. 12-A §2º).
	HonorariosContratuais *big.Rat
	HonorariosPercentual  *big.Rat // sucumbenciais (CLT 791-A), 5 a 15; nil = 10
	ProRata               string   // ProRataDie (padrão) ou ProRataMesCheio, para TR, SELIC e taxa legal
	INSSPatronal          string   // PatronalMemoria (padrão) ou PatronalOmitir
	Hoje                  time.Time
}

// normalizar põe os padrões e recusa opção desconhecida com o campo do formulário.
func normalizar(o Opcoes) (Opcoes, error) {
	o.Regime = padrao(o.Regime, RegimeTST713)
	o.PrePosLei = padrao(o.PrePosLei, PreIPCATR)
	o.PrescricaoBienal = padrao(o.PrescricaoBienal, BienalAlerta)
	o.IRRF = padrao(o.IRRF, IRRFRRA)
	o.ProRata = padrao(o.ProRata, ProRataDie)
	o.INSSPatronal = padrao(o.INSSPatronal, PatronalMemoria)
	if o.HonorariosPercentual == nil {
		o.HonorariosPercentual = big.NewRat(honorariosPadrao, 1)
	}
	checar := []struct {
		campo, valor string
		validos      []string
	}{
		{"regime", o.Regime, []string{RegimeTST713, RegimeTitulo}},
		{"prePosLei", o.PrePosLei, []string{PreIPCATR, PreIPCAETR, PreIPCATaxaLegal}},
		{"prescricaoBienal", o.PrescricaoBienal, []string{BienalAlerta, BienalAplicar}},
		{"irrf", o.IRRF, []string{IRRFRRA, IRRFSem}},
		{"proRata", o.ProRata, []string{ProRataDie, ProRataMesCheio}},
		{"inssPatronal", o.INSSPatronal, []string{PatronalMemoria, PatronalOmitir}},
	}
	for _, c := range checar {
		if !slices.Contains(c.validos, c.valor) {
			return o, &motor.ErroDeCampo{Campo: c.campo, Motivo: "opção desconhecida: " + c.valor}
		}
	}
	return o, validarNumeros(o)
}

func validarNumeros(o Opcoes) error {
	h := o.HonorariosPercentual
	switch {
	case h.Cmp(big.NewRat(honorariosMinimo, 1)) < 0 || h.Cmp(big.NewRat(honorariosMaximo, 1)) > 0:
		return &motor.ErroDeCampo{Campo: "honorariosPercentual", Motivo: "honorários de sucumbência entre 5% e 15% (CLT art. 791-A)"}
	case o.Dependentes < 0:
		return &motor.ErroDeCampo{Campo: "dependentes", Motivo: "número de dependentes não pode ser negativo"}
	case o.HonorariosContratuais != nil && o.HonorariosContratuais.Sign() < 0:
		return &motor.ErroDeCampo{Campo: "honorariosContratuais", Motivo: "valor não pode ser negativo"}
	case o.Regime == RegimeTitulo:
		return validarTitulo(o.Titulo)
	}
	return nil
}

func validarTitulo(t IndicesDoTitulo) error {
	if _, ok := serieDoIndice[t.Correcao]; !ok {
		return &motor.ErroDeCampo{Campo: "correcaoTitulo", Motivo: "índice do título inválido: " + t.Correcao}
	}
	switch t.Juros {
	case JurosSELIC, JurosLegal, JurosUm:
		return nil
	case JurosMensal:
		if t.JurosMensal == nil || t.JurosMensal.Sign() < 0 {
			return &motor.ErroDeCampo{Campo: "jurosMensal", Motivo: "informe a taxa mensal do título, em % (≥ 0)"}
		}
		return nil
	}
	return &motor.ErroDeCampo{Campo: "jurosTitulo", Motivo: "juros do título inválidos: " + t.Juros}
}

// serieDoIndice liga o índice do título à série; nenhuma não lê série.
var serieDoIndice = map[string]string{
	IndiceINPC: motor.SerieINPC, IndiceIPCA: motor.SerieIPCA, IndiceIPCAE: motor.SerieIPCAE, IndiceTR: motor.SerieTR, IndiceNenhum: "",
}

func padrao(v, p string) string {
	if v == "" {
		return p
	}
	return v
}
