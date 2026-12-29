package caco

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/caco/internal/db"
)

// Banco é o pool ou a transação em que o caso de uso roda.
type Banco = db.DBTX

// DocumentosPendentes devolve os documentos do último dia por ler, com o texto que texto tira da mídia. Cliente travado
// fica aguardando; ao autorizar, a janela conta da autorização. O importado que não veio de conversa (tarefa ou Doc do
// ClickUp) só vai ao modelo se já está na memória do cliente, que é a autorização do indexarNoCaco (spec 100, item 7).
func DocumentosPendentes(b Banco, texto func(ctx context.Context, tenant, midia pgtype.UUID) (string, error)) func(context.Context) ([]Documento, error) {
	return func(ctx context.Context) ([]Documento, error) {
		linhas, err := db.New(b).DocumentosPendentes(ctx)
		if err != nil {
			return nil, fmt.Errorf("documentos do caco: %w", err)
		}
		var ds []Documento
		for _, l := range linhas {
			if !l.ResponsavelID.Valid {
				// sem advogado nem admin ativo não há a quem avisar no chat; fica no log
				slog.WarnContext(ctx, "caco: documento sem responsável", "tenant_id", l.TenantID.String())
				continue
			}
			d := Documento{Alvo: Alvo{Tenant: l.TenantID, Responsavel: l.ResponsavelID}, Cliente: l.ClienteID, Processo: l.ProcessoID,
				Hash: l.HashArquivo.String, Nome: l.Nome}
			if d.Texto, err = texto(ctx, l.TenantID, l.MidiaID); err != nil {
				// sem texto: o worker marca como lido e avisa o responsável no chat
				slog.WarnContext(ctx, "caco: texto do documento", "tenant_id", l.TenantID.String(), "erro", err)
				d.Texto = ""
			}
			ds = append(ds, d)
		}
		return ds, nil
	}
}
