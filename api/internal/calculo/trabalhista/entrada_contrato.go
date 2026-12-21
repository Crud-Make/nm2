package trabalhista

import (
	"math/big"
	"strconv"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/jornada"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/liquidacao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/rescisao"
	"github.com/Crud-Make/nm2/api/internal/calculo/trabalhista/verba"
)

// pedido é o formulário validado, já nos tipos das peças.
type pedido struct {
	f          formulario
	contrato   verba.Contrato
	rescisao   rescisao.Entrada
	jornada    jornada.Entrada
	temJornada bool
	opcoes     liquidacao.Opcoes
	origem     map[string]string // chave da jornada (horasExtras[i].x) → chave do formulário
}

// validar lê o formulário inteiro e devolve o primeiro erro de campo (cenário 4).
func validar(f formulario, hoje time.Time) (pedido, error) {
	p := pedido{f: f}
	var err error
	if p.contrato, err = lerContrato(f, hoje); err != nil {
		return p, err
	}
	if p.rescisao, err = lerRescisao(f, p.contrato); err != nil {
		return p, err
	}
	if p.contrato.Modalidade == "pedido_demissao" && p.rescisao.AvisoPedidoDemissao == rescisao.AvisoPedidoFixo30 {
		p.contrato.DiasDeAviso = 30 // a jornada usa os dias para o reflexo no aviso (§8, item 4)
	}
	if err = p.lerJornada(); err != nil {
		return p, err
	}
	p.opcoes, err = lerOpcoes(f, hoje)
	return p, err
}

// lerContrato valida as datas e o salário e monta o verba.Contrato; DiasDeAviso vem da rescisão.
func lerContrato(f formulario, hoje time.Time) (verba.Contrato, error) {
	c, err := lerDatas(f, hoje)
	if err != nil {
		return c, err
	}
	if c.Modalidade, err = opcao("modalidadeRescisao", f.ModalidadeRescisao, semJustaCausa, opcoesModalidade); err != nil {
		return c, err
	}
	if c.Aviso, err = opcao("avisoPrevio", f.AvisoPrevio, avisoIndenizado, opcoesAviso); err != nil {
		return c, err
	}
	jornadaSemanal, err := opcao("jornadaSemanal", f.JornadaSemanal, "44", opcoesJornada)
	if err != nil {
		return c, err
	}
	c.JornadaSemanal, _ = strconv.Atoi(jornadaSemanal)
	if c.Categoria, err = opcao("categoria", f.Categoria, categoriaComum, opcoesCategoria); err != nil {
		return c, err
	}
	c.SimplesNacional = f.SimplesNacional
	c.Salarios, err = lerSalarios(f, c)
	c.DiasDeAviso = rescisao.DiasDeAviso(c.Admissao, c.Dispensa)
	return c, err
}

// lerDatas recusa datas impossíveis: dispensa antes da admissão, cálculo antes do ajuizamento etc.
func lerDatas(f formulario, hoje time.Time) (verba.Contrato, error) {
	var c verba.Contrato
	var err error
	hoje = time.Date(hoje.Year(), hoje.Month(), hoje.Day(), 0, 0, 0, 0, time.UTC)
	if c.Admissao, err = data("dataAdmissao", f.DataAdmissao, true); err != nil {
		return c, err
	}
	if c.Dispensa, err = data("dataDispensa", f.DataDispensa, true); err != nil {
		return c, err
	}
	if c.Ajuizamento, err = data("dataAjuizamento", f.DataAjuizamento, true); err != nil {
		return c, err
	}
	citacao, err := data("dataCitacao", f.DataCitacao, false)
	if err != nil {
		return c, err
	}
	if c.DataCalculo, err = data("dataCalculo", f.DataCalculo, false); err != nil {
		return c, err
	}
	if c.DataCalculo.IsZero() {
		c.DataCalculo = hoje
	}
	switch {
	case c.Dispensa.Before(c.Admissao):
		return c, erro("dataDispensa", "dispensa antes da admissão")
	case c.Ajuizamento.Before(c.Admissao):
		return c, erro("dataAjuizamento", "ajuizamento antes da admissão")
	case !citacao.IsZero() && citacao.Before(c.Ajuizamento):
		return c, erro("dataCitacao", "citação antes do ajuizamento")
	case c.DataCalculo.Before(c.Ajuizamento) || c.DataCalculo.Before(c.Dispensa):
		return c, erro("dataCalculo", "atualizar até antes do ajuizamento ou da dispensa")
	case c.DataCalculo.After(hoje):
		return c, erro("dataCalculo", "atualizar até depois de hoje")
	case meses(c.Admissao, c.DataCalculo) > maxCompetencias:
		return c, erro("dataAdmissao", "mais de 600 competências (50 anos) da admissão à data do cálculo")
	}
	return c, nil
}

// lerSalarios: cada linha do histórico vale a partir da competência; o salário-base é o do mês da dispensa.
func lerSalarios(f formulario, c verba.Contrato) (map[string]*big.Rat, error) {
	base, err := positivo("salarioBase", f.SalarioBase)
	if err != nil {
		return nil, err
	}
	sal := map[string]*big.Rat{mesDe(c.Admissao): base}
	primeiro := ""
	for i, h := range f.HistoricoSalarial {
		comp, err := competencia(item("historicoSalarial", i, "competencia"), h.Competencia)
		if err != nil {
			return nil, err
		}
		if comp < mesDe(c.Admissao) || comp > mesDe(c.Dispensa) {
			return nil, erro(item("historicoSalarial", i, "competencia"), "fora do contrato")
		}
		if sal[comp], err = positivo(item("historicoSalarial", i, "valor"), h.Valor); err != nil {
			return nil, err
		}
		if primeiro == "" || comp < primeiro {
			primeiro = comp
		}
	}
	if primeiro != "" && primeiro > mesDe(c.Admissao) {
		sal[mesDe(c.Admissao)] = sal[primeiro]
	}
	sal[mesDe(c.Dispensa)] = base
	return sal, nil
}
