package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	agctl "github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// portaControladoria liga o agente da controladoria (spec 077) às funções exportadas do módulo, com autor Caco.
// arq pode ser nil quando o agente não recebe documento (pergunta em texto).
type portaControladoria struct {
	pool *pgxpool.Pool
	arq  controladoria.Arquivos
}

var caco = controladoria.Autor{Caco: true}

func (p portaControladoria) BuscarPasta(ctx context.Context, tenant pgtype.UUID, termo string) ([]agctl.Pasta, error) {
	ps, err := controladoria.BuscarPasta(ctx, p.pool, tenant, termo)
	r := make([]agctl.Pasta, 0, len(ps))
	for _, x := range ps {
		r = append(r, agctl.Pasta{ID: x.ID, Nome: x.Nome, CPF: x.CPF})
	}
	return r, err
}

func (p portaControladoria) CriarPasta(ctx context.Context, quem sessao.Identidade, nome, cpf string) (pgtype.UUID, error) {
	return controladoria.CriarPasta(ctx, p.pool, quem.TenantID, caco, nome, cpf)
}

func (p portaControladoria) GuardarDocumento(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, cnj, nome string, dados []byte) error {
	processo, err := controladoria.ProcessoDoCliente(ctx, p.pool, quem.TenantID, cliente, cnj)
	if err != nil {
		return err
	}
	_, err = controladoria.GuardarDocumento(ctx, p.pool, p.arq, quem.TenantID, cliente, processo, caco, nome, dados, "agente")
	return err
}

func (p portaControladoria) RegistrarPendencia(ctx context.Context, quem sessao.Identidade, cliente pgtype.UUID, tipo, texto string) error {
	_, err := controladoria.RegistrarPendencia(ctx, p.pool, quem.TenantID, cliente, caco, tipo, texto)
	return err
}
