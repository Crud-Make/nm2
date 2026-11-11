// Package calculo faz as contas do escritório (spec 035): prazo processual e atrasados previdenciários.
package calculo

import (
	"fmt"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/calendario"
)

// nomeDaForma é o rótulo de cada forma de comunicação (B1).
var nomeDaForma = map[string]string{
	"djen_disponibilizacao": "DJEN — informar a data da disponibilização",
	"djen_publicacao":       "DJEN — informar a data da publicação",
	"domicilio_consulta":    "Domicílio Judicial Eletrônico — consulta realizada",
	"domicilio_automatica":  "Domicílio Judicial Eletrônico — ciência automática",
	"correio":               "Correio (aviso de recebimento)",
	"oficial_justica":       "Oficial de Justiça (juntada do mandado)",
	"escrivao":              "Ato do escrivão / secretaria",
	"edital":                "Edital (fim do prazo do edital)",
	"carta_precatoria":      "Carta precatória / rogatória (juntada)",
	"termo_inicial_direto":  "Informar diretamente o termo inicial",
}

// fundamentoDoDobro é o artigo de cada benefício de prazo (B3); nenhum não dobra.
var fundamentoDoDobro = map[string]string{
	"nenhum":             "",
	"fazenda":            "Fazenda Pública — prazo em dobro (CPC art. 183)",
	"defensoria":         "Defensoria Pública — prazo em dobro (CPC art. 186)",
	"ministerio_publico": "Ministério Público — prazo em dobro (CPC art. 180)",
	"litisconsortes":     "Litisconsortes com procuradores diferentes (CPC art. 229)",
}

// EntradaPrazo é o pedido de cálculo de prazo; Data já sem hora.
type EntradaPrazo struct {
	Data               time.Time
	Forma              string
	Dias               int
	EmDiasUteis        bool
	Beneficio          string
	ProcessoEletronico bool
	Calendario         calendario.Opcoes
}

// Passo é uma linha do passo a passo, com o fundamento quando há.
type Passo struct {
	Rotulo     string `json:"rotulo"`
	Valor      string `json:"valor"`
	Fundamento string `json:"fundamento,omitempty"`
}

// DiaPulado é um dia sem expediente dentro do período contado.
type DiaPulado struct {
	Data string `json:"data"`
	Nome string `json:"nome"`
}

// ResultadoPrazo é o vencimento com o caminho até ele; datas em AAAA-MM-DD.
type ResultadoPrazo struct {
	TermoInicial       string      `json:"termoInicial"`
	PrimeiroDiaContado string      `json:"primeiroDiaContado"`
	Vencimento         string      `json:"vencimento"`
	DiasAplicados      int         `json:"diasAplicados"`
	Passos             []Passo     `json:"passos"`
	DiasPulados        []DiaPulado `json:"diasPulados"`
	Avisos             []string    `json:"avisos"`
}

// validarPrazo aplica as validações do prazo; o erro diz o campo (422).
func validarPrazo(e EntradaPrazo) error {
	if _, ok := nomeDaForma[e.Forma]; !ok {
		return &ErroDeCampo{Campo: "forma", Motivo: "forma de comunicação desconhecida"}
	}
	if _, ok := fundamentoDoDobro[e.Beneficio]; !ok {
		return &ErroDeCampo{Campo: "beneficio", Motivo: "benefício desconhecido"}
	}
	if e.Dias <= 0 || e.Dias > 3650 {
		return &ErroDeCampo{Campo: "dias", Motivo: "dias precisa ser de 1 a 3650"}
	}
	return nil
}

var diasDaSemana = [...]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}

// comSemana formata a data como na tela: 02/03/2026 (segunda-feira).
func comSemana(d time.Time) string {
	return fmt.Sprintf("%s (%s)", d.Format("02/01/2006"), diasDaSemana[d.Weekday()])
}

func iso(d time.Time) string { return d.Format(time.DateOnly) }
