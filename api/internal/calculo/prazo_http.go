package calculo

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/api/internal/plataforma/calendario"
)

type pedidoPrazo struct {
	Data                       string `json:"data"`
	Forma                      string `json:"forma"`
	Dias                       int    `json:"dias"`
	EmDiasUteis                bool   `json:"emDiasUteis"`
	Beneficio                  string `json:"beneficio"`
	ProcessoEletronico         bool   `json:"processoEletronico"`
	IncluirForenses            *bool  `json:"incluirForenses"`
	IncluirSuspensaoDeFimDeAno *bool  `json:"incluirSuspensaoDeFimDeAno"`
	FeriadosLocais             []struct {
		Data string `json:"data"`
		Nome string `json:"nome"`
	} `json:"feriadosLocais"`
}

// prazoHTTP é o POST /v1/calculos/prazo; forenses e suspensão vêm ligados quando omitidos, como na tela.
func prazoHTTP(w http.ResponseWriter, r *http.Request) {
	var p pedidoPrazo
	if !lerCorpo(w, r, &p) {
		return
	}
	e, err := p.entrada()
	if err != nil {
		responderErro(w, r, err)
		return
	}
	res, err := CalcularPrazo(e)
	if err != nil {
		responderErro(w, r, err)
		return
	}
	responderCom(w, http.StatusOK, "application/json", res)
}

// PrazoDoJSON é o cálculo do POST /v1/calculos/prazo para o agente de Processos (x-agente calcular_prazo).
func PrazoDoJSON(corpo []byte) (ResultadoPrazo, error) {
	var p pedidoPrazo
	if err := json.Unmarshal(corpo, &p); err != nil {
		return ResultadoPrazo{}, &ErroDeCampo{Campo: "pedido", Motivo: "fora do formato"}
	}
	e, err := p.entrada()
	if err != nil {
		return ResultadoPrazo{}, err
	}
	return CalcularPrazo(e)
}

func (p pedidoPrazo) entrada() (EntradaPrazo, error) {
	data, err := dataDoCampo("data", p.Data)
	if err != nil || data.IsZero() {
		return EntradaPrazo{}, &ErroDeCampo{Campo: "data", Motivo: "data em AAAA-MM-DD"}
	}
	if len(p.FeriadosLocais) > 50 {
		return EntradaPrazo{}, &ErroDeCampo{Campo: "feriadosLocais", Motivo: "no máximo 50"}
	}
	locais := make(map[time.Time]string, len(p.FeriadosLocais))
	for _, f := range p.FeriadosLocais {
		d, err := dataDoCampo("feriadosLocais", f.Data)
		if err != nil || d.IsZero() || f.Nome == "" || len([]rune(f.Nome)) > 80 {
			return EntradaPrazo{}, &ErroDeCampo{Campo: "feriadosLocais", Motivo: "data em AAAA-MM-DD e nome de até 80 letras"}
		}
		locais[d] = f.Nome
	}
	return EntradaPrazo{Data: data, Forma: p.Forma, Dias: p.Dias, EmDiasUteis: p.EmDiasUteis, Beneficio: p.Beneficio,
		ProcessoEletronico: p.ProcessoEletronico, Calendario: calendario.Opcoes{Forenses: ligado(p.IncluirForenses),
			Suspensao: ligado(p.IncluirSuspensaoDeFimDeAno), Locais: locais}}, nil
}

func ligado(b *bool) bool { return b == nil || *b }
