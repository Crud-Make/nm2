package liquidacao

import (
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// Marcos do FGTS (STF ARE 709.212, Tema 608): a modulação vale para o prazo que já corria em 13/11/2014.
var (
	julgamentoTema608 = time.Date(2014, 11, 13, 0, 0, 0, 0, time.UTC)
	limiteTema608     = julgamentoTema608.AddDate(5, 0, 0)
)

// fimProjetado é a extinção do contrato com o aviso indenizado projetado (OJ 82 e 83 da SDI-1).
func fimProjetado(c verba.Contrato) time.Time {
	if c.Aviso == "indenizado" {
		return c.Dispensa.AddDate(0, 0, c.DiasDeAviso)
	}
	return c.Dispensa
}

// bienalVencida diz se a ação veio depois de 2 anos da extinção (CF art. 7º XXIX; CLT art. 11).
func bienalVencida(c verba.Contrato) bool {
	return c.Ajuizamento.After(fimProjetado(c).AddDate(2, 0, 0))
}

// prescrita diz se a parcela sai e por quê; a bienal só prescreve com a opção "aplicar".
func prescrita(c verba.Contrato, p verba.Parcela, o Opcoes) (bool, string) {
	if o.PrescricaoBienal == BienalAplicar && bienalVencida(c) {
		return true, "bienal"
	}
	if !o.PrescricaoQuinquenal {
		return false, ""
	}
	if strings.HasPrefix(p.Rubrica, prefixoRubricaFGT) {
		return fgtsPrescrito(c.Ajuizamento, p.Vencimento), "quinquenal"
	}
	if !p.Prescricao.IsZero() {
		return c.QuinquenalVencida(p.Prescricao), "quinquenal"
	}
	return c.QuinquenalVencida(p.Vencimento), "quinquenal"
}

// fgtsPrescrito: depósito vencido antes de 13/11/2014 prescreve no que vier primeiro entre 30 anos do vencimento e
// 13/11/2019; os demais, em 5 anos (Súm. 362 TST).
func fgtsPrescrito(ajuizamento, vencimento time.Time) bool {
	if vencimento.Before(julgamentoTema608) {
		return ajuizamento.After(antes(vencimento.AddDate(30, 0, 0), limiteTema608))
	}
	return vencimento.Before(ajuizamento.AddDate(-5, 0, 0))
}
