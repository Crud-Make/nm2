package agente

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// DBTX aceita o pool ou a transação de quem chama.
type DBTX = db.DBTX

// Transacional é o pool ou a transação: o caso de uso que publica no barramento abre a dele.
type Transacional interface {
	db.DBTX
	eventos.Iniciador
}

// PapelCriado é o papel de todo agente que o escritório cria pela tela (spec 029).
const PapelCriado = "criado"

// ErrAgenteNaoExiste é o id que não é de agente criado do escritório, ou de um arquivado onde se escreve: vira 404.
var ErrAgenteNaoExiste = errors.New("agente não existe")

// Chave é o agente que o {papel} das rotas aponta: um papel do sistema ou um agente criado.
type Chave struct {
	ID        pgtype.UUID
	Papel     string
	Nome      string // só no criado
	Arquivado bool
}

// Criado diz se é agente criado pelo escritório, e não papel do sistema.
func (c Chave) Criado() bool { return c.Papel == PapelCriado }

// DaChave acha o agente pelo {papel}: o papel do sistema ou o uuid de um criado do tenant. Texto que não é
// nenhum dos dois é ErrPapelInvalido; uuid que não é criado do tenant, ErrAgenteNaoExiste. Não cria papel do sistema:
// quem precisa chama GarantirPapeis antes.
func DaChave(ctx context.Context, d DBTX, tenant pgtype.UUID, chave string) (Chave, error) {
	arg := db.AgentePorChaveParams{TenantID: tenant}
	if conferirPapel(chave) == nil {
		arg.Papel = chave
	} else if err := arg.ID.Scan(chave); err != nil {
		return Chave{}, ErrPapelInvalido
	}
	a, err := db.New(d).AgentePorChave(ctx, arg)
	if errors.Is(err, pgx.ErrNoRows) {
		if arg.ID.Valid {
			return Chave{}, ErrAgenteNaoExiste
		}
		return Chave{}, ErrPapelInvalido
	}
	if err != nil {
		return Chave{}, fmt.Errorf("achar agente pela chave: %w", err)
	}
	return Chave{ID: a.ID, Papel: a.Papel, Nome: a.Nome.String, Arquivado: a.ArquivadoEm.Valid}, nil
}

// chaveParaEscrever é a chave das rotas que mudam o agente: arquivado é como não existir (404).
func chaveParaEscrever(ctx context.Context, d DBTX, tenant pgtype.UUID, chave string) (Chave, error) {
	c, err := DaChave(ctx, d, tenant, chave)
	if err == nil && c.Arquivado {
		return Chave{}, ErrAgenteNaoExiste
	}
	return c, err
}
