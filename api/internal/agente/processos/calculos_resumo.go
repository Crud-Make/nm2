package processos

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// resumoDoCalculo é o que o modelo recebe do cálculo: pronto para copiar, sem as tabelas (teto de tokens).
type resumoDoCalculo struct {
	ID             string   `json:"id"`
	Titulo         string   `json:"titulo"`
	DataBase       string   `json:"dataBase,omitempty"`
	Situacao       string   `json:"situacao,omitempty"`
	Resumo         []string `json:"resumo"`
	ForaDoPadrao   []string `json:"criteriosForaDoPadrao,omitempty"`
	Avisos         []string `json:"avisos,omitempty"`
	EntendiAssim   []string `json:"entendiAssim,omitempty"`
	Links          links    `json:"links"`
	PodeAnexar     bool     `json:"podeAnexar"`
	RespostaPronta string   `json:"respostaPronta"`
	deQuem
}

// deQuem é o cliente e o processo do cálculo, para o registro da consulta (spec 116, item 13); não vai ao modelo.
type deQuem struct{ cliente, processo pgtype.UUID }

// AlvoDaConsulta diz ao registro de quem é o cálculo; vazio no que não foi ligado a ninguém.
func (d deQuem) AlvoDaConsulta() (tipo, id string) { return clienteOuProcesso(d.cliente, d.processo) }

type links struct {
	PDF   string `json:"pdf"`
	Word  string `json:"docx"`
	Excel string `json:"xlsx"`
}

// linkDoArquivo é o exportarCalculo do contrato (GET /v1/calculos/{id}/arquivo?formato=).
func linkDoArquivo(id, formato string) string {
	return "/v1/calculos/" + id + "/arquivo?formato=" + formato
}

func novoResumo(c motor.Calculo) resumoDoCalculo {
	r := c.Resultado
	id := c.ID.String()
	out := resumoDoCalculo{ID: id, Titulo: r.Titulo, DataBase: formatar(r.DataBase, motor.ValorData), Situacao: r.Situacao,
		Resumo: make([]string, 0, len(r.Resumo)), Avisos: r.Avisos, PodeAnexar: c.ProcessoID.Valid || c.ClienteID.Valid, deQuem: deQuem{c.ClienteID, c.ProcessoID},
		Links: links{linkDoArquivo(id, "pdf"), linkDoArquivo(id, "docx"), linkDoArquivo(id, "xlsx")}}
	for _, it := range r.Resumo {
		out.Resumo = append(out.Resumo, it.Rotulo+": "+formatar(it.Valor, it.Tipo))
	}
	for _, cr := range r.Criterios {
		if !cr.Padrao || cr.PorForcaDoTitulo {
			out.ForaDoPadrao = append(out.ForaDoPadrao, criterioFora(cr))
		}
	}
	for _, a := range c.AjustesDoCaco {
		out.EntendiAssim = append(out.EntendiAssim, textoDoAjuste(a))
	}
	out.RespostaPronta = out.pronta()
	return out
}

func criterioFora(c motor.Criterio) string {
	s := c.Rotulo + ": " + c.Escolha
	if c.PorForcaDoTitulo {
		s += " (por força do título)"
	}
	return s
}

func textoDoAjuste(a motor.Ajuste) string {
	if a.De == nil {
		return fmt.Sprintf("%s: %v (%q)", a.Campo, a.Para, a.Trecho)
	}
	return fmt.Sprintf("%s: de %v para %v (%q)", a.Campo, a.De, a.Para, a.Trecho)
}

// pronta é a resposta de até 5 linhas da spec 094 (fluxo, item 4), com os números já formatados pelo código.
func (r resumoDoCalculo) pronta() string {
	var b strings.Builder
	if len(r.EntendiAssim) > 0 {
		b.WriteString("Entendi assim: " + strings.Join(r.EntendiAssim, "; ") + ".\n")
	}
	b.WriteString(r.Titulo)
	if r.DataBase != "" {
		b.WriteString(", data-base " + r.DataBase)
	}
	b.WriteString(".\n" + strings.Join(r.Resumo, "; ") + ".\n")
	if len(r.ForaDoPadrao) > 0 {
		b.WriteString("Critérios fora do padrão: " + strings.Join(r.ForaDoPadrao, "; ") + ".\n")
	}
	if len(r.Avisos) > 0 {
		b.WriteString("Avisos: " + strings.Join(r.Avisos, " ") + "\n")
	}
	b.WriteString("Baixar: PDF " + r.Links.PDF + " · Word " + r.Links.Word + " · Excel " + r.Links.Excel)
	if r.PodeAnexar {
		b.WriteString("\nQuer que eu anexe ao processo?")
	}
	return b.String()
}

// formatar escreve o valor exato do motor no jeito brasileiro, sem arredondar: só troca separadores e a ordem da data.
func formatar(valor, tipo string) string {
	switch tipo {
	case motor.ValorMoeda:
		if strings.HasPrefix(valor, "R$") {
			return valor
		}
		return "R$ " + decimalBR(valor, true)
	case motor.ValorPercentual:
		return decimalBR(valor, false) + "%"
	case motor.ValorFator:
		return decimalBR(valor, false)
	case motor.ValorData:
		return trocarData(valor, "2006-01-02", "02/01/2006")
	case motor.ValorMes:
		return trocarData(valor, "2006-01", "01/2006")
	case motor.ValorDias:
		return valor + " dias"
	}
	return valor
}

func trocarData(valor, de, para string) string {
	t, err := time.Parse(de, valor)
	if err != nil {
		return valor
	}
	return t.Format(para)
}

// decimalBR troca "1234.56" por "1.234,56" (milhar) ou "1234,56"; texto que não é decimal com ponto volta igual.
func decimalBR(s string, milhar bool) string {
	sinal, corpo := "", s
	if strings.HasPrefix(corpo, "-") {
		sinal, corpo = "-", corpo[1:]
	}
	inteiro, frac, temFrac := strings.Cut(corpo, ".")
	if inteiro == "" || strings.Trim(inteiro, "0123456789") != "" || strings.Trim(frac, "0123456789") != "" {
		return s
	}
	if milhar {
		for i := len(inteiro) - 3; i > 0; i -= 3 {
			inteiro = inteiro[:i] + "." + inteiro[i:]
		}
	}
	if temFrac {
		return sinal + inteiro + "," + frac
	}
	return sinal + inteiro
}
