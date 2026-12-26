package trabalhista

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

// valorDoMes é uma linha de lista com competência e valor (histórico salarial, parcelas habituais, horas noturnas).
type valorDoMes struct {
	Competencia string `json:"competencia"`
	Descricao   string `json:"descricao"`
	Valor       numero `json:"valor"`
	Horas       numero `json:"horas"`
}

type feriasDoPeriodo struct {
	Inicio  string `json:"inicio"`
	Gozadas bool   `json:"gozadas"`
	Pagas   bool   `json:"pagas"`
	Faltas  numero `json:"faltas"`
}

type decimoPago struct {
	Ano   numero `json:"ano"`
	Valor numero `json:"valor"`
}

type pagoTRCT struct {
	Rubrica string `json:"rubrica"`
	Valor   numero `json:"valor"`
}

type horasDoMes struct {
	Competencia string `json:"competencia"`
	HE50        numero `json:"he50"`
	HE100       numero `json:"he100"`
	HENoturnas  numero `json:"heNoturnas"`
}

type feriado struct {
	Data      string `json:"data"`
	Descricao string `json:"descricao"`
}

// formulario é o formulário cru, com as chaves do catálogo.
type formulario struct {
	NumeroProcesso, Vara, Autor, Reu, DocumentoReu string
	DataAdmissao, DataDispensa, ModalidadeRescisao string
	AvisoPrevio, AvisoPedidoDemissao, Projecao484A string
	FimDoPrazo, DataAjuizamento, DataCitacao       string
	DataCalculo                                    string
	SalarioBase                                    numero
	HistoricoSalarial, ParcelasSalariais           []valorDoMes
	JornadaSemanal, Categoria                      string
	SimplesNacional                                bool
	Ferias                                         []feriasDoPeriodo
	DecimosPagos                                   []decimoPago
	FGTSDepositado                                 numero     `json:"fgtsDepositado"`
	TRCT                                           []pagoTRCT `json:"trct"`
	DataPagamentoRescisorias                       string
	PedidoHorasExtras                              bool
	FormaHorasExtras                               string
	HorasExtras                                    []horasDoMes
	JornadaEntrada, JornadaSaida                   string
	JornadaIntervalo, JornadaDiasPorSemana         numero
	PercentualHE50                                 numero `json:"percentualHE50"`
	PercentualHE100                                numero `json:"percentualHE100"`
	Divisor                                        numero
	ReflexoDSR                                     string `json:"reflexoDSR"`
	FeriadosMunicipais                             []feriado
	PedidoIntervalo                                bool
	IntervaloMinutos                               numero
	PedidoAdicionalNoturno                         bool
	Noturno                                        string
	HorasNoturnas                                  []valorDoMes
	PedidoInsalubridade                            bool
	GrauInsalubridade, BaseInsalubridade           string
	InicioInsalubridade, FimInsalubridade          string
	PedidoPericulosidade                           bool
	InicioPericulosidade, FimPericulosidade        string
	BaseMulta477                                   string
	MediaVariaveis                                 numero
	PedidoMulta467                                 bool
	Multa467Inclui40                               string
	PedidoDiferencasFGTS                           bool `json:"pedidoDiferencasFGTS"`
	PedidoDanoMoral                                bool
	ValorDanoMoral                                 numero
	DataArbitramento                               string
	Regime, PrePosLei, CorrecaoTitulo, JurosTitulo string
	JurosMensal                                    numero
	PrescricaoQuinquenal, DeduzirINSS              *bool
	PrescricaoBienal, InssPatronal, IRRF, ProRata  string
	Dependentes, HonorariosContratuais             numero
	HonorariosPercentual                           numero
	Observacoes                                    string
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
			return f, erro(chaveDoCampo(te.Field), "tipo de valor inválido")
		}
		return f, erro("formulario", "JSON inválido")
	}
	return f, nil
}

// chaveDoCampo devolve a chave do catálogo: o decodificador dá o nome do campo Go quando não há tag.
func chaveDoCampo(campo string) string {
	partes := strings.Split(campo, ".")
	for i, p := range partes {
		if p != "" {
			partes[i] = strings.ToLower(p[:1]) + p[1:]
		}
	}
	return strings.Join(partes, ".")
}

// opcao devolve o valor escolhido ou o padrão; valor fora da lista é erro do campo.
func opcao(campo, valor, padrao string, validos []motor.Opcao) (string, error) {
	if valor == "" {
		return padrao, nil
	}
	for _, v := range validos {
		if v.Valor == valor {
			return valor, nil
		}
	}
	return "", erro(campo, "opção inválida: "+valor)
}

// rat lê o número exato; vazio é nil.
func (n numero) rat() (*big.Rat, bool) {
	if n == "" {
		return nil, true
	}
	return new(big.Rat).SetString(strings.ReplaceAll(string(n), ",", "."))
}

// erro monta o ErroDeCampo.
func erro(campo, motivo string) error { return &motor.ErroDeCampo{Campo: campo, Motivo: motivo} }
