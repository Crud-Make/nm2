package previdenciario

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

// recebido é uma linha da lista "recebidos": o que o INSS já pagou na competência.
type recebido struct {
	Competencia string `json:"competencia"`
	Valor       numero `json:"valor"`
}

// decimoRecebido é uma linha da lista "decimosRecebidos": o 13º que o INSS já pagou no ano.
type decimoRecebido struct {
	Ano   numero `json:"ano"`
	Valor numero `json:"valor"`
}

// formulario é o formulário cru, com as chaves do catálogo.
type formulario struct {
	NumeroProcesso         string           `json:"numeroProcesso"`
	Vara                   string           `json:"vara"`
	Autor                  string           `json:"autor"`
	Reu                    string           `json:"reu"`
	Natureza               string           `json:"natureza"`
	DIB                    string           `json:"dib"`
	RMI                    numero           `json:"rmi"`
	PodeSerMenorQueOMinimo bool             `json:"podeSerMenorQueOMinimo"`
	DataFinal              string           `json:"dataFinal"`
	Cessou                 bool             `json:"cessou"`
	DataConta              string           `json:"dataConta"`
	DataAjuizamento        string           `json:"dataAjuizamento"`
	DataCitacao            string           `json:"dataCitacao"`
	DataSentenca           string           `json:"dataSentenca"`
	DER                    string           `json:"der"`
	DecisaoAdministrativa  string           `json:"decisaoAdministrativa"`
	Incapaz                bool             `json:"incapaz"`
	Recebidos              []recebido       `json:"recebidos"`
	DecimosRecebidos       []decimoRecebido `json:"decimosRecebidos"`
	PosAgosto2025          string           `json:"posAgosto2025"`
	TermoInicialJuros      string           `json:"termoInicialJuros"`
	DataInicioJuros        string           `json:"dataInicioJuros"`
	ProRataPontas          string           `json:"proRataPontas"`
	PrimeiroReajuste       string           `json:"primeiroReajuste"`
	JurosAntesDaCitacao    string           `json:"jurosAntesDaCitacao"`
	HonorariosPercentual   numero           `json:"honorariosPercentual"`
	HonorariosMarco        string           `json:"honorariosMarco"`
	DataAcordao            string           `json:"dataAcordao"`
	RenunciaExcedente      bool             `json:"renunciaExcedente"`
	Arredondamento         string           `json:"arredondamento"`
	DecimoAnoFinal         string           `json:"decimoAnoFinal"`
	Observacoes            string           `json:"observacoes"`
}

// lerFormulario decodifica o JSON; tipo errado vira ErroDeCampo com a chave (cenário 4).
func lerFormulario(cru json.RawMessage) (formulario, error) {
	var f formulario
	if len(bytes.TrimSpace(cru)) == 0 {
		return f, &motor.ErroDeCampo{Campo: "formulario", Motivo: "formulário vazio"}
	}
	if err := json.Unmarshal(cru, &f); err != nil {
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) && te.Field != "" {
			return f, &motor.ErroDeCampo{Campo: te.Field, Motivo: "tipo de valor inválido"}
		}
		return f, &motor.ErroDeCampo{Campo: "formulario", Motivo: "JSON inválido"}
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
	return "", &motor.ErroDeCampo{Campo: campo, Motivo: "opção inválida: " + valor}
}

// erro monta o ErroDeCampo.
func erro(campo, motivo string) error { return &motor.ErroDeCampo{Campo: campo, Motivo: motivo} }
