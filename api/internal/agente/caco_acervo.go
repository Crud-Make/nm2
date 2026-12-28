package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// CacoVincularAcervo liga (ou solta) a fonte do acervo na pasta pelo Caco e registra a ação em caco_acoes, na mesma
// transação, para aparecer em Novidades. O Desfazer de "vincular_acervo" solta a fonte; o de desvincular não volta.
func CacoVincularAcervo(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, cliente, fonte, processo pgtype.UUID, desvincular bool) error {
	tenant := quem.TenantID
	tipo, resumo := "vincular_acervo", "Vinculou arquivo do acervo à pasta"
	var err error
	if desvincular {
		tipo, resumo = "desvincular_acervo", "Desvinculou arquivo do acervo da pasta"
		err = controladoria.DesvincularFonte(ctx, tx, tenant, cliente, fonte, controladoria.Autor{Caco: true})
	} else {
		err = controladoria.VincularFonte(ctx, tx, quem, cliente, fonte, processo, controladoria.Autor{Caco: true})
	}
	if err != nil {
		return err
	}
	q := db.New(tx)
	var criado pgtype.UUID
	if !desvincular {
		criado = fonte
	}
	id, err := q.InserirCacoAcaoFeita(ctx, db.InserirCacoAcaoFeitaParams{TenantID: tenant, Tipo: tipo, Alvo: "acervo", Resumo: resumo, CriadoID: criado})
	if err != nil {
		return fmt.Errorf("registrar vinculo do caco: %w", err)
	}
	return q.GravarCacoCriado(ctx, db.GravarCacoCriadoParams{TenantID: tenant, ID: id, CriadoID: criado, ClienteID: cliente})
}
