package civelatualizacao

import (
	"fmt"
	"strings"
	"time"
)

// termo é o termo inicial padrão de uma natureza, com o que ele é e a fonte.
type termo struct{ rotulo, fonte string }

// termosPadrao: correção e juros por natureza (A.1, conferido em 20/12/2026).
var termosPadrao = map[string][2]termo{
	contratualLiquida:   {{"vencimento", fonte397}, {"vencimento (mora ex re)", fonte397}},
	tituloExtrajudicial: {{"vencimento", fonte397}, {"vencimento (mora ex re)", fonte397}},
	contratualIliquida:  {{"vencimento", fonte397}, {"citação", fonte405}},
	extracontratual:     {{"efetivo prejuízo", fonte43}, {"evento danoso", fonte54}},
	danoMoral:           {{"arbitramento", fonte362}, {"evento danoso", fonte54}},
}

func validarParcelas(p *pedido) error {
	switch n := len(p.f.Parcelas); {
	case n == 0:
		return erro("parcelas", "informe ao menos uma parcela")
	case n > maxParcelas:
		return erro("parcelas", fmt.Sprintf("até %d parcelas por cálculo (cenário 42)", maxParcelas))
	}
	for i, f := range p.f.Parcelas {
		x, err := lerParcela(p, i, f)
		if err != nil {
			return err
		}
		p.parcelas = append(p.parcelas, x)
	}
	return nil
}

func lerParcela(p *pedido, i int, f parcelaForm) (parcela, error) {
	campo := func(c string) string { return fmt.Sprintf("parcelas[%d].%s", i, c) }
	x := parcela{numero: i + 1, descricao: strings.TrimSpace(f.Descricao)}
	if x.descricao == "" {
		x.descricao = fmt.Sprintf("Parcela %d", i+1)
	}
	var err error
	if x.valor, err = positivo(campo("valor"), f.Valor); err != nil {
		return x, err
	}
	datas := []struct {
		chave, valor string
		destino      *time.Time
	}{
		{"dataBase", f.DataBase, &x.dataBase}, {"dataArbitramento", f.DataArbitramento, nil},
		{"inicioCorrecao", f.InicioCorrecao, &x.inicioCorrecao}, {"inicioJuros", f.InicioJuros, &x.inicioJuros},
	}
	var arbitramento time.Time
	for _, d := range datas {
		v, err := dataNoPeriodo(campo(d.chave), d.valor, p.final)
		if err != nil {
			return x, err
		}
		if d.destino == nil {
			arbitramento = v
			continue
		}
		*d.destino = v
	}
	if x.dataBase.IsZero() {
		return x, erro(campo("dataBase"), "obrigatório")
	}
	return x, escolherTermos(p, &x, arbitramento, campo)
}

// escolherTermos completa os termos vazios com o padrão da natureza; o digitado vale "por força do título".
func escolherTermos(p *pedido, x *parcela, arbitramento time.Time, campo func(string) string) error {
	x.correcaoTitulo, x.jurosDoTitulo = !x.inicioCorrecao.IsZero(), !x.inicioJuros.IsZero()
	if x.inicioCorrecao.IsZero() {
		x.inicioCorrecao = x.dataBase
		if p.natureza == danoMoral {
			if arbitramento.IsZero() {
				return erro(campo("dataArbitramento"), "obrigatória no dano moral sem início da correção (Súmula 362 STJ)")
			}
			x.inicioCorrecao = arbitramento
		}
	}
	if x.inicioJuros.IsZero() {
		x.inicioJuros = x.dataBase
		if p.natureza == contratualIliquida {
			if p.citacao.IsZero() {
				return erro("dataCitacao", "obrigatória: na dívida contratual ilíquida os juros correm da citação (CC art. 405)")
			}
			x.inicioJuros = p.citacao
		}
	}
	return nil
}
