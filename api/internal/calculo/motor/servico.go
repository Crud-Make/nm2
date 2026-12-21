package motor

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Erros do serviço de cálculos que o Caco e as rotas tratam.
var (
	// ErrNaoEncontrado é cálculo, processo ou cliente inexistente ou de outro escritório: 404 (decisão 001).
	ErrNaoEncontrado = errors.New("cálculo não encontrado")
	// ErrTipoDesconhecido é o tipo fora do catálogo.
	ErrTipoDesconhecido = errors.New("tipo de cálculo desconhecido")
	// ErrSemVinculo é anexar um cálculo sem processo nem cliente: 422.
	ErrSemVinculo = errors.New("cálculo sem processo nem cliente")
	// ErrPDFIndisponivel é o soffice fora: 503, baixe o Word.
	ErrPDFIndisponivel = errors.New("PDF indisponível agora; baixe o Word")
)

// Ajuste é o esquema AjusteDoCaco: o que o Caco mudou no formulário por causa das observações (cenário 9).
type Ajuste struct {
	Campo  string `json:"campo"`
	De     any    `json:"de,omitempty"`
	Para   any    `json:"para"`
	Trecho string `json:"trecho"`
}

// Pedido é o corpo de calcular (POST /v1/calculos).
type Pedido struct {
	Tipo          string
	Formulario    json.RawMessage
	Observacoes   *string
	AjustesDoCaco []Ajuste
	ProcessoID    pgtype.UUID
	ClienteID     pgtype.UUID
	RefazID       pgtype.UUID
	Origem        string // tela ou caco
}

// Arquivo é um arquivo já gerado de um cálculo.
type Arquivo struct {
	Formato        string      `json:"formato"`
	AnexoClienteID pgtype.UUID `json:"anexoClienteId"`
	GeradoEm       time.Time   `json:"geradoEm"`
}

// Calculo é o esquema Calculo: o cálculo gravado, imutável.
type Calculo struct {
	ID            pgtype.UUID     `json:"id"`
	Tipo          string          `json:"tipo"`
	VersaoRegras  string          `json:"versaoRegras"`
	ProcessoID    pgtype.UUID     `json:"processoId"`
	ClienteID     pgtype.UUID     `json:"clienteId"`
	Formulario    json.RawMessage `json:"formulario"`
	Observacoes   *string         `json:"observacoes"`
	AjustesDoCaco []Ajuste        `json:"ajustesDoCaco"`
	Resultado     Resultado       `json:"resultado"`
	Origem        string          `json:"origem"`
	CriadoEm      time.Time       `json:"criadoEm"`
	RefazID       pgtype.UUID     `json:"refazId"`
	Arquivos      []Arquivo       `json:"arquivos"`
}

// Filtro de listarCalculos; UUID inválido (Valid false) não filtra.
type Filtro struct {
	ProcessoID pgtype.UUID
	ClienteID  pgtype.UUID
	Limite     int
}

// Anexo é o arquivo guardado na pasta do cliente por anexarCalculoAoProcesso.
type Anexo struct {
	AnexoClienteID pgtype.UUID `json:"anexoClienteId"`
	Nome           string      `json:"nome"`
}
