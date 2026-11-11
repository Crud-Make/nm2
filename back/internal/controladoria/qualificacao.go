package controladoria

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
)

// ErrNaoEncontrado é a pasta inexistente, arquivada ou de outro escritório.
var ErrNaoEncontrado = errors.New("pasta não encontrada")

// Qualificacao é o que a peça da Produção Jurídica usa da pasta (spec 034, cenário 5); nunca vai para log.
type Qualificacao struct {
	Nome, CpfCnpj, Rg, EstadoCivil, Profissao, Endereco, Cep, Telefone, Email string
	AdvogadoID                                                                pgtype.UUID
}

// LerQualificacao lê a pasta com o tenant da sessão; de outro tenant, ErrNaoEncontrado.
func LerQualificacao(ctx context.Context, b Banco, tenantID, id pgtype.UUID) (Qualificacao, error) {
	c, err := db.New(b).BuscarCliente(ctx, db.BuscarClienteParams{TenantID: tenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Qualificacao{}, ErrNaoEncontrado
	}
	if err != nil {
		return Qualificacao{}, fmt.Errorf("ler qualificação: %w", err)
	}
	return Qualificacao{
		Nome: c.Nome, CpfCnpj: c.CpfCnpj.String, Rg: c.Rg.String, EstadoCivil: c.EstadoCivil.String,
		Profissao: c.Profissao.String, Endereco: c.Endereco.String, Cep: c.Cep.String,
		Telefone: c.Telefone.String, Email: c.Email.String, AdvogadoID: c.AdvogadoID,
	}, nil
}
