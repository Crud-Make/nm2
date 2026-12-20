// Package civel faz a correção e os juros das dívidas civis (Lei 14.905/2024, Tema 1.368), usados pelo cível e pelos alimentos.
package civel

import (
	"context"
	"errors"
	"math/big"
	"time"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
)

// Regimes de correção e juros (spec 094, regra geral 3).
const (
	RegimeLegal  = "legal"  // SELIC até 29/08/2024; depois IPCA + taxa legal (padrão)
	RegimeTitulo = "titulo" // o índice e os juros fixados no título valem no período todo
)

// Criterios diz como corrigir e com que juros.
type Criterios struct {
	Regime         string
	CorrecaoAntes  string   // índice antes do termo inicial dos juros, até 29/08/2024 (inpc, ipca, ipcae)
	CorrecaoTitulo string   // com RegimeTitulo: inpc, ipca, ipcae, tr ou nenhuma
	JurosTitulo    string   // com RegimeTitulo: selic, legal, um_por_cento ou mensal
	JurosMensal    *big.Rat // % ao mês quando JurosTitulo = mensal
}

// Saldo é um valor a atualizar, com os termos iniciais da correção e dos juros.
type Saldo struct {
	Descricao      string
	Valor          *big.Rat
	InicioCorrecao time.Time
	InicioJuros    time.Time
}

// Atualizado é o saldo levado até uma data: Corrigido + Juros = Total, juros simples sobre o corrigido.
type Atualizado struct {
	Saldo           Saldo
	Ate             time.Time
	Fator           *big.Rat
	Corrigido       *big.Rat
	JurosPercentual *big.Rat
	Juros           *big.Rat
	Total           *big.Rat
	Criterios       []motor.Criterio
}

// Tabela guarda as séries do período, lidas uma vez; Atualizar não faz I/O.
type Tabela struct {
	criterios Criterios
}

var errEmConstrucao = errors.New("civel: atualização em construção")

// Carregar lê do Leitor as séries de de até ate que os Criterios pedem; falta de mês volta *motor.ErroDeIndices.
func Carregar(ctx context.Context, l motor.Leitor, de, ate time.Time, c Criterios) (*Tabela, error) {
	return nil, errEmConstrucao
}

// Atualizar leva o saldo até a data ate (correção mês cheio, juros pro rata nos meses parciais).
func (t *Tabela) Atualizar(s Saldo, ate time.Time) (Atualizado, error) {
	return Atualizado{}, errEmConstrucao
}

// Indices devolve os índices usados, para a aba Índices da planilha.
func (t *Tabela) Indices() []motor.Indice { return nil }
