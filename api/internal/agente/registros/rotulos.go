package registros

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/historico"
)

// Rótulos técnicos dos grupos especiais, como o módulo historico os devolve.
const (
	rotuloNulo       = "(nulo)"
	rotuloListaVazia = "(lista vazia)"
	rotuloSemData    = "(sem data válida)"
)

// RotuloExibicao troca o rótulo técnico de um grupo especial pelo de exibição (contrato da correção do CACO);
// rótulo comum fica como veio do módulo.
func RotuloExibicao(agruparPor, rotulo string) string {
	switch {
	case agruparPor == "responsavel" && rotulo == rotuloNulo:
		return "sem responsável (campo nulo)"
	case agruparPor == "responsavel" && rotulo == rotuloListaVazia:
		return "sem responsável (lista vazia)"
	case agruparPor == "mes_prazo" && rotulo == rotuloNulo:
		return "sem prazo"
	case agruparPor == "mes_prazo" && rotulo == rotuloSemData:
		return "prazo sem data válida"
	case rotulo == rotuloNulo:
		return "sem valor"
	}
	return rotulo
}

// comRotulos põe o rótulo de exibição nos grupos de uma contagem, numa cópia (o valor do módulo não muda).
func comRotulos(v any, params json.RawMessage) any {
	ct, ok := v.(historico.Contagem)
	if !ok || len(ct.Grupos) == 0 {
		return v
	}
	var e struct {
		AgruparPor string `json:"agruparPor"`
	}
	_ = json.Unmarshal(params, &e) // params é a consulta já validada; sem agrupamento, só "(nulo)" muda
	gs := make([]historico.Grupo, len(ct.Grupos))
	for i, g := range ct.Grupos {
		g.Rotulo = RotuloExibicao(e.AgruparPor, g.Rotulo)
		gs[i] = g
	}
	ct.Grupos = gs
	return ct
}
