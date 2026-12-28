package liquidacao

import (
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Fontes do quadro "Critérios adotados" (regra geral 5), de trabalhista.md §5 a §8.
const (
	fonteADC58  = "STF, ADC 58 e 59 (ED de 25/10/2021: ajuizamento)"
	fonteSBDI1  = "TST, SBDI-1, E-ED-RR-713-03.2010.5.04.0029 (DEJT 25/10/2024)"
	fonteLei    = "CC arts. 389, par. ún., e 406 (red. Lei 14.905/2024); Res. CMN 5.171/2024"
	fonteTRT9   = "TRT9, OJ EX SE 06, XVI"
	fonteTitulo = "título executivo (coisa julgada)"
	fonteSpec   = "spec 094, trabalhista.md §8"
)

var rotuloPrePosLei = map[string]string{
	PreIPCATR:        "IPCA + juros TR",
	PreIPCAETR:       "IPCA-E + juros TR",
	PreIPCATaxaLegal: "IPCA + taxa legal",
}

var fontePrePosLei = map[string]string{PreIPCATR: fonteTRT9, PreIPCAETR: fonteSBDI1 + ", item a", PreIPCATaxaLegal: "tese minoritária (§5.2)"}

func criterio(chave, rotulo, escolha, fonte string, padrao bool) motor.Criterio {
	return motor.Criterio{Chave: chave, Rotulo: rotulo, Escolha: escolha, Fonte: fonte, Padrao: padrao}
}

// criterios lista o que valeu na liquidação, com a fonte de cada escolha.
func criterios(c verba.Contrato, o Opcoes, t Totais) []motor.Criterio {
	out := criteriosDaAtualizacao(o)
	out = append(out, criteriosDaPrescricao(c, o)...)
	inss := "não deduzido (opção do advogado)"
	switch {
	case o.DeduzirINSS && t.INSSAplicou:
		inss = "cota do empregado mês a mês, tabela progressiva da competência, somado o salário já pago, até o teto, menos o já retido"
	case o.DeduzirINSS:
		inss = "recusado: falta tabela conferida (ver avisos)"
	}
	out = append(out, criterio("inss", "INSS do empregado", inss, "Súm. 368 III TST; Lei 8.212 art. 28", o.DeduzirINSS))
	irrf := "sem IR (estimativa bruta)"
	switch {
	case o.IRRF == IRRFRRA && t.IRRFAplicou:
		irrf = "tabela do mês do pagamento: RRA (× meses) para anos anteriores, tabela mensal para o ano do pagamento " +
			"como único rendimento do mês; sem juros na base; 13º à parte"
	case o.IRRF == IRRFRRA:
		irrf = "RRA recusado: falta tabela conferida (ver avisos)"
	}
	out = append(out, criterio("irrf", "IRRF", irrf, "Lei 7.713 arts. 12-A (red. Lei 13.149/2015) e 26; OJ 400 SDI-1; Lei 9.250 art. 3º-A", o.IRRF == IRRFRRA))
	h := strings.Replace(textoExato(o.HonorariosPercentual), ".", ",", 1)
	out = append(out,
		criterio("honorarios", "Honorários de sucumbência", h+"% sobre o valor líquido da condenação, apurado na fase de "+
			"liquidação de sentença, sem a dedução dos descontos fiscais e previdenciários (crédito atualizado antes de INSS e IRRF)",
			"CLT art. 791-A; OJ 348 SDI-1, por analogia (a OJ trata da Lei 1.060/50)", o.HonorariosPercentual.Cmp(rat("10")) == 0),
		criterio("arredondamento", "Arredondamento", "conta exata; corrigido, juros e descontos ao centavo (meio para cima) no fim",
			"spec 094, regra geral 1", true))
	return out
}

func criteriosDaAtualizacao(o Opcoes) []motor.Criterio {
	proRata := "pro rata por dias corridos no mês parcial"
	if o.ProRata == ProRataMesCheio {
		proRata = "mês cheio (o mês conta quando o trecho contém o dia 1º)"
	}
	if o.Regime == RegimeTitulo {
		c := criterio("regime", "Correção e juros", "índice "+o.Titulo.Correcao+" mês cheio desde o vencimento; juros "+
			o.Titulo.Juros+" desde o ajuizamento, sem juros TR antes dele, "+proRata, fonteTitulo+"; TRT9 OJ EX SE 06 XVI \"c\"", false)
		c.PorForcaDoTitulo = true
		return []motor.Criterio{c}
	}
	return []motor.Criterio{
		criterio("pre_judicial", "Antes do ajuizamento, até 29/08/2024", "IPCA-E (SGS 10764) mês cheio + juros TR (SGS 7811) somada",
			fonteADC58+"; "+fonteSBDI1+"; Lei 8.177 art. 39 caput", true),
		criterio("pre_pos_lei", "Antes do ajuizamento, a partir de 30/08/2024", rotuloPrePosLei[o.PrePosLei],
			fontePrePosLei[o.PrePosLei], o.PrePosLei == PreIPCATR),
		criterio("judicial", "Do ajuizamento até 29/08/2024", "SELIC (SGS 4390) somada, sem outro índice", fonteADC58, true),
		criterio("pos_lei", "A partir de 30/08/2024", "IPCA (SGS 433) mês cheio + taxa legal (SGS 29543, piso 0; sem ela, SELIC − IPCA-15 do mês anterior) somada",
			fonteSBDI1+", item c; "+fonteLei, true),
		criterio("juros", "Juros", "simples, sobre o valor corrigido, nunca sobre juros; "+proRata, fonteSpec+" itens 3 e 17",
			o.ProRata == ProRataDie),
		criterio("danos_morais", "Danos morais", "SELIC desde o ajuizamento até 29/08/2024; depois IPCA + taxa legal",
			"Súm. 439 TST cancelada (Res. TST 225/2025); TRT9 OJ EX SE 06 V \"a\"", true),
	}
}

func criteriosDaPrescricao(c verba.Contrato, o Opcoes) []motor.Criterio {
	q := "não aplicada (opção do advogado)"
	if o.PrescricaoQuinquenal {
		q = "parcelas vencidas antes de " + c.Ajuizamento.AddDate(-5, 0, 0).Format("02/01/2006") + " (FGTS: Tema 608 STF; " +
			"férias: do fim do período concessivo ou do contrato, o que vier antes)"
	}
	b := "só alerta"
	if o.PrescricaoBienal == BienalAplicar {
		b = "aplicada: ação depois de 2 anos do fim do contrato prescreve tudo"
	}
	return []motor.Criterio{
		criterio("prescricao_quinquenal", "Prescrição quinquenal", q, "CF art. 7º XXIX; CLT art. 149; Súm. 308 I TST; Súm. 362 TST", o.PrescricaoQuinquenal),
		criterio("prescricao_bienal", "Prescrição bienal", b, "CF art. 7º XXIX; CLT art. 11; OJ 83 SDI-1", o.PrescricaoBienal == BienalAlerta),
	}
}
