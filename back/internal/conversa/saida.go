package conversa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
)

// RegistrarSaida grava a mensagem enviada pela conta, inclusive fora do sistema; não conta como não lida.
func RegistrarSaida(ctx context.Context, tx pgx.Tx, m Mensagem) error {
	q := db.New(tx)
	conversaID, mensagemID, err := inserir(ctx, q, m, "saida", string(Enviada))
	if err != nil || !mensagemID.Valid {
		return err
	}
	err = q.AtualizarPorEnviada(ctx, db.AtualizarPorEnviadaParams{
		EnviadaEm: pgtype.Timestamptz{Time: m.EnviadaEm, Valid: true}, Previa: m.Previa,
		TenantID: m.TenantID, ID: conversaID,
	})
	if err != nil {
		return fmt.Errorf("atualizar conversa: %w", err)
	}
	return avisar(ctx, q, m.ref(), AvisoMensagemNova)
}

// Ref aponta uma mensagem pelo id que o canal deu a ela.
type Ref struct {
	TenantID  pgtype.UUID
	Canal     string
	IDExterno string
}

// MarcarLidasAte marca como lidas as mensagens de saída da conversa até a mensagem apontada.
func MarcarLidasAte(ctx context.Context, tx pgx.Tx, r Ref) error {
	q := db.New(tx)
	mudadas, err := q.MarcarLidasAte(ctx, db.MarcarLidasAteParams{TenantID: r.TenantID, Canal: r.Canal, IDExterno: r.IDExterno})
	if err != nil {
		return fmt.Errorf("marcar lidas: %w", err)
	}
	return avisarSeMudou(ctx, q, r, mudadas)
}

// ApagarConteudo atende ao cliente que apagou a mensagem: fica o registro, some o conteúdo.
func ApagarConteudo(ctx context.Context, tx pgx.Tx, r Ref) error {
	q := db.New(tx)
	mudadas, err := q.ApagarConteudo(ctx, db.ApagarConteudoParams{TenantID: r.TenantID, Canal: r.Canal, IDExterno: r.IDExterno})
	if err != nil {
		return fmt.Errorf("apagar conteúdo: %w", err)
	}
	return avisarSeMudou(ctx, q, r, mudadas)
}

// Reagir guarda a reação do cliente; emoji vazio remove a reação.
func Reagir(ctx context.Context, tx pgx.Tx, r Ref, emoji string) error {
	q := db.New(tx)
	mudadas, err := q.Reagir(ctx, db.ReagirParams{
		TenantID: r.TenantID, Canal: r.Canal, IDExterno: r.IDExterno,
		Reacao: pgtype.Text{String: emoji, Valid: emoji != ""},
	})
	if err != nil {
		return fmt.Errorf("reagir: %w", err)
	}
	return avisarSeMudou(ctx, q, r, mudadas)
}
