// Package listas guarda as listas da plataforma por tenant (áreas do direito, tipos de audiência, motivos de
// perda): o admin renomeia, liga/desliga, reordena e acrescenta opções (NM ONE, ListasDaPlataforma).
package listas

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Erros que viram 404, 400 e 409.
var (
	ErrNaoEncontrado = errors.New("listas: não encontrado")
	ErrInvalido      = errors.New("listas: pedido inválido")
	ErrDuplicada     = errors.New("listas: opção já existe")
)

// Banco é o pool do Postgres.
type Banco = *pgxpool.Pool

// Opcao é o schema OpcaoDeLista.
type Opcao struct {
	ID      pgtype.UUID `json:"id"`
	Tipo    string      `json:"tipo"`
	Chave   string      `json:"chave"`
	Rotulo  string      `json:"rotulo"`
	Ordem   int32       `json:"ordem"`
	Ativa   bool        `json:"ativa"`
	Propria bool        `json:"propria"`
}

type padrao struct{ chave, rotulo string }

// padroes são as opções que cada tenant ganha na primeira leitura; as chaves batem com o que o código já usa
// (CHECK de clientes.area, enum TipoAudiencia do contrato) e os motivos de perda vêm do catálogo do NM ONE.
var padroes = map[string][]padrao{
	"area_direito": {
		{"civel", "Cível"}, {"criminal", "Criminal"}, {"trabalhista", "Trabalhista"},
		{"previdenciario", "Previdenciário"}, {"administrativo", "Administrativo"},
		{"consultoria_juridica", "Consultoria Jurídica"},
	},
	"tipo_audiencia": {
		{"conciliacao", "Conciliação"}, {"mediacao", "Mediação"}, {"instrucao_julgamento", "Instrução e Julgamento"},
		{"una", "Una"}, {"inicial", "Inicial"}, {"justificacao", "Justificação"}, {"custodia", "Custódia"},
		{"outras", "Outras"},
	},
	"motivo_perda": {
		{"preco", "Preço elevado"}, {"concorrente", "Escolheu concorrente"}, {"sem_orcamento", "Sem orçamento disponível"},
		{"timing", "Momento inadequado"}, {"sem_resposta", "Deixou de responder"}, {"nao_atende", "Não atendemos esse caso"},
		{"desistiu", "Desistiu"}, {"outro", "Outro"},
	},
}

const colunas = `id, tipo, chave, rotulo, ordem, ativa, propria`

func ler(r pgx.Row) (Opcao, error) {
	var o Opcao
	err := r.Scan(&o.ID, &o.Tipo, &o.Chave, &o.Rotulo, &o.Ordem, &o.Ativa, &o.Propria)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNaoEncontrado
	}
	return o, err
}

func rotuloValido(s string) bool { n := len([]rune(s)); return n >= 1 && n <= 80 }
