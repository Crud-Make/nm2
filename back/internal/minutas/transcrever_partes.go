package minutas

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/transcricao"
)

// transcreverPartes manda parte por parte e guarda o progresso a cada uma: a nova tentativa retoma da parte seguinte
// sem pagar de novo as já feitas; o teto é consultado antes de cada parte, para parar de gastar quando estoura.
func (w *Transcrevedor) transcreverPartes(ctx context.Context, q *db.Queries, arq db.ArquivoMinuta, caminho string) (extracao, error) {
	pasta, err := os.MkdirTemp("", "nm-minuta-midia-")
	if err != nil {
		return extracao{}, fmt.Errorf("pasta temporária: %w", err)
	}
	defer os.RemoveAll(pasta) //nolint:errcheck // limpeza do temporário
	partes, err := partir(ctx, caminho, pasta)
	if err != nil {
		return extracao{}, err
	}
	texto := arq.Texto
	for i := int(arq.PartesTranscritas); i < len(partes); i++ {
		if w.teto.Estourado(ctx, arq.TenantID) {
			return ilegivelPor(motivoTeto), nil
		}
		trecho, err := w.transcreverParte(ctx, arq.TenantID, partes[i])
		if errors.Is(err, transcricao.ErrSemChave) {
			return ilegivelPor(motivoSemChave), nil
		}
		if err != nil {
			return extracao{}, err
		}
		texto = juntarTrecho(texto, trecho)
		if err := gravarParte(ctx, q, arq, texto, i+1); err != nil {
			return extracao{}, err
		}
	}
	if texto == "" {
		return ilegivelPor(motivoSemFala), nil
	}
	return extracao{estado: arqPronto, texto: texto}, nil
}

func juntarTrecho(texto, trecho string) string {
	if trecho == "" || texto == "" {
		return texto + trecho
	}
	return texto + "\n\n" + trecho
}

// gravarParte guarda o texto acumulado e quantas partes já foram; sem linha, o documento já terminou.
func gravarParte(ctx context.Context, q *db.Queries, arq db.ArquivoMinuta, texto string, partes int) error {
	_, err := q.GravarParteTranscrita(ctx, db.GravarParteTranscritaParams{
		Texto: texto, PartesTranscritas: int32(partes), TenantID: arq.TenantID, ID: arq.ID, //nolint:gosec // até 12 partes
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("gravar parte transcrita: %w", err)
	}
	return nil
}

func (w *Transcrevedor) transcreverParte(ctx context.Context, tenant pgtype.UUID, parte string) (string, error) {
	audio, err := lerParte(parte)
	if err != nil {
		return "", err
	}
	ctxParte, cancelar := context.WithTimeout(ctx, transcricao.PrazoChamada)
	defer cancelar()
	r, err := w.t.Transcrever(ctxParte, filepath.Base(parte), audio)
	if err != nil {
		return "", fmt.Errorf("transcrever parte: %w", err)
	}
	w.teto.Somar(ctx, tenant, r.CustoCentavos)
	return strings.TrimSpace(r.Texto), nil
}
