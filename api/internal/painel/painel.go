// Package painel é o Meu Painel (specs 049 e 068): junta os números que cada módulo dono calcula e, nas próprias
// queries, só lê (nunca escreve) as tabelas de metas, comprovantes, parcelas, recebimentos e os detalhes das tarefas.
package painel

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/funil"
)

// Banco é o pool que os módulos donos recebem.
type Banco = *pgxpool.Pool

// Nomes devolve o nome de cada usuário do tenant (módulo usuario).
type Nomes func(ctx context.Context, tenant pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// Empresarial é o schema PainelEmpresarial do contrato.
type Empresarial struct {
	Periodo          string           `json:"periodo"`
	Inicio           string           `json:"inicio"`
	Fim              string           `json:"fim"`
	Hoje             string           `json:"hoje"`
	Saudacao         Saudacao         `json:"saudacao"`
	Entrou           Entrou           `json:"entrou"`
	Comprovantes     Comprovantes     `json:"comprovantes"`
	ContatosNovos    ContatosNovos    `json:"contatosNovos"`
	EmAtraso         EmAtraso         `json:"emAtraso"`
	Curva            Curva            `json:"curva"`
	Funil            Funil            `json:"funil"`
	AConferir        []AConferir      `json:"aConferir"`
	ProximosSeteDias []DiaAReceber    `json:"proximosSeteDias"`
	ProximasParcelas []ProximaParcela `json:"proximasParcelas"`
}

// ProximaParcela é uma das até 6 parcelas abertas de hoje a hoje + 7 (spec 068, cenário 13).
type ProximaParcela struct {
	ParcelaID  string `json:"parcelaId"`
	Cliente    string `json:"cliente"`
	Vencimento string `json:"vencimento"`
	Centavos   int64  `json:"centavos"`
}

// Saudacao é o cumprimento pela hora de São Paulo, o primeiro nome e as frases do servidor (item 7).
type Saudacao struct {
	Cumprimento  string   `json:"cumprimento"`
	PrimeiroNome *string  `json:"primeiroNome"`
	Frases       []string `json:"frases"`
}

// Entrou é o cartão do recebido (item 1).
type Entrou struct {
	Centavos int64   `json:"centavos"`
	Variacao *int64  `json:"variacao"`
	Fio      []int64 `json:"fio"`
}

// Comprovantes é o cartão dos comprovantes do período, sem os descartados, com variação e fio (spec 068, cenários 9 e 10).
type Comprovantes struct {
	Total        int64   `json:"total"`
	Conferidos   int64   `json:"conferidos"`
	SomaCentavos int64   `json:"somaCentavos"`
	Variacao     *int64  `json:"variacao"`
	Fio          []int64 `json:"fio"`
}

// ContatosNovos é o cartão dos contatos do período, do mês e da fila de triagem (item 1).
type ContatosNovos struct {
	Periodo    int64   `json:"periodo"`
	Mes        int64   `json:"mes"`
	SemTriagem int64   `json:"semTriagem"`
	Variacao   *int64  `json:"variacao"`
	Fio        []int64 `json:"fio"`
}

// EmAtraso é o cartão das parcelas vencidas, sem variação (item 1).
type EmAtraso struct {
	Centavos int64 `json:"centavos"`
	Parcelas int64 `json:"parcelas"`
}

// Curva é o acumulado do período até a meta (item 3); sem meta, alvo e porcentagem vêm nulos.
type Curva struct {
	AlvoCentavos *int64       `json:"alvoCentavos"`
	PctMeta      *int64       `json:"pctMeta"`
	Dias         []DiaDaCurva `json:"dias"`
}

// DiaDaCurva é um dia da curva; acumulado nulo depois de hoje.
type DiaDaCurva struct {
	Data      string `json:"data"`
	Acumulado *int64 `json:"acumulado"`
	Anterior  int64  `json:"anterior"`
}

// Funil é a contagem por etapa e o total em andamento (item 4).
type Funil struct {
	EmAndamento int64                `json:"emAndamento"`
	Etapas      []funil.EtapaContada `json:"etapas"`
}

// AConferir é um comprovante com situação novo, esperando conferência (item 5; spec 068, cenário 10).
type AConferir struct {
	ID            string `json:"id"`
	Cliente       string `json:"cliente"`
	ValorCentavos int64  `json:"valorCentavos"`
	RecebidoEm    string `json:"recebidoEm"`
}

// DiaAReceber é um dia de hoje a hoje + 7 com parcela aberta (item 6).
type DiaAReceber struct {
	Data     string `json:"data"`
	Centavos int64  `json:"centavos"`
	Parcelas int64  `json:"parcelas"`
}
