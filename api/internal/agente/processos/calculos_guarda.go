package processos

import (
	"context"
	"log/slog"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// conferencia guarda, numa resposta, o texto de onde podem sair números (o resultado do motor já formatado e as
// recusas dele) e a resposta pronta que substitui a do modelo quando ela traz número de fora (spec 094, teste b).
type conferencia struct {
	usou   bool
	corpus []string
	pronta string
	falha  string
}

// semConferencia é a troca quando nem cálculo nem recusa ficaram para mostrar no lugar.
const semConferencia = "Os números não bateram com os cálculos gravados; abra o cálculo para conferir."

var (
	reMoeda = regexp.MustCompile(`R\$\s*-?\s*\d[\d.]*(?:,\d+)?`)
	reData  = regexp.MustCompile(`\b\d{1,2}/\d{1,2}/\d{4}\b`)
	reMes   = regexp.MustCompile(`\b\d{1,2}/\d{4}\b`)
)

func (c *conferencia) anotarCalculo(calc motor.Calculo, pronta string) {
	c.usou = true
	c.corpus = append(c.corpus, textosDoCalculo(calc)...)
	if pronta != "" {
		c.corpus = append(c.corpus, pronta)
		c.pronta = pronta
	}
}

func (c *conferencia) anotarFalha(pessoa string) {
	c.usou = true
	c.corpus = append(c.corpus, pessoa)
	c.falha = pessoa
}

// guardar devolve o texto do modelo se todo valor em R$ e toda data dele estão no que as ferramentas devolveram;
// senão, a resposta pronta do cálculo (ou a recusa do motor).
func (c *conferencia) guardar(ctx context.Context, tenant pgtype.UUID, texto string) string {
	if !c.usou {
		return texto
	}
	fora := numerosFora(texto, strings.Join(c.corpus, "\n"))
	if len(fora) == 0 {
		return texto
	}
	slog.WarnContext(ctx, "processos.calculo: número fora do resultado", "tenant_id", tenant.String(), "numeros", len(fora))
	switch {
	case c.pronta != "":
		return c.pronta
	case c.falha != "":
		return c.falha
	}
	return semConferencia
}

// numerosFora são os valores e datas da resposta que não aparecem no resultado.
func numerosFora(resposta, resultado string) []string {
	permitidos := map[string]bool{}
	for _, n := range numerosDe(resultado) {
		permitidos[n] = true
	}
	for _, d := range reData.FindAllString(resultado, -1) {
		permitidos[canonMes(d[strings.Index(d, "/")+1:])] = true // o mês de uma data citada também vale
	}
	var fora []string
	for _, n := range numerosDe(resposta) {
		if !permitidos[n] {
			fora = append(fora, n)
		}
	}
	return fora
}

// numerosDe tira do texto os valores em R$ e as datas (dd/mm/aaaa e mm/aaaa) na forma canônica.
func numerosDe(texto string) []string {
	var ns []string
	for _, m := range reMoeda.FindAllString(texto, -1) {
		ns = append(ns, canonMoeda(m))
	}
	for _, d := range reData.FindAllString(texto, -1) {
		dia, resto, _ := strings.Cut(d, "/")
		ns = append(ns, dois(dia)+"/"+canonMes(resto))
	}
	for _, m := range reMes.FindAllString(reData.ReplaceAllString(texto, " "), -1) {
		ns = append(ns, canonMes(m))
	}
	return ns
}

// canonMoeda é o valor sem R$, sinal, espaço e ponto de milhar, sempre com centavos: "R$ 1.234" vira "R$1234,00".
func canonMoeda(m string) string {
	s := strings.NewReplacer("R$", "", " ", "", "-", "", ".", "").Replace(m)
	if !strings.Contains(s, ",") {
		s += ",00"
	}
	return "R$" + s
}

func canonMes(m string) string {
	mes, ano, _ := strings.Cut(m, "/")
	return dois(mes) + "/" + ano
}

func dois(s string) string {
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

// textosDoCalculo é o resultado inteiro formatado como a pessoa o lê: resumo, tabelas, totais, critérios, avisos e os
// ajustes gravados.
func textosDoCalculo(c motor.Calculo) []string {
	r := c.Resultado
	ts := []string{r.Titulo, formatar(r.DataBase, motor.ValorData)}
	ts = append(ts, r.Avisos...)
	ts = append(ts, r.Fundamentos...)
	for _, it := range r.Resumo {
		ts = append(ts, formatar(it.Valor, it.Tipo))
	}
	for _, cr := range r.Criterios {
		ts = append(ts, cr.Rotulo, cr.Escolha, cr.Fonte)
	}
	for _, tb := range r.Tabelas {
		ts = append(ts, celulas(tb)...)
	}
	for _, a := range c.AjustesDoCaco {
		ts = append(ts, textoDoAjuste(a))
	}
	return ts
}

func celulas(tb motor.Tabela) []string {
	var ts []string
	for _, col := range tb.Colunas {
		if v := tb.Totais[col.Chave]; v != nil {
			ts = append(ts, formatar(*v, col.Tipo))
		}
		for _, l := range tb.Linhas {
			if v := l.Valores[col.Chave]; v != nil {
				ts = append(ts, formatar(*v, col.Tipo))
			}
		}
	}
	return ts
}
