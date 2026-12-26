package prescricaopenal

import (
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

var colunasPrazos = []motor.Coluna{
	{Chave: "especie", Rotulo: "Espécie", Tipo: motor.ValorTexto},
	{Chave: "penaConsiderada", Rotulo: "Pena considerada", Tipo: motor.ValorTexto},
	{Chave: "prazo", Rotulo: "Prazo", Tipo: motor.ValorTexto},
	{Chave: "fundamento", Rotulo: "Fundamento", Tipo: motor.ValorTexto},
	{Chave: "situacao", Rotulo: "Situação", Tipo: motor.ValorTexto},
}

// tabelaPrazos: uma linha por espécie calculada, com a pena, o prazo e de onde ele veio.
func (pl planilha) tabelaPrazos() motor.Tabela {
	t := motor.Tabela{Chave: "prazos", Titulo: "Prazos", Colunas: colunasPrazos}
	for _, e := range pl.especies {
		texto, _, consumada := e.situacao()
		v := map[string]*string{"especie": motor.Texto(e.nome), "situacao": motor.Texto(texto),
			"penaConsiderada": nil, "prazo": nil, "fundamento": nil}
		if e.motivo == "" {
			v["penaConsiderada"], v["prazo"] = motor.Texto(textoPena(e.pena)), motor.Texto(textoPrazo(e.prazo.meses))
			v["fundamento"] = motor.Texto(pl.fundamento(e))
		}
		marca := motor.MarcaNormal
		if consumada {
			marca = motor.MarcaPrescrita
		}
		t.Linhas = append(t.Linhas, motor.Linha{Marca: marca, Valores: v})
	}
	return t
}

// fundamento junta a linha do art. 109 e cada ajuste aplicado ao prazo.
func (pl planilha) fundamento(e especie) string {
	partes := []string{e.prazo.linha.fonte + ": pena " + e.prazo.linha.faixa + ", " + textoPrazo(e.prazo.linha.prazoMeses)}
	if e.prazo.metade {
		partes = append(partes, "metade pela idade do réu ("+fonte115+")")
	}
	if e.prazo.reincidencia {
		partes = append(partes, "+1/3 pela reincidência ("+fonte110+", caput)")
	}
	if e.chave != abstrata && pl.p.acrescimo != nil {
		partes = append(partes, "pena sem o acréscimo da continuidade ("+fonte119+"; Súmula 497 STF)")
	}
	if e.chave == restanteCP113 {
		partes = append(partes, "pelo restante da pena ("+fonte113+")")
	}
	return strings.Join(partes, "; ")
}

var colunasIntervalos = []motor.Coluna{
	{Chave: "especie", Rotulo: "Espécie", Tipo: motor.ValorTexto},
	{Chave: "deMarco", Rotulo: "De (marco)", Tipo: motor.ValorTexto},
	{Chave: "deData", Rotulo: "De (data)", Tipo: motor.ValorData},
	{Chave: "ateMarco", Rotulo: "Até (marco)", Tipo: motor.ValorTexto},
	{Chave: "ateData", Rotulo: "Até (data)", Tipo: motor.ValorData},
	{Chave: "dias", Rotulo: "Dias decorridos", Tipo: motor.ValorDias},
	{Chave: "diasSuspensos", Rotulo: "Dias suspensos", Tipo: motor.ValorDias},
	{Chave: "prescreveriaEm", Rotulo: "Prescreveria em", Tipo: motor.ValorData},
	{Chave: "situacao", Rotulo: "Situação", Tipo: motor.ValorTexto},
}

// tabelaIntervalos: cada trecho entre marcos de cada espécie, com a data em que prescreveria.
func (pl planilha) tabelaIntervalos() motor.Tabela {
	t := motor.Tabela{Chave: "intervalos", Titulo: "Intervalos", Colunas: colunasIntervalos}
	for _, e := range pl.especies {
		for _, i := range e.intervalos {
			marca := motor.MarcaNormal
			if i.prescreve {
				marca = motor.MarcaPrescrita
			}
			t.Linhas = append(t.Linhas, motor.Linha{Marca: marca, Valores: map[string]*string{
				"especie": motor.Texto(e.nome), "deMarco": motor.Texto(i.de.nome), "deData": iso(i.de.data),
				"ateMarco": motor.Texto(i.ate.nome), "ateData": iso(i.ate.data),
				"dias":          motor.Texto(strconv.Itoa(diasEntre(i.de.data, i.ate.data))),
				"diasSuspensos": motor.Texto(strconv.Itoa(i.c.suspensos)), "prescreveriaEm": iso(i.c.fim),
				"situacao": motor.Texto(i.situacao())}})
		}
	}
	return t
}

func (i intervalo) situacao() string {
	switch {
	case i.prescreve:
		return "prescrita: o prazo terminou antes de " + strings.ToLower(i.ate.nome[:1]) + i.ate.nome[1:]
	case i.aberto && i.c.aberta:
		return "em curso, suspenso"
	case i.aberto:
		return "em curso"
	}
	return "interrompida a tempo"
}

func iso(d time.Time) *string { return motor.Texto(d.Format(time.DateOnly)) }

var colunasArt109 = []motor.Coluna{
	{Chave: "inciso", Rotulo: "Inciso", Tipo: motor.ValorTexto},
	{Chave: "faixa", Rotulo: "Pena", Tipo: motor.ValorTexto},
	{Chave: "prazo", Rotulo: "Prazo", Tipo: motor.ValorTexto},
	{Chave: "vigencia", Rotulo: "Fatos", Tipo: motor.ValorTexto},
	{Chave: "fonte", Rotulo: "Fonte", Tipo: motor.ValorTexto},
}

// tabelaArt109 lista a tabela datada inteira, para a planilha dizer as linhas da versão das regras (regra geral 2).
func tabelaArt109() motor.Tabela {
	t := motor.Tabela{Chave: "art109", Titulo: "Tabela do CP art. 109", Colunas: colunasArt109}
	for _, l := range tabela109 {
		vig := "todos"
		switch {
		case !l.ate.IsZero():
			vig = "até " + dataBR(l.ate)
		case !l.de.IsZero():
			vig = "desde " + dataBR(l.de)
		}
		t.Linhas = append(t.Linhas, motor.Linha{Marca: motor.MarcaNormal, Valores: map[string]*string{
			"inciso": motor.Texto(l.inciso), "faixa": motor.Texto(l.faixa), "prazo": motor.Texto(textoPrazo(l.prazoMeses)),
			"vigencia": motor.Texto(vig), "fonte": motor.Texto(l.fonte)}})
	}
	return t
}
