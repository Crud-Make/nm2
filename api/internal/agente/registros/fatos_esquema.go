package registros

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

// camposForaDoEsquema são os campos que o responder pediu (intenção do modelo) e que a entidade não tem: nem campo,
// nem dimensão, nem ID ou título. O nome sai limpo por ecoado; o que não dá para ecoar vira "pedido".
func camposForaDoEsquema(entrada []byte) []string {
	var r struct {
		Campos []string `json:"campos"`
	}
	_ = json.Unmarshal(entrada, &r) // responder ilegível: nenhum campo pedido
	var fora []string
	for _, c := range r.Campos {
		c = strings.TrimSpace(c)
		_, campo := camposRegistros[c]
		_, dimensao := dimensoesRegistros[c]
		if c == "" || campo || dimensao || slices.Contains(camposDoItem, c) {
			continue
		}
		if c = ecoado(c, campoPedido); !slices.Contains(fora, c) {
			fora = append(fora, c)
		}
	}
	return fora
}

// comLacunaDoEsquema: o campo pedido fora do esquema é falta provada pelo código (o esquema da entidade é fixo), não
// pelo texto do modelo. No registro único vira o estado inexistente do campo; na lista, lacuna da evidência.
func comLacunaDoEsquema(evs []fatos.Evidencia, fora []string) []fatos.Evidencia {
	if len(fora) == 0 {
		return evs
	}
	for i, e := range evs {
		if e.Recusa != nil || e.Tipo != fatos.TipoLista || len(e.Itens) == 0 {
			continue
		}
		if len(e.Itens) == 1 {
			it := e.Itens[0]
			it.Campos = maps.Clone(it.Campos)
			for _, c := range fora {
				it.Campos[c] = fatos.Campo{Estado: fatos.EstadoInexistente}
			}
			evs[i].Itens = []fatos.Item{it}
			continue
		}
		lacunas := slices.Clone(e.Lacunas)
		for _, c := range fora {
			lacunas = append(lacunas, fatos.Lacuna{Classe: fatos.LacunaCampoInexistente, Campo: c})
		}
		evs[i].Lacunas = lacunas
	}
	return evs
}
