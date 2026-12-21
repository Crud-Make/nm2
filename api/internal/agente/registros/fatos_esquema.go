package registros

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

// camposDoEsquema separa os campos que o responder pediu (intenção do modelo): os que o vocabulário resolve (caixa,
// acento, singular, plural ou a chave) voltam pela chave de Item.Campos, para serem mostrados; só o que nada resolve
// é fora do esquema (nem campo, nem dimensão, nem ID ou título). O nome fora sai limpo por ecoado, senão "pedido".
func camposDoEsquema(entrada []byte) (resolvidos, fora []string) {
	var r struct {
		Campos []string `json:"campos"`
	}
	_ = json.Unmarshal(entrada, &r) // responder ilegível: nenhum campo pedido
	for _, c := range r.Campos {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if k, ok := chaveDoCampo(normalizar(c)); ok {
			resolvidos = juntar(resolvidos, []string{k}) // ID e título voltam com chave vazia: sempre mostrados
			continue
		}
		fora = juntar(fora, []string{ecoado(c, campoPedido)})
	}
	return resolvidos, fora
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
