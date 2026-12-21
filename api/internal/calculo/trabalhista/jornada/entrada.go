// Package jornada calcula horas extras, DSR, noturno, intervalo, insalubridade, periculosidade e reflexos (spec 094, etapa 4).
package jornada

import (
	"math/big"
	"time"
)

// Opções de Entrada.Noturno.
const (
	NoturnoUrbano  = "urbano"  // CLT 73: 22h–5h, 20%, hora de 52'30"
	NoturnoLavoura = "lavoura" // Lei 5.889/73 art. 7º: 21h–5h, 25%, sem hora reduzida
	NoturnoPecuar  = "pecuaria"
)

// Opções de Entrada.ReflexoDSR (trabalhista.md §8 item 9).
const (
	ReflexoDSRDesde2023 = "a_partir_20_03_2023" // padrão: OJ 394 nova redação
	ReflexoDSRNunca     = "nunca"
	ReflexoDSRSempre    = "sempre"
)

// Opções de Insalubridade.Base (trabalhista.md §8 item 10).
const (
	BaseSalarioMinimo = "salario_minimo" // padrão
	BaseSalarioBase   = "salario_base"
)

// Entrada é o pedido de jornada. Horas em horas-relógio; percentuais em pontos (50 = 50%).
// Ou HorasExtras (por competência) ou JornadaTipo (o motor apura): os dois juntos é erro.
type Entrada struct {
	// Inicio e Fim limitam o período do pedido; zero usa a admissão e a dispensa do contrato.
	Inicio, Fim time.Time
	// HorasExtras são as horas por competência, uma linha por mês.
	HorasExtras []HorasDoMes
	// JornadaTipo é a jornada habitual para apurar as horas mês a mês, quando não vêm por competência.
	JornadaTipo *JornadaTipo
	// PercentualHE50 é o adicional das horas extras em dias úteis; nil = 50 (CF 7º XVI). Norma coletiva pode subir.
	PercentualHE50 *big.Rat
	// PercentualHE100 é o adicional em domingos e feriados não compensados; nil = 100 (Súm. 146).
	PercentualHE100 *big.Rat
	// Divisor manual (trabalhista.md §8 item 8); 0 usa o divisor da jornada e da categoria (§3.1).
	Divisor int
	// FeriadosLocais são feriados municipais ou estaduais que entram como repouso (§8 item 16).
	FeriadosLocais []time.Time
	// Noturno é urbano (padrão), lavoura ou pecuaria; vazio usa urbano, ou lavoura se a categoria for rural.
	Noturno string
	// IntervaloMinutos são os minutos suprimidos por dia (CLT 71 §4º), quando não vêm por competência.
	IntervaloMinutos int
	// Insalubridade, se pedida.
	Insalubridade *Insalubridade
	// Periculosidade, se pedida; não cumula com a insalubridade no mesmo período (CLT 193 §2º).
	Periculosidade *Periodo
	// SalarioMinimo por competência "aaaa-mm", lido pelo motor da série salario_minimo.
	SalarioMinimo map[string]*big.Rat
	// ParcelasHabituais são parcelas salariais habituais por competência (Súm. 264): entram na base da hora.
	ParcelasHabituais []ValorDoMes
	// ReflexoDSR decide se o DSR sobre HE reflete nas demais verbas; vazio = a partir de 20/03/2023.
	ReflexoDSR string
}

// HorasDoMes são as quantidades de uma competência.
type HorasDoMes struct {
	Competencia string   // "aaaa-mm"
	HE50        *big.Rat // horas extras em dias úteis (diurnas)
	HE100       *big.Rat // horas extras em domingos e feriados
	// HorasNoturnas são horas-relógio no horário noturno dentro da jornada normal.
	HorasNoturnas *big.Rat
	// HENoturnas são horas extras feitas no horário noturno (relógio), fora das HE50: base com o adicional (OJ 97).
	HENoturnas *big.Rat
	// DiasUteis e Repousos do mês; 0 calcula pelo calendário (feriados nacionais + locais).
	DiasUteis, Repousos int
	// IntervaloMinutos suprimidos por dia neste mês; 0 usa Entrada.IntervaloMinutos.
	IntervaloMinutos int
	// DiasTrabalhados no mês, para o intervalo; 0 usa os dias úteis do período no mês.
	DiasTrabalhados int
}

// JornadaTipo é a jornada habitual, igual em todos os dias trabalhados.
type JornadaTipo struct {
	Entrada, Saida   string // "hh:mm"; saída antes da entrada vira o dia
	IntervaloMinutos int    // intervalo gozado
	DiasPorSemana    int    // 1 a 6, de segunda em diante; feriados não trabalhados
}

// Insalubridade é o adicional de insalubridade pedido.
type Insalubridade struct {
	Grau int // 10, 20 ou 40 (CLT 192)
	Periodo
	Base string // salario_minimo (padrão) ou salario_base
}

// Periodo é um intervalo de datas, inclusive; zero vale o período do pedido.
type Periodo struct {
	Inicio, Fim time.Time
}

// ValorDoMes é um valor numa competência "aaaa-mm".
type ValorDoMes struct {
	Competencia string
	Valor       *big.Rat
}
