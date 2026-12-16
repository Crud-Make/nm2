package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
)

// CacoEditar corrige o campo pelo Caco (spec 085) e registra a ação em caco_acoes, tudo na mesma transação:
// edição vira "editar_campo" (Desfazer volta o valor antigo); divergência vira "registrar_pendencia".
func CacoEditar(ctx context.Context, tx pgx.Tx, tenant, cliente pgtype.UUID, cnj, campo, novo string, fonteCerta bool) (controladoria.Edicao, error) {
	e, err := controladoria.CacoEditarCampo(ctx, tx, tenant, cliente, cnj, campo, novo, fonteCerta)
	if err != nil {
		return e, err
	}
	tipo, criado, resumo := "editar_campo", e.Historico, "Corrigiu "+campo
	if e.Pendencia.Valid {
		tipo, criado, resumo = "registrar_pendencia", e.Pendencia, "Divergência em "+campo+" para conferir"
	}
	if !criado.Valid {
		return e, nil // já estava igual
	}
	if cnj != "" {
		resumo += " do processo " + cnj
	}
	var rodada pgtype.UUID
	_ = rodada.Scan(criado.String()) // a edição pelo chat não tem rodada; usa o próprio id
	q := db.New(tx)
	a, err := q.InserirCacoAcao(ctx, db.InserirCacoAcaoParams{TenantID: tenant, RodadaID: rodada, Tipo: tipo,
		Alvo: campo, Chave: tipo + ":" + criado.String(), Resumo: resumo})
	if err != nil {
		return e, fmt.Errorf("registrar edicao do caco: %w", err)
	}
	return e, q.GravarCacoCriado(ctx, db.GravarCacoCriadoParams{TenantID: tenant, ID: a.ID, CriadoID: criado, ClienteID: cliente})
}
