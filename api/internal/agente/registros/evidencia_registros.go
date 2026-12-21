package registros

// MÍNIMO PARA COMPILAR (p2-ligacao): substituído na integração pelo adaptador do dono (p2-adaptador). Apagar este.

import (
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// evidenciaDe lê o resultado de uma ferramenta; o mínimo só conhece total, base, assinatura e recusa.
func evidenciaDe(n int, ferramenta string, entrada []byte, r ia.Resultado) fatos.Evidencia {
	e := fatos.Evidencia{N: n, Dominio: "registros", Entidade: entidadeClickUp, Ferramenta: ferramenta, Tipo: fatos.TipoContagem}
	var in struct {
		Base string `json:"base"`
	}
	_ = json.Unmarshal(entrada, &in) // entrada já validada pela ferramenta
	e.Base = in.Base
	if r.Erro {
		e.Tipo, e.Recusa = fatos.TipoRecusa, &fatos.Recusa{Classe: fatos.RecusaFalhaTecnica, Frase: r.Conteudo}
		return e
	}
	var v struct {
		Total      *int   `json:"total"`
		Base       string `json:"base"`
		Assinatura string `json:"assinatura"`
	}
	_ = json.Unmarshal([]byte(r.Conteudo), &v)
	e.Total, e.Assinatura = v.Total, v.Assinatura
	if v.Base != "" {
		e.Base = v.Base
	}
	return e
}
