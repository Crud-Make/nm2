package prescricaopenal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// numero aceita inteiro em texto ("2") ou número JSON.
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
			return fmt.Errorf("número entre aspas: %w", err)
		}
		*n = numero(strings.TrimSpace(s))
		return nil
	}
	*n = numero(b)
	return nil
}

// suspensaoForm é uma linha da lista "suspensoes".
type suspensaoForm struct {
	Motivo string `json:"motivo"`
	De     string `json:"de"`
	Ate    string `json:"ate"`
}

// formulario é o formulário cru, com as chaves do catálogo.
type formulario struct {
	NumeroProcesso             string          `json:"numeroProcesso"`
	Vara                       string          `json:"vara"`
	Autor                      string          `json:"autor"`
	Reu                        string          `json:"reu"`
	Crime                      string          `json:"crime"`
	PenaMaximaAnos             numero          `json:"penaMaximaAnos"`
	PenaMaximaMeses            numero          `json:"penaMaximaMeses"`
	PenaMaximaDias             numero          `json:"penaMaximaDias"`
	PenaAplicadaAnos           numero          `json:"penaAplicadaAnos"`
	PenaAplicadaMeses          numero          `json:"penaAplicadaMeses"`
	PenaAplicadaDias           numero          `json:"penaAplicadaDias"`
	TipoFato                   string          `json:"tipoFato"`
	DataFato                   string          `json:"dataFato"`
	AcrescimoContinuidade      string          `json:"acrescimoContinuidade"`
	NaturezaContraMenor        string          `json:"naturezaContraMenor"`
	DataNascimentoVitima       string          `json:"dataNascimentoVitima"`
	DataPropositura            string          `json:"dataPropositura"`
	DataNascimentoReu          string          `json:"dataNascimentoReu"`
	Reincidente                bool            `json:"reincidente"`
	ViolenciaSexualMulher      bool            `json:"violenciaSexualMulher"`
	DataReferencia             string          `json:"dataReferencia"`
	DataRecebimentoDenuncia    string          `json:"dataRecebimentoDenuncia"`
	DataPronuncia              string          `json:"dataPronuncia"`
	DataConfirmacaoPronuncia   string          `json:"dataConfirmacaoPronuncia"`
	DataSentenca               string          `json:"dataSentenca"`
	DataAcordao                string          `json:"dataAcordao"`
	DataTransitoAcusacao       string          `json:"dataTransitoAcusacao"`
	DataTransitoAmbas          string          `json:"dataTransitoAmbas"`
	DataInicioCumprimento      string          `json:"dataInicioCumprimento"`
	DataInterrupcaoExecucao    string          `json:"dataInterrupcaoExecucao"`
	PenaRestanteAnos           numero          `json:"penaRestanteAnos"`
	PenaRestanteMeses          numero          `json:"penaRestanteMeses"`
	PenaRestanteDias           numero          `json:"penaRestanteDias"`
	DataContinuacaoCumprimento string          `json:"dataContinuacaoCumprimento"`
	DataReincidencia           string          `json:"dataReincidencia"`
	Suspensoes                 []suspensaoForm `json:"suspensoes"`
	Observacoes                string          `json:"observacoes"`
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

// erro monta o ErroDeCampo (422).
func erro(campo, motivo string) error { return &motor.ErroDeCampo{Campo: campo, Motivo: motivo} }

// inteiro lê um inteiro não negativo; vazio é zero.
func inteiro(campo string, n numero) (int, error) {
	if n == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(string(n))
	if err != nil || v < 0 || v > 999 {
		return 0, erro(campo, "inteiro de 0 a 999: "+string(n))
	}
	return v, nil
}

// dataEm lê "AAAA-MM-DD"; vazio volta zero sem erro. Data impossível (31/02) é recusada pelo time.Parse.
func dataEm(campo, s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, erro(campo, "data inválida: "+s)
	}
	return d, nil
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
