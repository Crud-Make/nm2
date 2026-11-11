package tarefa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloEspacoPadraoArquivar = "O espaço padrão não pode ser arquivado"

// NoArquivado é a resposta do arquivar e do desarquivar (arquivadoEm só no arquivar).
type NoArquivado struct {
	ID          string     `json:"id"`
	ArquivadoEm *time.Time `json:"arquivadoEm,omitempty"`
}

// ArquivarNo esconde (arquivar) ou devolve (desarquivar) o nó da árvore padrão (spec 055-A2, item 8); tudo por trás
// continua. Repetir dá o mesmo resultado. O espaço padrão não arquiva (422).
func ArquivarNo(ctx context.Context, b Transacional, quem sessao.Identidade, tipo string, id pgtype.UUID, arquivar bool) (NoArquivado, error) {
	var r NoArquivado
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		n, err := carregarNoA2(ctx, q, quem, tipo, id, false)
		if err != nil {
			return err
		}
		if arquivar && n.padrao {
			return regra422(tituloEspacoPadraoArquivar)
		}
		mudou, err := gravarArquivo(ctx, q, quem.TenantID, n, arquivar)
		if err != nil {
			return err
		}
		r.ID = n.id.String()
		if arquivar {
			if r.ArquivadoEm, err = arquivadoEm(ctx, q, quem, n); err != nil {
				return err
			}
		}
		if mudou == 0 {
			return nil
		}
		return avisarClickNM(ctx, q, quem.TenantID, n.espacoID, pgtype.UUID{})
	})
	return r, err
}

func gravarArquivo(ctx context.Context, q *db.Queries, tenant pgtype.UUID, n noA2, arquivar bool) (int64, error) {
	var mudou int64
	var err error
	switch n.tipo {
	case noEspaco:
		mudou, err = q.ArquivarEspaco(ctx, db.ArquivarEspacoParams{Arquivar: arquivar, TenantID: tenant, ID: n.id})
	case noPasta:
		mudou, err = q.ArquivarPasta(ctx, db.ArquivarPastaParams{Arquivar: arquivar, TenantID: tenant, ID: n.id})
	default:
		mudou, err = q.ArquivarLista(ctx, db.ArquivarListaParams{Arquivar: arquivar, TenantID: tenant, ID: n.id})
	}
	if err != nil {
		return 0, fmt.Errorf("arquivar %s: %w", n.tipo, err)
	}
	return mudou, nil
}

// arquivadoEm relê o instante gravado (o do primeiro arquivar, quando repetido).
func arquivadoEm(ctx context.Context, q *db.Queries, quem sessao.Identidade, n noA2) (*time.Time, error) {
	de, err := carregarNoA2(ctx, q, quem, n.tipo, n.id, false)
	if err != nil {
		return nil, err
	}
	return quandoOuNulo(de.arquivadoEm), nil
}
