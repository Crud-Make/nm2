package previdenciario

import (
	"context"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Identificação do tipo no catálogo (spec 094, cenário 2).
const (
	tipoCalculo  = "previdenciario_atrasados"
	versaoRegras = "2026-12-28"
)

type calculadora struct{}

// Novo devolve o motor previdenciario_atrasados.
func Novo() motor.Motor { return calculadora{} }

// Tipo devolve o item do catálogo com o formulário; observações é sempre o último grupo.
func (calculadora) Tipo() motor.TipoDeCalculo {
	return motor.TipoDeCalculo{Tipo: tipoCalculo, Nome: "Atrasados previdenciários (INSS)", Area: "previdenciario",
		VersaoRegras: versaoRegras, Situacao: "pronto",
		Grupos: []motor.Grupo{grupoProcesso(), grupoParametros(), grupoLancamentos(), grupoCriterios(), grupoObservacoes()}}
}

// Calcular valida o formulário, monta renda, 13º, desconto e prescrição, atualiza as diferenças e devolve a planilha.
func (calculadora) Calcular(ctx context.Context, e motor.Entrada, l motor.Leitor) (motor.Resultado, error) {
	f, err := lerFormulario(e.Formulario)
	if err != nil {
		return motor.Resultado{}, err
	}
	p, err := validar(f, e.Hoje)
	if err != nil {
		return motor.Resultado{}, err
	}
	s, err := lerSeries(ctx, l, p)
	if err != nil {
		return motor.Resultado{}, err
	}
	rendas, avisos := calcularRenda(p, s)
	decimos := calcularDecimos(p, rendas)
	avisos = append(avisos, avisoSemDesconto(p, decimos)...)
	smConta := s.valor(motor.SerieSalarioMinimo, p.conta)
	if err := s.erro(); err != nil {
		return motor.Resultado{}, err
	}
	linhas := montarLinhas(p, rendas, decimos)
	atualizadas, indices, err := Atualizar(ctx, l, parcelasDe(linhas), opcoesDe(p))
	if err != nil {
		return motor.Resultado{}, fmt.Errorf("atualizar parcelas: %w", err)
	}
	c := planilha{p: p, s: s, rendas: rendas, linhas: linhas, atualizadas: porCompetencia(atualizadas)}
	return c.resultado(smConta, indices, avisos), nil
}

// parcelasDe são as diferenças não prescritas que vão para a correção e os juros.
func parcelasDe(linhas []linha) []Parcela {
	out := make([]Parcela, 0, len(linhas))
	for _, l := range linhas {
		if !l.prescrita {
			out = append(out, Parcela{Competencia: l.competencia, Valor: l.diferenca})
		}
	}
	return out
}

// opcoesDe leva os critérios do formulário para a atualização; BPC segue as condenatórias gerais (Manual 4.3.1.1, Nota 3).
func opcoesDe(p pedido) OpcoesAtualizacao {
	regime := RegimePrevidenciario
	if p.assistencial {
		regime = RegimeCondenatoriasGerais
	}
	// a atualização conta os juros por mês: leva só o AAAA-MM do início dos juros
	return OpcoesAtualizacao{Regime: regime, PosAgosto2025: p.posAgo, Citacao: p.inicioJuros[:7],
		DataConta: p.conta.String(), SoAposCitacao: p.soAposCitacao, Truncar: p.truncar}
}

func porCompetencia(ps []ParcelaAtualizada) map[string]ParcelaAtualizada {
	out := make(map[string]ParcelaAtualizada, len(ps))
	for _, p := range ps {
		out[p.Competencia] = p
	}
	return out
}
