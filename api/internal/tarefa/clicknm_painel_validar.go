package tarefa

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Conferência dos cards do painel (spec 055-I, item 56): até 24, id único, tipo e config do contrato, filtro como o
// da consulta (decisão 025) e campo do cálculo do tenant e visível; erro é 422 com o caminho (ex.: cards[3].limite).

var (
	porCarga       = conjunto("status", "responsavel", "prioridade", "tag")
	porGrafico     = conjunto("status", "responsavel", "prioridade", "tag", "tempo")
	formasGrafico  = conjunto("barras", "linhas", "pizza", "bateria")
	operacoesCalc  = conjunto("soma", "media", "minimo", "maximo")
	camposCalculo  = conjunto("estimativa", "pontos", "tempoLancado", "campo")
	calculaveis    = conjunto(tipoCampoNumero, tipoCampoMoeda)
	medidasGrafico = conjunto("criadas", "concluidas")
	periodosGraf   = conjunto("dia", "semana")
	porTempo       = conjunto("pessoa", "dia")
	periodosTempo  = conjunto("semana", "mes")
)

const tituloCardInvalido = "Card do painel inválido"

func erroCard(caminho string) error { return erroConfig(caminho, tituloCardInvalido) }

// cards confere a lista de cards da config.
func (c *conferencia) cards(cs []CardPainel) error {
	if len(cs) > maxCardsPainel {
		return erroConfig("cards", fmt.Sprintf("Até %d cards", maxCardsPainel))
	}
	ids, discussao := map[string]bool{}, false
	for i := range cs {
		caminho := fmt.Sprintf("cards[%d]", i)
		if err := c.card(caminho, &cs[i]); err != nil {
			return err
		}
		if ids[cs[i].ID] {
			return erroConfig(caminho+".id", "Card repetido no painel")
		}
		ids[cs[i].ID] = true
		if cs[i].Tipo == cardDiscussao && discussao {
			return erroConfig(caminho, "Só uma discussão por painel")
		}
		discussao = discussao || cs[i].Tipo == cardDiscussao
	}
	return nil
}

// card confere a parte comum, os campos do tipo e a config de cada tipo.
func (c *conferencia) card(caminho string, k *CardPainel) error {
	var id pgtype.UUID
	if id.Scan(k.ID) != nil {
		return erroCard(caminho + ".id")
	}
	k.ID = id.String()
	aceitos, ok := camposDoTipo[k.Tipo]
	if !ok {
		return erroCard(caminho + ".tipo")
	}
	if !textoCurto(k.Titulo, 80) {
		return erroCard(caminho + ".titulo")
	}
	if k.Largura < 1 || k.Largura > 4 {
		return erroCard(caminho + ".largura")
	}
	if k.Altura == nil {
		k.Altura = new(1) // card salvo antes da 055-I2
	}
	if *k.Altura < 1 || *k.Altura > 3 {
		return erroCard(caminho + ".altura")
	}
	for _, nome := range k.preenchidos() {
		if !aceitos[nome] {
			return erroCard(caminho + "." + nome)
		}
	}
	if err := c.filtrarEm(caminho+".filtro", k.Filtro); err != nil {
		return err
	}
	return c.configDoCard(caminho, k)
}

// textoCurto: de 1 a maximo caracteres, sem só espaço e sem NUL.
func textoCurto(s string, maximo int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= maximo && !temNUL(s)
}

func (c *conferencia) configDoCard(caminho string, k *CardPainel) error {
	switch k.Tipo {
	case cardCarga:
		return exigir(porCarga[k.Por], caminho+".por")
	case cardLista:
		if k.Limite < 1 || k.Limite > 20 {
			return erroCard(caminho + ".limite")
		}
		return c.ordenarEm(caminho+".ordenar", k.Ordenar)
	case cardCalculo:
		return c.calculo(caminho, k)
	case cardGrafico:
		return grafico(caminho, k)
	case cardTempo:
		if err := exigir(porTempo[k.Por], caminho+".por"); err != nil {
			return err
		}
		return exigir(periodosTempo[k.Periodo], caminho+".periodo")
	case cardTexto:
		return exigir(utf8.RuneCountInString(k.Texto) <= 2000 && !temNUL(k.Texto), caminho+".texto")
	case cardLink:
		if err := exigir(textoCurto(k.Rotulo, 80), caminho+".rotulo"); err != nil {
			return err
		}
		return exigir(urlHTTPS(k.URL), caminho+".url")
	case cardSprint:
		return c.sprintDoCard(caminho, k)
	case cardMetas:
		return metasDoCard(caminho, k)
	}
	return nil
}

func exigir(ok bool, caminho string) error {
	if !ok {
		return erroCard(caminho)
	}
	return nil
}

// urlHTTPS: só https, com host, até 2000 caracteres.
func urlHTTPS(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= 2000 && strings.HasPrefix(s, "https://") && u.Host != "" && !temNUL(s) &&
		!strings.ContainsAny(s, " \t\r\n")
}

// calculo: o campo personalizado é número ou moeda, do tenant e visível; os fixos não levam campoId.
func (c *conferencia) calculo(caminho string, k *CardPainel) error {
	if err := exigir(operacoesCalc[k.Operacao], caminho+".operacao"); err != nil {
		return err
	}
	if err := exigir(camposCalculo[k.Campo], caminho+".campo"); err != nil {
		return err
	}
	if k.Campo == "campo" && k.CampoID == "" {
		return erroConfig(caminho+".campoId", "Campo não encontrado")
	}
	tipo, err := c.campo(caminho, k.Campo, &k.CampoID)
	if err != nil {
		return err
	}
	if k.Campo == "campo" && !calculaveis[tipo] {
		return erroConfig(caminho+".campoId", "Cálculo só com campo número ou moeda")
	}
	k.TipoCampo, k.moeda = tipo, c.campos[k.CampoID].cfg.Moeda
	return nil
}

// grafico: a forma, o por e, só com por tempo, a medida, o período e de 1 a 12 períodos.
func grafico(caminho string, k *CardPainel) error {
	if err := exigir(formasGrafico[k.Forma], caminho+".forma"); err != nil {
		return err
	}
	if err := exigir(porGrafico[k.Por], caminho+".por"); err != nil {
		return err
	}
	if (k.Por == "tempo") != (k.Tempo != nil) {
		return erroCard(caminho + ".tempo")
	}
	if k.Tempo == nil {
		return nil
	}
	t := k.Tempo
	if err := exigir(medidasGrafico[t.Medida], caminho+".tempo.medida"); err != nil {
		return err
	}
	if err := exigir(periodosGraf[t.Periodo], caminho+".tempo.periodo"); err != nil {
		return err
	}
	return exigir(t.Periodos >= 1 && t.Periodos <= 12, caminho+".tempo.periodos")
}
