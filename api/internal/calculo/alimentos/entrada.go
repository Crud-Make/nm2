package alimentos

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/big"
	"strconv"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// numero aceita valor em texto ("1234.56") ou número JSON, sem passar por float.
type numero string

// UnmarshalJSON guarda o literal do número ou o texto entre aspas.
func (n *numero) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, []byte("null")) {
		*n = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		s, err := strconv.Unquote(string(b))
		if err != nil {
			return err
		}
		*n = numero(strings.TrimSpace(s))
		return nil
	}
	*n = numero(b)
	return nil
}

// rat lê o número exato; vazio é nil.
func (n numero) rat() (*big.Rat, bool) {
	if n == "" {
		return nil, true
	}
	return new(big.Rat).SetString(strings.ReplaceAll(string(n), ",", "."))
}

// rendimento é a base do mês informada pelo advogado (contracheque).
type rendimento struct {
	Competencia string `json:"competencia"`
	Valor       numero `json:"valor"`
}

// pagamento é um valor pago pelo alimentante, com a prestação que ele indicou (CC 352), se indicou.
type pagamento struct {
	Data              string `json:"data"`
	Valor             numero `json:"valor"`
	PrestacaoIndicada string `json:"prestacaoIndicada"`
	Imputacao         string `json:"imputacao"`
}

// formulario é o formulário cru, com as chaves do catálogo.
type formulario struct {
	NumeroProcesso            string       `json:"numeroProcesso"`
	Vara                      string       `json:"vara"`
	Autor                     string       `json:"autor"`
	Reu                       string       `json:"reu"`
	DataNascimentoAlimentando string       `json:"dataNascimentoAlimentando"`
	VinculoAlimentante        string       `json:"vinculoAlimentante"`
	DataEmancipacao           string       `json:"dataEmancipacao"`
	TituloData                string       `json:"tituloData"`
	Modalidade                string       `json:"modalidade"`
	Valor                     numero       `json:"valor"`
	Percentual                numero       `json:"percentual"`
	DiaVencimento             numero       `json:"diaVencimento"`
	Inicio                    string       `json:"inicio"`
	Fim                       string       `json:"fim"`
	Rendimentos               []rendimento `json:"rendimentos"`
	Incide13                  *bool        `json:"incide13"`
	IncideFerias              *bool        `json:"incideFerias"`
	MesFerias                 numero       `json:"mesFerias"`
	Pagamentos                []pagamento  `json:"pagamentos"`
	DataAjuizamento           string       `json:"dataAjuizamento"`
	Rito                      string       `json:"rito"`
	AplicarPrescricao         *bool        `json:"aplicarPrescricao"`
	HonorariosPrisao          bool         `json:"honorariosPrisao"`
	MultaHonorariosPenhora    bool         `json:"multaHonorariosPenhora"`
	Regime                    string       `json:"regime"`
	CorrecaoTitulo            string       `json:"correcaoTitulo"`
	JurosTitulo               string       `json:"jurosTitulo"`
	JurosMensal               numero       `json:"jurosMensal"`
	Observacoes               string       `json:"observacoes"`
}

// lerFormulario decodifica o JSON; tipo errado vira ErroDeCampo com a chave (cenário 4).
func lerFormulario(cru json.RawMessage) (formulario, error) {
	var f formulario
	if len(bytes.TrimSpace(cru)) == 0 {
		return f, erro("formulario", "formulário vazio")
	}
	if err := json.Unmarshal(cru, &f); err != nil {
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) && te.Field != "" {
			return f, erro(te.Field, "tipo de valor inválido")
		}
		return f, erro("formulario", "JSON inválido")
	}
	return f, nil
}

// opcao devolve o valor escolhido ou o padrão; valor fora da lista é erro do campo.
func opcao(campo, valor, padrao string, validos ...string) (string, error) {
	if valor == "" {
		return padrao, nil
	}
	for _, v := range validos {
		if v == valor {
			return valor, nil
		}
	}
	return "", erro(campo, "opção inválida: "+valor)
}

// erro monta o ErroDeCampo.
func erro(campo, motivo string) error { return &motor.ErroDeCampo{Campo: campo, Motivo: motivo} }
