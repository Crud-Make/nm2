package conversa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// TamanhoPaginaSemResposta é o LIMIT de ConversasSemResposta: página cheia quer dizer que pode haver mais.
const TamanhoPaginaSemResposta = 100

// SemResposta é a conversa parada, com o que as condições das automações olham (spec 018, item 5).
type SemResposta struct {
	ID, ContatoID    pgtype.UUID
	Canal, Origem    string
	Etiquetas        []string
	UltimaMensagemEm time.Time
	Ancora           time.Time // a última mensagem real: muda quando chega ou sai mensagem nova
}

// FiltroSemResposta pede as conversas cuja última mensagem real é de quem Direcao diz (do_cliente, da_equipe,
// qualquer), é anterior a Limite e veio depois de Desde; o cursor é a última conversa da página anterior (zero na primeira).
type FiltroSemResposta struct {
	Limite   time.Time
	Desde    time.Time
	Direcao  string
	CursorEm time.Time
	CursorID pgtype.UUID
}

// ConversasSemResposta devolve uma página de até 100 conversas paradas do tenant, pela ordem de ultima_mensagem_em.
func ConversasSemResposta(ctx context.Context, b Banco, tenantID pgtype.UUID, f FiltroSemResposta) ([]SemResposta, error) {
	linhas, err := db.New(b).ConversasSemResposta(ctx, db.ConversasSemRespostaParams{
		TenantID: tenantID, Limite: pgtype.Timestamptz{Time: f.Limite, Valid: true}, Direcao: f.Direcao,
		Desde:    pgtype.Timestamptz{Time: f.Desde, Valid: true},
		CursorEm: pgtype.Timestamptz{Time: f.CursorEm, Valid: true}, CursorID: pgtype.UUID{Bytes: f.CursorID.Bytes, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("conversas sem resposta: %w", err)
	}
	saida := make([]SemResposta, len(linhas))
	for i, l := range linhas {
		saida[i] = SemResposta{
			ID: l.ID, ContatoID: l.ContatoID, Canal: l.Canal, Origem: l.Origem.String, Etiquetas: l.Etiquetas,
			UltimaMensagemEm: l.UltimaMensagemEm.Time, Ancora: l.Ancora.Time,
		}
	}
	return saida, nil
}

// AncoraSemResposta é a hora da última mensagem real da conversa agora; zero se não há nenhuma.
func AncoraSemResposta(ctx context.Context, b Banco, tenantID, conversaID pgtype.UUID) (time.Time, error) {
	em, err := db.New(b).AncoraSemResposta(ctx, db.AncoraSemRespostaParams{TenantID: tenantID, ConversaID: conversaID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, fmt.Errorf("âncora do sem resposta: %w", err)
	}
	return em.Time, nil
}

// TextoDaMensagem lê o texto da mensagem na hora (as automações não guardam texto do cliente no job); sem texto é "".
func TextoDaMensagem(ctx context.Context, b Banco, tenantID, mensagemID pgtype.UUID) (string, error) {
	conteudo, err := db.New(b).ConteudoDaMensagem(ctx, db.ConteudoDaMensagemParams{TenantID: tenantID, ID: mensagemID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("texto da mensagem: %w", err)
	}
	return textoDe(conteudo), nil
}
