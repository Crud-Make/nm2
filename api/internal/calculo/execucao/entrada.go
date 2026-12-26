package execucao

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// numero aceita número JSON ou texto ("25.5"), sem passar por float.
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

type condenacaoForm struct {
	Processo           string `json:"processo"`
	Crime              string `json:"crime"`
	DataFato           string `json:"dataFato"`
	PenaAnos           numero `json:"penaAnos"`
	PenaMeses          numero `json:"penaMeses"`
	PenaDias           numero `json:"penaDias"`
	Hediondo           bool   `json:"hediondo"`
	ResultadoMorte     bool   `json:"resultadoMorte"`
	Violencia          bool   `json:"violencia"`
	Reincidencia       string `json:"reincidencia"`
	Feminicidio        bool   `json:"feminicidio"`
	ComandoOrganizacao bool   `json:"comandoOrganizacao"`
	Milicia            bool   `json:"milicia"`
	TituloXII          bool   `json:"tituloXII"`
	CrimeLei15358      bool   `json:"crimeLei15358"`
	PercentualTitulo   numero `json:"percentualTitulo"`
}

type periodoForm struct {
	De            string `json:"de"`
	Ate           string `json:"ate"`
	OutroProcesso bool   `json:"outroProcesso"`
}

type remicaoForm struct {
	Tipo       string `json:"tipo"`
	Quantidade numero `json:"quantidade"`
	Data       string `json:"data"`
}

type faltaForm struct {
	Data         string `json:"data"`
	PerdaRemicao string `json:"perdaRemicao"`
	DiasPerdidos numero `json:"diasPerdidos"`
}

type fugaForm struct {
	Evasao    string `json:"evasao"`
	Recaptura string `json:"recaptura"`
}

type progressaoForm struct {
	Data string `json:"data"`
}

// formulario é o formulário cru, com as chaves do catálogo.
type formulario struct {
	NumeroProcesso         string           `json:"numeroProcesso"`
	Vara                   string           `json:"vara"`
	Autor                  string           `json:"autor"`
	Reu                    string           `json:"reu"`
	Condenacoes            []condenacaoForm `json:"condenacoes"`
	DataInicio             string           `json:"dataInicio"`
	RegimeInicial          string           `json:"regimeInicial"`
	Detracoes              []periodoForm    `json:"detracoes"`
	Remicoes               []remicaoForm    `json:"remicoes"`
	ConcluiuEnsino         bool             `json:"concluiuEnsino"`
	FaltasGraves           []faltaForm      `json:"faltasGraves"`
	Fugas                  []fugaForm       `json:"fugas"`
	Progressoes            []progressaoForm `json:"progressoes"`
	Antecedentes           string           `json:"antecedentes"`
	FracaoMausAntecedentes string           `json:"fracaoMausAntecedentes"`
	ProgressaoEspecial     bool             `json:"progressaoEspecial"`
	ModoDeContagem         string           `json:"modoDeContagem"`
	BaseProgressoes        string           `json:"baseProgressoes"`
	Observacoes            string           `json:"observacoes"`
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
			return f, erro(caminho(te.Field), "tipo de valor inválido")
		}
		return f, erro("formulario", "JSON inválido")
	}
	return f, nil
}

// caminho troca o "condenacoes.0.hediondo" do encoding/json pelo "condenacoes[0].hediondo" do ErroDeCampo.
func caminho(campo string) string {
	var b strings.Builder
	for i, parte := range strings.Split(campo, ".") {
		if _, err := strconv.Atoi(parte); err == nil {
			b.WriteString("[" + parte + "]")
			continue
		}
		if i > 0 {
			b.WriteString(".")
		}
		b.WriteString(parte)
	}
	return b.String()
}

// inteiro lê um inteiro não negativo; vazio é 0.
func inteiro(campo string, n numero) (int, error) {
	if n == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(string(n))
	if err != nil || v < 0 {
		return 0, erro(campo, "número inteiro não negativo")
	}
	return v, nil
}

// percentual lê o percentual fixado (0 a 100); vazio é nil.
func percentual(campo string, n numero) (*big.Rat, error) {
	if n == "" {
		return nil, nil
	}
	r, ok := new(big.Rat).SetString(strings.ReplaceAll(string(n), ",", "."))
	if !ok || r.Sign() <= 0 || r.Cmp(big.NewRat(100, 1)) > 0 {
		return nil, erro(campo, "percentual entre 0 e 100")
	}
	return r, nil
}

// data lê AAAA-MM-DD; obrigatória vazia é erro; vazia opcional é zero.
func data(campo, s string, obrigatoria bool) (time.Time, error) {
	if s == "" {
		if obrigatoria {
			return time.Time{}, erro(campo, "obrigatório")
		}
		return time.Time{}, nil
	}
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, erro(campo, "data inválida (AAAA-MM-DD)")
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

func erro(campo, motivo string) error { return &motor.ErroDeCampo{Campo: campo, Motivo: motivo} }

func formatar(d time.Time) string { return d.Format(time.DateOnly) }
