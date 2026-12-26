package trabalhista

import (
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/jornada"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/rescisao"
)

// Valores das opções do contrato (verba.Contrato usa os mesmos textos).
const (
	semJustaCausa   = "sem_justa_causa"
	avisoIndenizado = "indenizado"
	categoriaComum  = "comum"
)

var opcoesModalidade = []motor.Opcao{
	{Valor: semJustaCausa, Rotulo: "Sem justa causa", Fonte: "CLT, art. 477; Lei 8.036, art. 18, §1º"},
	{Valor: "pedido_demissao", Rotulo: "Pedido de demissão", Fonte: "CLT, art. 487, §2º; Súmula 261 TST"},
	{Valor: "justa_causa", Rotulo: "Justa causa", Fonte: "CLT, art. 482; Súmula 171 TST"},
	{Valor: "acordo_484A", Rotulo: "Acordo (art. 484-A)", Fonte: "CLT, art. 484-A"},
	{Valor: "termino_prazo", Rotulo: "Término do contrato por prazo determinado", Fonte: "CLT, art. 481"},
	{Valor: "rescisao_antecipada_prazo_empregador", Rotulo: "Rescisão antecipada do prazo determinado pelo empregador",
		Fonte: "CLT, art. 479"},
	{Valor: "rescisao_indireta", Rotulo: "Rescisão indireta (como sem justa causa)", Fonte: "CLT, art. 483"},
	{Valor: "culpa_reciproca", Rotulo: "Culpa recíproca", Fonte: "CLT, art. 484; Súmula 14 TST"},
}

var opcoesAviso = []motor.Opcao{
	{Valor: avisoIndenizado, Rotulo: "Indenizado (projeta no tempo de serviço)", Fonte: "CLT, art. 487, §1º; OJ 82 SDI-1"},
	{Valor: "trabalhado", Rotulo: "Trabalhado"},
	{Valor: "dispensado_pelo_empregador", Rotulo: "Dispensado pelo empregador"},
	{Valor: "nao_cumprido_pelo_empregado", Rotulo: "Não cumprido pelo empregado (desconto)", Fonte: "CLT, art. 487, §2º"},
}

var opcoesJornada = []motor.Opcao{
	{Valor: "44", Rotulo: "44 horas (divisor 220)"},
	{Valor: "40", Rotulo: "40 horas (divisor 200)", Fonte: "Súmula 431 TST"},
	{Valor: "36", Rotulo: "36 horas (divisor 180)"},
	{Valor: "30", Rotulo: "30 horas (divisor 150)"},
}

var opcoesCategoria = []motor.Opcao{
	{Valor: categoriaComum, Rotulo: "Comum"},
	{Valor: "bancario_6h", Rotulo: "Bancário 6 horas (divisor 180)", Fonte: "Súmula 124, I, TST"},
	{Valor: "bancario_8h", Rotulo: "Bancário 8 horas, art. 224, §2º (divisor 220)", Fonte: "Súmula 124, I, TST"},
	{Valor: "rural", Rotulo: "Rural", Fonte: "Lei 5.889/1973"},
	{Valor: "domestico", Rotulo: "Doméstico", Fonte: "LC 150/2015"},
}

// opcoesRubrica são as rubricas do TRCT que abatem a verba rescisória de mesma chave (Parcela.Rubrica).
var opcoesRubrica = []motor.Opcao{
	{Valor: rescisao.RubricaSaldoSalario, Rotulo: "Saldo de salário"},
	{Valor: rescisao.RubricaAvisoPrevio, Rotulo: "Aviso prévio"},
	{Valor: rescisao.RubricaDecimoTerceiro, Rotulo: "13º proporcional"},
	{Valor: rescisao.RubricaFeriasVencidas, Rotulo: "Férias vencidas"},
	{Valor: rescisao.RubricaFeriasProporcionais, Rotulo: "Férias proporcionais"},
	{Valor: rescisao.RubricaTercoFerias, Rotulo: "1/3 de férias"},
	{Valor: rescisao.RubricaIndenizacao479, Rotulo: "Indenização do art. 479"},
	{Valor: rescisao.RubricaFGTSRescisorio, Rotulo: "FGTS do mês e do aviso"},
	{Valor: rescisao.RubricaMultaFGTS, Rotulo: "Multa do FGTS"},
	{Valor: rescisao.RubricaMulta477, Rotulo: "Multa do art. 477"},
	{Valor: rescisao.RubricaMulta467, Rotulo: "Multa do art. 467"},
}

var opcoesNoturno = []motor.Opcao{
	{Valor: jornada.NoturnoUrbano, Rotulo: "Urbano: 22h às 5h, 20%, hora de 52'30\"", Fonte: "CLT, art. 73"},
	{Valor: jornada.NoturnoLavoura, Rotulo: "Rural, lavoura: 21h às 5h, 25%", Fonte: "Lei 5.889/1973, art. 7º"},
	{Valor: jornada.NoturnoPecuar, Rotulo: "Rural, pecuária: 20h às 4h, 25%", Fonte: "Lei 5.889/1973, art. 7º"},
}

var opcoesGrau = []motor.Opcao{
	{Valor: "10", Rotulo: "Mínimo (10%)", Fonte: "CLT, art. 192"},
	{Valor: "20", Rotulo: "Médio (20%)", Fonte: "CLT, art. 192"},
	{Valor: "40", Rotulo: "Máximo (40%)", Fonte: "CLT, art. 192"},
}
