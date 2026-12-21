package registros

import (
	"encoding/json"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// dominioRegistros é o domínio que este adaptador declara ao núcleo de fatos (decisão 036, (b) Evidência).
const dominioRegistros = "registros"

// evidenciaDe traduz o resultado de uma ferramenta do domínio, como foi ao modelo (com ou sem a marcação de dado e
// a marca de fonte), na evidência do núcleo. Só lê: o JSON é o que devolver.go produziu e a recusa é uma frase fixa
// deste pacote; nada aqui chama o módulo historico.
func evidenciaDe(n int, ferramenta string, entrada []byte, r ia.Resultado) fatos.Evidencia {
	e := fatos.Evidencia{N: n, Dominio: dominioRegistros, Entidade: entidadeClickUp, Ferramenta: ferramenta,
		Base: baseDaEvidencia(ferramenta, entrada)}
	if r.Erro {
		return recusaDe(e, entrada, r.Conteudo)
	}
	b := []byte(semMarcacao(r.Conteudo))
	var ok bool
	switch ferramenta {
	case ContarRegistros.Nome:
		ok = evContagem(&e, entrada, b)
	case ListarRegistros.Nome:
		ok = evLista(&e, entrada, b)
	case ValoresDosFiltros.Nome:
		ok = evValores(&e, b)
	case RastrearFotografia.Nome:
		ok = evRastreio(&e, b)
	case ReconciliarFotografia.Nome:
		ok = evReconciliacao(&e, b)
	}
	if !ok { // ferramenta desconhecida ou JSON ilegível: na dúvida, nenhum fato sai dele
		return recusaDe(e, entrada, FraseFalhaConsulta)
	}
	return e
}

// semMarcacao tira a marcação de dado não confiável (devolver.go); o "fonte" da marca de fonte é ignorado na leitura.
func semMarcacao(s string) string {
	if d, ok := strings.CutPrefix(s, abreDado); ok {
		s, _ = strings.CutSuffix(d, fechaDado)
	}
	return s
}

// baseDaEntrada é a base pedida; vazia é a histórica, como no módulo (consulta_valores.go, consulta_contar.go).
// Rastreio e reconciliação são sempre da fotografia histórica.
func baseDaEvidencia(ferramenta string, entrada []byte) string {
	var e struct {
		Base string `json:"base"`
	}
	_ = json.Unmarshal(entrada, &e) // entrada ilegível fica com a base padrão
	if e.Base == "" || ferramenta == RastrearFotografia.Nome || ferramenta == ReconciliarFotografia.Nome {
		return historico.BaseHistorico
	}
	return e.Base
}

// evContagem lê a contagem (historico.Contagem com os rótulos de exibição de rotulos.go).
func evContagem(e *fatos.Evidencia, entrada, b []byte) bool {
	var c historico.Contagem
	var bruto map[string]json.RawMessage
	if json.Unmarshal(b, &c) != nil || json.Unmarshal(b, &bruto) != nil || bruto["total"] == nil {
		return false
	}
	e.Tipo, e.Total, e.MultiValor, e.Assinatura, e.Avisos = fatos.TipoContagem, &c.Total, c.MultiValor, c.Assinatura, c.Avisos
	e.Base = baseOu(c.Base, e.Base)
	e.Fotografia = fotografiaDe(c.Fotografia)
	e.Agrupamento = lerEntrada(entrada).AgruparPor
	for _, g := range c.Grupos {
		e.Grupos = append(e.Grupos, fatos.Grupo{Rotulo: g.Rotulo, Total: g.Total, Especial: especialDe(e.Agrupamento, g)})
	}
	e.Filtros = filtrosDe(lerEntrada(entrada).Filtros, c.FiltrosAplicados)
	if c.Total == 0 {
		e.Lacunas = naoLocalizados(entrada, nil)
	}
	return true
}

// evLista lê a página: a página não traz filtrosAplicados, então os filtros são os da entrada já validada.
func evLista(e *fatos.Evidencia, entrada, b []byte) bool {
	var p struct {
		historico.Pagina
		Itens []map[string]json.RawMessage `json:"itens"`
	}
	if json.Unmarshal(b, &p) != nil || p.Itens == nil {
		return false
	}
	e.Tipo, e.Total, e.Assinatura, e.Avisos = fatos.TipoLista, &p.Total, p.Assinatura, p.Avisos
	e.Base = baseOu(p.Base, e.Base)
	e.Fotografia = fotografiaDe(p.Fotografia)
	e.Filtros = filtrosDe(lerEntrada(entrada).Filtros, nil)
	vistos := map[string]bool{}
	for _, it := range p.Itens {
		item := itemDe(it)
		vistos[item.ID] = true
		e.Itens = append(e.Itens, item)
	}
	if p.ProximoCursor == "" {
		e.Lacunas = naoLocalizados(entrada, vistos)
	}
	return true
}

func baseOu(daSaida, daEntrada string) string {
	if daSaida != "" {
		return daSaida
	}
	return daEntrada
}

func fotografiaDe(f *historico.FotografiaDaConsulta) *fatos.Fotografia {
	if f == nil {
		return nil
	}
	return &fatos.Fotografia{ID: f.ID, Sha256: f.Sha256, ValidadaEm: f.ValidadaEm}
}

// especialDe marca o grupo da lacuna pelo rótulo técnico que rotulos.go trocou: chave nula é sempre lacuna.
func especialDe(agrupar string, g historico.Grupo) string {
	switch {
	case g.Chave != nil:
		return ""
	case g.Rotulo == RotuloExibicao(agrupar, rotuloListaVazia):
		return fatos.EstadoListaVazia
	case g.Rotulo == RotuloExibicao(agrupar, rotuloSemData):
		return fatos.EstadoTextoNaoData
	}
	return fatos.EstadoNulo
}

// naoLocalizados: só uma consulta que pede IDs e nada mais prova que o ID pedido não veio. ID de outro espaço e ID
// que não existe saem iguais: a lacuna leva só o ID pedido, nunca o porquê.
func naoLocalizados(entrada []byte, vistos map[string]bool) []fatos.Lacuna {
	f := lerEntrada(entrada).Filtros
	if f == nil || len(f.IDs) == 0 {
		return nil
	}
	so := *f
	so.IDs = nil
	if !filtrosVazios(so) {
		return nil
	}
	var out []fatos.Lacuna
	for _, id := range f.IDs {
		if !vistos[id] {
			out = append(out, fatos.Lacuna{Classe: fatos.LacunaNaoLocalizado, ID: id})
		}
	}
	return out
}

func filtrosVazios(f filtros) bool {
	b, _ := json.Marshal(f) // struct de listas e ponteiros sempre se codifica
	return string(b) == "{}"
}

// lerEntrada lê a consulta como o módulo a recebeu; ilegível fica vazia (não houve consulta com ela).
func lerEntrada(entrada []byte) consulta {
	var c consulta
	_ = json.Unmarshal(entrada, &c)
	return c
}
