package execucao

import (
	"fmt"
	"math/big"
	"time"
)

// Valores das opções do formulário.
const (
	regimeFechado    = "fechado"
	regimeSemiaberto = "semiaberto"
	regimeAberto     = "aberto"
	baseRequisito    = "data_requisito"
	baseDecisao      = "data_decisao"
	antecedentesBons = "bons"
	antecedentesMaus = "maus"
	fracaoMetade     = "metade"
	fracaoTerco      = "um_terco"
	perdaUmTerco     = "um_terco"
	perdaNenhuma     = "nenhuma"
	perdaInformada   = "informada"
	remicaoDias      = "dias_reconhecidos"
	remicaoTrabalho  = "trabalho"
	remicaoEstudo    = "estudo"
	remicaoLeitura   = "leitura"
)

// Limites do formulário (cenário 42 e listas da execução).
const (
	maxCondenacoes = 30
	maxLancamentos = 100
)

// condenacao é uma condenação validada.
type condenacao struct {
	ordem             int
	processo, crime   string
	fato              time.Time
	anos, meses, dias int
	perfil            perfil
	lei15358          bool
	pctTitulo         *big.Rat
}

type periodo struct {
	de, ate       time.Time
	outroProcesso bool
}

type remicao struct {
	tipo string
	qtd  int
	data time.Time
}

type falta struct {
	ordem int
	data  time.Time
	perda string
	dias  int
}

// pedido é o formulário validado, pronto para a conta.
type pedido struct {
	f                  formulario
	hoje, inicio       time.Time
	regime, modo, base string
	condenacoes        []condenacao
	detracoes, fugas   []periodo
	remicoes           []remicao
	concluiu, especial bool
	faltas             []falta
	progressoes        []time.Time
	mausAntecedentes   bool
	fracaoMaus         string
}

// validar confere o formulário inteiro e devolve o pedido ou o primeiro ErroDeCampo (cenário 4).
func validar(f formulario, hoje time.Time) (pedido, error) {
	p := pedido{f: f, hoje: hoje, concluiu: f.ConcluiuEnsino, especial: f.ProgressaoEspecial}
	var err error
	if p.inicio, err = data("dataInicio", f.DataInicio, true); err != nil {
		return p, err
	}
	if p.inicio.After(hoje) {
		return p, erro("dataInicio", "início do cumprimento depois de hoje")
	}
	if err = p.lerOpcoes(); err != nil {
		return p, err
	}
	if p.condenacoes, err = lerCondenacoes(f.Condenacoes, p); err != nil {
		return p, err
	}
	for _, passo := range []func() error{p.lerDetracoes, p.lerRemicoes, p.lerFaltas, p.lerFugas, p.lerProgressoes} {
		if err = passo(); err != nil {
			return p, err
		}
	}
	return p, p.conferirEspecial()
}

func (p *pedido) lerOpcoes() error {
	var err error
	f := p.f
	if p.regime, err = opcao("regimeInicial", f.RegimeInicial, regimeFechado, regimeFechado, regimeSemiaberto,
		regimeAberto); err != nil {
		return err
	}
	if p.modo, err = opcao("modoDeContagem", f.ModoDeContagem, modoCalendario, modoCalendario, modoDias); err != nil {
		return err
	}
	if p.base, err = opcao("baseProgressoes", f.BaseProgressoes, baseRequisito, baseRequisito, baseDecisao); err != nil {
		return err
	}
	ant, err := opcao("antecedentes", f.Antecedentes, antecedentesBons, antecedentesBons, antecedentesMaus)
	if err != nil {
		return err
	}
	p.mausAntecedentes = ant == antecedentesMaus
	p.fracaoMaus, err = opcao("fracaoMausAntecedentes", f.FracaoMausAntecedentes, fracaoMetade, fracaoMetade, fracaoTerco)
	return err
}

func lerCondenacoes(fs []condenacaoForm, p pedido) ([]condenacao, error) {
	if len(fs) == 0 {
		return nil, erro("condenacoes", "obrigatório: ao menos uma condenação")
	}
	if len(fs) > maxCondenacoes {
		return nil, erro("condenacoes", fmt.Sprintf("até %d condenações por cálculo", maxCondenacoes))
	}
	out := make([]condenacao, 0, len(fs))
	for i, cf := range fs {
		c, err := lerCondenacao(i, cf, p)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func lerCondenacao(i int, cf condenacaoForm, p pedido) (condenacao, error) {
	campo := func(k string) string { return fmt.Sprintf("condenacoes[%d].%s", i, k) }
	c := condenacao{ordem: i, processo: cf.Processo, crime: cf.Crime, lei15358: cf.CrimeLei15358}
	var err error
	if c.fato, err = data(campo("dataFato"), cf.DataFato, true); err != nil {
		return c, err
	}
	if c.fato.After(p.inicio) {
		return c, erro(campo("dataFato"), "fato depois do início do cumprimento")
	}
	if c.lei15358 && c.fato.Before(dia(2026, 3, 25)) {
		return c, erro(campo("crimeLei15358"), "a Lei 15.358/2026 vale para fatos a partir de 25/03/2026")
	}
	for _, x := range []struct {
		k   string
		n   numero
		dst *int
	}{{"penaAnos", cf.PenaAnos, &c.anos}, {"penaMeses", cf.PenaMeses, &c.meses}, {"penaDias", cf.PenaDias, &c.dias}} {
		if *x.dst, err = inteiro(campo(x.k), x.n); err != nil {
			return c, err
		}
	}
	if c.anos+c.meses+c.dias == 0 {
		return c, erro(campo("penaAnos"), "pena obrigatória")
	}
	reinc, err := opcao(campo("reincidencia"), cf.Reincidencia, primario, primario, reincidenteGenerico,
		reincidenteEspecifico)
	if err != nil {
		return c, err
	}
	c.perfil = perfil{hediondo: cf.Hediondo, morte: cf.ResultadoMorte, violencia: cf.Violencia,
		feminicidio: cf.Feminicidio, comando: cf.ComandoOrganizacao, milicia: cf.Milicia, tituloXII: cf.TituloXII,
		especial: p.especial, reincidencia: reinc}
	c.pctTitulo, err = percentual(campo("percentualTitulo"), cf.PercentualTitulo)
	return c, err
}

// conferirEspecial: a progressão de 1/8 exige não ter cometido crime com violência ou grave ameaça (LEP 112 §3º, I).
func (p *pedido) conferirEspecial() error {
	if !p.especial {
		return nil
	}
	for _, c := range p.condenacoes {
		if c.perfil.violencia {
			return erro("progressaoEspecial", "LEP art. 112, §3º, I: não cabe com crime com violência ou grave ameaça")
		}
	}
	return nil
}
