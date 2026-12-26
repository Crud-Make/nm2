package trabalhista

import (
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
)

// lerOpcoes leva os parâmetros de liquidação (§1.3) e as decisões do §8 para liquidacao.Opcoes.
func lerOpcoes(f formulario, hoje time.Time) (liquidacao.Opcoes, error) {
	o := liquidacao.Opcoes{PrescricaoQuinquenal: verdade(f.PrescricaoQuinquenal, true),
		DeduzirINSS: verdade(f.DeduzirINSS, true), Hoje: hoje}
	var err error
	if o.Regime, err = opcao("regime", f.Regime, liquidacao.RegimeTST713, opcoesRegime); err != nil {
		return o, err
	}
	for _, d := range []struct {
		chave, valor string
		destino      *string
	}{
		{"prePosLei", f.PrePosLei, &o.PrePosLei}, {"prescricaoBienal", f.PrescricaoBienal, &o.PrescricaoBienal},
		{"irrf", f.IRRF, &o.IRRF}, {"proRata", f.ProRata, &o.ProRata}, {"inssPatronal", f.InssPatronal, &o.INSSPatronal},
	} {
		if *d.destino, err = escolha(d.chave, d.valor); err != nil {
			return o, err
		}
	}
	if o.Dependentes, err = inteiro("dependentes", f.Dependentes, false); err != nil {
		return o, err
	}
	if o.HonorariosContratuais, err = valor("honorariosContratuais", f.HonorariosContratuais, false); err != nil {
		return o, err
	}
	if o.HonorariosPercentual, err = valor("honorariosPercentual", f.HonorariosPercentual, false); err != nil {
		return o, err
	}
	if o.Regime == liquidacao.RegimeTitulo {
		err = lerTitulo(f, &o)
	}
	return o, err
}

// lerTitulo lê o critério fixado no título (regra geral 3).
func lerTitulo(f formulario, o *liquidacao.Opcoes) error {
	var err error
	if o.Titulo.Correcao, err = opcao("correcaoTitulo", f.CorrecaoTitulo, "", opcoesCorrecaoTitulo); err != nil {
		return err
	}
	if o.Titulo.Juros, err = opcao("jurosTitulo", f.JurosTitulo, "", opcoesJurosTitulo); err != nil {
		return err
	}
	switch {
	case o.Titulo.Correcao == "":
		return erro("correcaoTitulo", "obrigatório quando o título fixou o critério")
	case o.Titulo.Juros == "":
		return erro("jurosTitulo", "obrigatório quando o título fixou o critério")
	case o.Titulo.Juros == liquidacao.JurosMensal:
		o.Titulo.JurosMensal, err = valor("jurosMensal", f.JurosMensal, true)
	}
	return err
}
