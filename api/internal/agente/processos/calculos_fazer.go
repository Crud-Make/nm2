package processos

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

type entradaFazer struct {
	Tipo          string          `json:"tipo"`
	Formulario    json.RawMessage `json:"formulario"`
	Observacoes   *string         `json:"observacoes"`
	AjustesDoCaco []motor.Ajuste  `json:"ajustesDoCaco"`
	Processo      string          `json:"processo"`
	Cliente       string          `json:"cliente"`
	RefazID       string          `json:"refazId"`
}

func (en entradaFazer) valida() bool {
	if !tiposDoCatalogo[en.Tipo] || !bytes.HasPrefix(bytes.TrimSpace(en.Formulario), []byte("{")) || len(en.AjustesDoCaco) > 50 {
		return false
	}
	if en.Observacoes != nil && utf8.RuneCountInString(*en.Observacoes) > 4000 {
		return false
	}
	for _, a := range en.AjustesDoCaco {
		if strings.TrimSpace(a.Campo) == "" || strings.TrimSpace(a.Trecho) == "" {
			return false
		}
	}
	return true
}

// fazerCalculo liga processo e cliente do tenant de quem pede, chama o motor (uma vez por chamada) e devolve o resumo
// pronto; recusa do motor vira a frase do que falta, nunca um número.
func (v *vez) fazerCalculo(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var en entradaFazer
	if !ler(ch.Entrada, &en) || !en.valida() {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: tipo do catálogo, formulario como objeto, observacoes até 4.000 caracteres e cada ajuste com campo e trecho.")
	}
	p := motor.Pedido{Tipo: en.Tipo, Formulario: en.Formulario, Observacoes: en.Observacoes, AjustesDoCaco: en.AjustesDoCaco, Origem: "caco"}
	if en.RefazID != "" && p.RefazID.Scan(en.RefazID) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "refazId inválido: use o id de um cálculo que listar_calculos devolveu.")
	}
	recusa, err := v.vincular(ctx, en.Processo, en.Cliente, &p.ProcessoID, &p.ClienteID)
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui procurar o cliente ou o processo agora.")
	}
	if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	c, err := equipe.UmaVez(ctx, ch, func() (motor.Calculo, error) {
		return v.e.calculos.servico.Calcular(ctx, v.p.Quem, p)
	})
	if err != nil {
		return v.falhou(ctx, ch.Nome, err)
	}
	return v.devolverCalculo(ctx, ch.Nome, c)
}

// devolverCalculo anota o resultado para a guarda de números e devolve o resumo pronto ao modelo.
func (v *vez) devolverCalculo(ctx context.Context, nome string, c motor.Calculo) ia.Resultado {
	r := novoResumo(c)
	v.conferido.anotarCalculo(c, r.RespostaPronta)
	return equipe.Devolver(ctx, nome, v.p.Quem.TenantID, r, nil, "")
}

// falhou traduz o erro do serviço numa frase útil e anota a recusa para a guarda.
func (v *vez) falhou(ctx context.Context, nome string, err error) ia.Resultado {
	pessoa, modelo := falhaDoCalculo(err)
	v.conferido.anotarFalha(pessoa)
	return equipe.Devolver(ctx, nome, v.p.Quem.TenantID, nil, err, pessoa+" "+modelo)
}

// vincular põe o processo (e o cliente dele) e o cliente citados, só do tenant de quem pede.
func (v *vez) vincular(ctx context.Context, proc, cli string, processoID, clienteID *pgtype.UUID) (string, error) {
	if strings.TrimSpace(proc) != "" {
		f, recusa, err := v.resolver(ctx, proc)
		if err != nil || recusa != "" {
			return recusa, err
		}
		*processoID = f.ID
		if f.Cliente != nil {
			*clienteID = f.Cliente.ID
		}
	}
	if strings.TrimSpace(cli) == "" {
		return "", nil
	}
	id, recusa, err := v.cliente(ctx, cli)
	if err == nil && recusa == "" {
		*clienteID = id
	}
	return recusa, err
}

// falhaDoCalculo devolve a frase para a pessoa e a ordem para o modelo de cada recusa do serviço.
func falhaDoCalculo(err error) (string, string) {
	const naoInvente = "Não calcule nem estime por conta própria."
	if ec, ok := errors.AsType[*motor.ErroDeCampo](err); ok {
		return fmt.Sprintf("O cálculo não saiu: o campo %s %s.", ec.Campo, ec.Motivo),
			"Pergunte à pessoa o valor certo desse campo e chame de novo. " + naoInvente
	}
	if ei, ok := errors.AsType[*motor.ErroDeIndices](err); ok {
		return faltaDeIndice(ei), "Ofereça refazer com essa data da conta. " + naoInvente
	}
	switch {
	case errors.Is(err, motor.ErrNaoEncontrado):
		return "Não achei esse cálculo, processo ou cliente neste escritório.", naoInvente
	case errors.Is(err, motor.ErrTipoDesconhecido):
		return "Esse tipo de cálculo não está no catálogo.", "Use um tipo de listar_tipos_de_calculo."
	case errors.Is(err, motor.ErrSemVinculo):
		return "Esse cálculo não está ligado a processo nem a cliente; para anexar, refaça citando o processo.", ""
	case errors.Is(err, motor.ErrPDFIndisponivel):
		return "PDF indisponível agora; baixe o Word.", "Ofereça o Word."
	}
	return "Não consegui fazer o cálculo agora; nada foi gravado.", naoInvente
}

var nomesDeSerie = map[string]string{motor.SerieINPC: "INPC", motor.SerieSELIC: "SELIC", motor.SeriePoupanca: "poupança",
	motor.SerieSalarioMinimo: "salário mínimo", motor.SerieIPCA: "IPCA", motor.SerieIPCA15: "IPCA-15", motor.SerieIPCAE: "IPCA-E",
	motor.SerieTR: "TR", motor.SerieTaxaLegal: "taxa legal", motor.SerieFatorSELICTL: "fator SELIC da taxa legal", motor.SerieMetaSELIC: "meta SELIC"}

// faltaDeIndice é o cenário 38: a série e os meses que faltam e o último mês com todas as séries publicadas.
func faltaDeIndice(e *motor.ErroDeIndices) string {
	partes := make([]string, 0, len(e.Faltando))
	primeiro := ""
	for _, f := range e.Faltando {
		meses := make([]string, len(f.Meses))
		for i, m := range f.Meses {
			meses[i] = formatar(m, motor.ValorMes)
			if primeiro == "" || m < primeiro {
				primeiro = m
			}
		}
		nome := nomesDeSerie[f.Serie]
		if nome == "" {
			nome = f.Serie
		}
		partes = append(partes, nome+" de "+strings.Join(meses, ", "))
	}
	s := "O cálculo não saiu: falta " + strings.Join(partes, "; ") + "; o Banco Central ainda não publicou."
	if m, err := time.Parse("2006-01", primeiro); err == nil {
		s += " Dá para refazer com a data da conta em " + m.AddDate(0, -1, 0).Format("01/2006") + ", o último mês disponível."
	}
	return s
}
