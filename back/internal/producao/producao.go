// Package producao é dono da Produção Jurídica (spec 034): modelos com {{marcadores}}, favoritos e documentos gerados.
package producao

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/processo"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// Nomes resolve o nome dos usuários do tenant (porta do módulo usuario).
type Nomes func(ctx context.Context, tenantID pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error)

// Erros de domínio; a rota traduz cada um num status só.
var (
	ErrNaoEncontrado             = errors.New("não encontrado")
	ErrClienteNaoEncontrado      = errors.New("cliente não encontrado")
	ErrProcessoNaoEncontrado     = errors.New("processo não encontrado")
	ErrMovimentacaoNaoEncontrada = errors.New("movimentação não encontrada")
	ErrAudienciaNaoEncontrada    = errors.New("audiência não encontrada")
	ErrSoAutorOuAdmin            = errors.New("só o autor ou um admin apaga o modelo")
	ErrVersaoVelha               = errors.New("o documento mudou")
	ErrProtocolarSemFinalizar    = errors.New("só peça finalizada é protocolada")
	ErrCursorInvalido            = errors.New("cursor inválido")
)

var tipos = map[string]bool{"peticao": true, "documento": true}

// Pessoa é o autor do modelo, o cliente do documento (schema Responsavel do contrato).
type Pessoa struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Modelo é o schema ModeloProducao do contrato.
type Modelo struct {
	ID            string    `json:"id"`
	Tipo          string    `json:"tipo"`
	Area          string    `json:"area,omitempty"`
	Categoria     string    `json:"categoria"`
	Nome          string    `json:"nome"`
	Descricao     string    `json:"descricao,omitempty"`
	PalavrasChave string    `json:"palavrasChave,omitempty"`
	Conteudo      string    `json:"conteudo"`
	Autor         *Pessoa   `json:"autor,omitempty"`
	Favorito      bool      `json:"favorito"`
	CriadoEm      time.Time `json:"criadoEm"`
	AtualizadoEm  time.Time `json:"atualizadoEm"`
}

// ProcessoDoDocumento é o processo ligado, com o número CNJ mascarado.
type ProcessoDoDocumento struct {
	ID     string `json:"id"`
	Numero string `json:"numero"`
}

// Documento é o schema DocumentoProducao do contrato.
type Documento struct {
	ID                 string               `json:"id"`
	ModeloID           string               `json:"modeloId,omitempty"`
	Tipo               string               `json:"tipo"`
	Nome               string               `json:"nome"`
	Conteudo           string               `json:"conteudo"`
	Status             string               `json:"status"`
	Versao             int32                `json:"versao"`
	Cliente            *Pessoa              `json:"cliente,omitempty"`
	Processo           *ProcessoDoDocumento `json:"processo,omitempty"`
	MovimentacaoID     string               `json:"movimentacaoId,omitempty"`
	AudienciaID        string               `json:"audienciaId,omitempty"`
	ProtocoladaEm      *time.Time           `json:"protocoladaEm,omitempty"`
	MarcadoresFaltando *int                 `json:"marcadoresFaltando,omitempty"`
	CriadoEm           time.Time            `json:"criadoEm"`
	AtualizadoEm       time.Time            `json:"atualizadoEm"`
}

// ligacoes monta cliente e processo do documento a partir das colunas do join.
func ligacoes(d *Documento, clienteID pgtype.UUID, clienteNome pgtype.Text, processoID pgtype.UUID, numero pgtype.Text) {
	if clienteID.Valid {
		d.Cliente = &Pessoa{ID: clienteID.String(), Nome: clienteNome.String}
	}
	if processoID.Valid {
		d.Processo = &ProcessoDoDocumento{ID: processoID.String(), Numero: processo.FormatarCNJ(numero.String)}
	}
}

func idOuVazio(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return u.String()
}

func textoOuNulo(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }
