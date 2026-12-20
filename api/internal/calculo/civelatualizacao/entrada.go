package civelatualizacao

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// numero aceita valor em texto ("1234.56" ou "1234,56") ou número JSON, sem passar por float.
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

// parcelaForm é uma linha da lista "parcelas".
type parcelaForm struct {
	Descricao        string `json:"descricao"`
	Valor            numero `json:"valor"`
	DataBase         string `json:"dataBase"`
	InicioCorrecao   string `json:"inicioCorrecao"`
	InicioJuros      string `json:"inicioJuros"`
	DataArbitramento string `json:"dataArbitramento"`
}

// lancamentoForm é uma linha de "pagamentos" ou "custas".
type lancamentoForm struct {
	Data  string `json:"data"`
	Valor numero `json:"valor"`
}

// formulario é o formulário cru, com as chaves do catálogo.
type formulario struct {
	NumeroProcesso       string           `json:"numeroProcesso"`
	Vara                 string           `json:"vara"`
	Autor                string           `json:"autor"`
	Reu                  string           `json:"reu"`
	Natureza             string           `json:"natureza"`
	DataCitacao          string           `json:"dataCitacao"`
	DataFinal            string           `json:"dataFinal"`
	Parcelas             []parcelaForm    `json:"parcelas"`
	Pagamentos           []lancamentoForm `json:"pagamentos"`
	Imputacao            string           `json:"imputacao"`
	Custas               []lancamentoForm `json:"custas"`
	HonorariosPercentual numero           `json:"honorariosPercentual"`
	HonorariosBase       string           `json:"honorariosBase"`
	ValorDaCausa         numero           `json:"valorDaCausa"`
	DataValorDaCausa     string           `json:"dataValorDaCausa"`
	Multa523             bool             `json:"multa523"`
	DataIntimacao        string           `json:"dataIntimacao"`
	Base523              string           `json:"base523"`
	Regime               string           `json:"regime"`
	CorrecaoAntes        string           `json:"correcaoAntes"`
	CorrecaoTitulo       string           `json:"correcaoTitulo"`
	JurosTitulo          string           `json:"jurosTitulo"`
	JurosMensal          numero           `json:"jurosMensal"`
	Observacoes          string           `json:"observacoes"`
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

// valorEm lê o número exato; vazio volta nil sem erro, e quem chama decide se é obrigatório.
func valorEm(campo string, n numero) (*big.Rat, error) {
	if n == "" {
		return nil, nil
	}
	r, ok := new(big.Rat).SetString(strings.ReplaceAll(string(n), ",", "."))
	if !ok {
		return nil, erro(campo, "número inválido: "+string(n))
	}
	return r, nil
}

// positivo lê um valor obrigatório maior que zero.
func positivo(campo string, n numero) (*big.Rat, error) {
	r, err := valorEm(campo, n)
	switch {
	case err != nil:
		return nil, err
	case r == nil:
		return nil, erro(campo, "obrigatório")
	case r.Sign() <= 0:
		return nil, erro(campo, "precisa ser maior que zero")
	}
	return r, nil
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
