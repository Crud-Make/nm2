// Package listas guarda as listas da plataforma por tenant (áreas do direito, tipos de audiência, motivos de
// perda, tipos de documento): o admin renomeia, liga/desliga, reordena e acrescenta opções (NM ONE, ListasDaPlataforma).
package listas

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// Erros que viram 404, 400 e 409.
var (
	ErrNaoEncontrado = errors.New("listas: não encontrado")
	ErrInvalido      = errors.New("listas: pedido inválido")
	ErrDuplicada     = errors.New("listas: opção já existe")
)

// Banco é o pool ou a transação (o mesmo DBTX do sqlc), para outro módulo validar contra a lista.
type Banco interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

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
// (áreas da 0069, tipos da 0071, motivos de perda da 061).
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
		{"preco", "Preço"}, {"outro_escritorio", "Escolheu outro escritório"}, {"sem_dinheiro", "Sem dinheiro agora"},
		{"momento", "Momento errado"}, {"parou_de_responder", "Parou de responder"}, {"nao_atendemos", "Não atendemos esse caso"},
		{"desistiu", "Desistiu"}, {"sem_direito", "Não tinha direito"}, {"prazo_perdido", "Prazo já perdido"}, {"outro", "Outro"},
	},
	"tipo_documento": { // nomes prontos dos anexos da pasta (spec 070, cenário 5)
		{"identidade", "Identidade (RG/CNH)"}, {"cpf", "CPF"}, {"comprovante_endereco", "Comprovante de endereço"},
		{"documento_medico", "Documento médico"}, {"documento_rural", "Documento rural"},
		{"documento_comprobatorio", "Documento comprobatório"}, {"prints", "Prints"}, {"procuracao", "Procuração"},
		{"contrato", "Contrato"}, {"outro", "Outro"},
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
