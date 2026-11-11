package tarefa

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Filtro da config da visualização (spec 055-D, item 29): o operador tem que servir para o campo (no campo
// personalizado, para o tipo dele) e cada valor tem o formato que o campo pede.

const tituloOperador = "Operador não serve para o campo"

// regraFiltro diz os operadores do campo e confere um valor (nil = o campo não leva valor).
type regraFiltro struct {
	ops   map[string]bool
	valor func(cfg ConfigCampo, bruto json.RawMessage) bool
}

var (
	opsIgual      = conjunto("e", "nao_e")
	opsIgualVazio = conjunto("e", "nao_e", "vazio", "nao_vazio")
	opsInicio     = conjunto("antes", "depois", "entre", "hoje", "esta_semana", "vazio", "nao_vazio")
	opsData       = conjunto("antes", "depois", "entre", "hoje", "atrasada", "esta_semana", "vazio", "nao_vazio")
	opsTexto      = conjunto("contem", "nao_contem", "vazio", "nao_vazio")
	opsNumero     = conjunto("e", "nao_e", "maior", "menor", "entre", "vazio", "nao_vazio")
	opsPreenchido = conjunto("vazio", "nao_vazio")
	ligacoes      = conjunto("e", "ou")
	gruposStatus  = conjunto(GrupoNaoIniciado, GrupoAtivo, GrupoFechado)
)

// filtrosFixos são os campos da tarefa; "lista" só vale fora da lista (conferido em condicao).
var filtrosFixos = map[string]regraFiltro{
	"status":      {opsIgual, valorID},
	"grupo":       {opsIgual, valorEnum(gruposStatus)},
	"responsavel": {opsIgualVazio, valorIDouEu},
	"prioridade":  {opsIgual, valorEnum(prioridades)},
	"tag":         {opsIgualVazio, valorID},
	"prazo":       {opsData, valorInstante},
	"inicio":      {opsInicio, valorInstante},
	"tipo":        {opsIgual, valorEnum(tiposDeEvento)},
	"tipoId":      {opsIgualVazio, valorID},
	"criadaPor":   {opsIgual, valorID},
	"tarefaPai":   {opsIgualVazio, valorID},
	"lista":       {opsIgual, valorID},
}

// filtrosPorTipo são os tipos de campo personalizado que filtram; os calculados (fórmula, votação, progresso
// automático) não estão no banco e ficam de fora.
var filtrosPorTipo = map[string]regraFiltro{
	tipoCampoTexto: {opsTexto, valorTexto}, tipoCampoTextoLongo: {opsTexto, valorTexto},
	tipoCampoEmail: {opsTexto, valorTexto}, tipoCampoTelefone: {opsTexto, valorTexto}, tipoCampoURL: {opsTexto, valorTexto},
	tipoCampoNumero: {opsNumero, valorNumero}, tipoCampoMoeda: {opsNumero, valorNumero},
	tipoCampoAvaliacao: {opsNumero, valorNumero}, tipoCampoProgresso: {opsNumero, valorNumero},
	tipoCampoData:          {opsData, valorInstante},
	tipoCampoListaSuspensa: {opsIgualVazio, valorOpcao}, tipoCampoEtiquetas: {opsIgualVazio, valorOpcao},
	tipoCampoPessoas: {opsIgualVazio, valorID}, tipoCampoRelacao: {opsIgualVazio, valorID},
	tipoCampoCaixa:    {conjunto("e"), valorBool},
	tipoCampoArquivos: {opsPreenchido, nil}, tipoCampoLocal: {opsPreenchido, nil},
}

// quantosValores: sem valor, um, dois (entre) ou de 1 a 50 (e, nao_e).
func quantosValores(op string) (minimo, maximo int) {
	switch op {
	case "vazio", "nao_vazio", "hoje", "atrasada", "esta_semana":
		return 0, 0
	case "entre":
		return 2, 2
	case "e", "nao_e":
		return 1, 50
	}
	return 1, 1
}

func (c *conferencia) filtrar(f *FiltrosVisualizacao) error { return c.filtrarEm("filtros", f) }

// filtrarEm confere o filtro com o caminho dado (filtros, filtroGlobal, cards[2].filtro).
func (c *conferencia) filtrarEm(caminho string, f *FiltrosVisualizacao) error {
	if f == nil {
		return nil
	}
	if !ligacoes[f.Ligacao] {
		return erroConfig(caminho+".ligacao", tituloConfigInvalida)
	}
	if len(f.Condicoes) > 20 {
		return erroConfig(caminho+".condicoes", "Até 20 condições")
	}
	for i := range f.Condicoes {
		if err := c.condicao(fmt.Sprintf("%s.condicoes[%d]", caminho, i), &f.Condicoes[i]); err != nil {
			return err
		}
	}
	return nil
}

func (c *conferencia) condicao(caminho string, k *CondicaoFiltro) error {
	regra, cfg, err := c.regraDaCondicao(caminho, k)
	if err != nil {
		return err
	}
	if !regra.ops[k.Operador] {
		return erroConfig(caminho+".operador", tituloOperador)
	}
	minimo, maximo := quantosValores(k.Operador)
	if k.TipoCampo == tipoCampoCaixa {
		maximo = 1
	}
	return contarValores(caminho, k.Valores, minimo, maximo, regra, cfg)
}

// regraDaCondicao acha a regra do campo fixo ou do tipo do campo personalizado.
func (c *conferencia) regraDaCondicao(caminho string, k *CondicaoFiltro) (regraFiltro, ConfigCampo, error) {
	if k.Campo == "lista" && c.dono.Tipo == noLista {
		return regraFiltro{}, ConfigCampo{}, erroConfig(caminho+".campo", "Filtro por lista só fora da lista")
	}
	if regra, ok := filtrosFixos[k.Campo]; ok {
		_, err := c.campo(caminho, k.Campo, &k.CampoID)
		return regra, ConfigCampo{}, err
	}
	if k.Campo != "campo" {
		return regraFiltro{}, ConfigCampo{}, erroConfig(caminho+".campo", tituloConfigInvalida)
	}
	tipo, err := c.campo(caminho, k.Campo, &k.CampoID)
	if err != nil {
		return regraFiltro{}, ConfigCampo{}, err
	}
	regra, ok := filtrosPorTipo[tipo]
	if !ok || !c.armazenado(k.CampoID) {
		return regraFiltro{}, ConfigCampo{}, erroConfig(caminho+".campoId", "Este campo não filtra")
	}
	k.TipoCampo = tipo
	return regra, c.campos[k.CampoID].cfg, nil
}

func contarValores(caminho string, vs []json.RawMessage, minimo, maximo int, regra regraFiltro, cfg ConfigCampo) error {
	if len(vs) < minimo || len(vs) > maximo {
		return erroConfig(caminho+".valores", "Quantidade de valores não serve para o operador")
	}
	for i, v := range vs {
		if !regra.valor(cfg, v) {
			return erroConfig(fmt.Sprintf("%s.valores[%d]", caminho, i), "Valor inválido para o campo")
		}
	}
	return nil
}

func texto(bruto json.RawMessage) (string, bool) {
	var s string
	return s, json.Unmarshal(bruto, &s) == nil
}

func valorID(_ ConfigCampo, bruto json.RawMessage) bool {
	s, ok := texto(bruto)
	var id pgtype.UUID
	return ok && id.Scan(s) == nil && id.String() == strings.ToLower(s)
}

// valorIDouEu: o "eu" é resolvido no servidor na hora da consulta, para valer para quem abre a visualização.
func valorIDouEu(cfg ConfigCampo, bruto json.RawMessage) bool {
	s, ok := texto(bruto)
	return (ok && s == "eu") || valorID(cfg, bruto)
}

func valorEnum(validos map[string]bool) func(ConfigCampo, json.RawMessage) bool {
	return func(_ ConfigCampo, bruto json.RawMessage) bool {
		s, ok := texto(bruto)
		return ok && validos[s]
	}
}

func valorInstante(_ ConfigCampo, bruto json.RawMessage) bool {
	s, ok := texto(bruto)
	_, err := time.Parse(time.RFC3339, s)
	return ok && err == nil
}

func valorTexto(_ ConfigCampo, bruto json.RawMessage) bool {
	s, ok := texto(bruto)
	return ok && strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 200 && !temNUL(s)
}

func valorNumero(cfg ConfigCampo, bruto json.RawMessage) bool {
	_, ok := numeroValido(cfg, bruto)
	return ok
}

func valorOpcao(cfg ConfigCampo, bruto json.RawMessage) bool {
	s, ok := texto(bruto)
	return ok && opcaoDe(cfg, s)
}

func valorBool(cfg ConfigCampo, bruto json.RawMessage) bool {
	_, ok := caixaValida(cfg, bruto)
	return ok
}
