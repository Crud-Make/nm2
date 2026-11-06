package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// aplicarPropostas troca os trechos em ordem na versão atual e grava uma versão só, como o salvar; as aceitas são
// decididas antes de a versão subir (o banco confere a versão base). Depois, as pendentes que sobraram passam para a
// nova se o trecho delas continua lá; as outras, e a que não achou mais o trecho, vencem. Devolve quantas foram aceitas
// e a versão atual.
func aplicarPropostas(ctx context.Context, tx pgx.Tx, quem Quem, mi db.Minuta, alts []db.AlteracoesMinutum) (int, int32, error) {
	q := db.New(tx)
	doc, err := lerVersaoAtual(ctx, q, mi)
	if err != nil {
		return 0, 0, err
	}
	blocos := blocosDeTexto(doc)
	var aceitas []db.AlteracoesMinutum
	for _, a := range alts {
		if a.Paragrafo >= 1 && int(a.Paragrafo) <= len(blocos) && trocarNoBloco(blocos[a.Paragrafo-1], a.Antes, a.Depois) {
			aceitas = append(aceitas, a)
		}
	}
	if len(aceitas) == 0 {
		return 0, mi.VersaoAtual, nil
	}
	if err := decidirVarias(ctx, q, quem, aceitas, AlteracaoAceita); err != nil {
		return 0, 0, err
	}
	numero, err := gravarVersaoAlterada(ctx, q, quem, mi, doc)
	if err != nil {
		return 0, 0, err
	}
	for _, a := range aceitas {
		dados := daMinuta(mi.ID, mi.ContatoID).ComID("alteracaoId", a.ID)
		if err := publicar(ctx, tx, mi.TenantID, EventoAlteracaoAceita, a.ID.String(), dados); err != nil {
			return 0, 0, err
		}
	}
	return len(aceitas), numero, rebasear(ctx, q, mi, blocos, numero)
}

func gravarVersaoAlterada(ctx context.Context, q *db.Queries, quem Quem, mi db.Minuta, doc *No) (int32, error) {
	conteudo, err := json.Marshal(doc)
	if err != nil {
		return 0, fmt.Errorf("codificar documento: %w", err)
	}
	numero, err := q.AvancarVersao(ctx, db.AvancarVersaoParams{TenantID: mi.TenantID, ID: mi.ID, VersaoBase: mi.VersaoAtual})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrVersaoVelha
	}
	if err != nil {
		return 0, fmt.Errorf("avançar versão: %w", err)
	}
	if _, err := q.InserirVersao(ctx, db.InserirVersaoParams{
		TenantID: mi.TenantID, MinutaID: mi.ID, Numero: numero, Conteudo: conteudo, CriadaPor: quem.UsuarioID,
	}); err != nil {
		return 0, fmt.Errorf("gravar versão: %w", err)
	}
	return numero, nil
}

// rebasear leva as pendentes que sobraram da versão base para a nova; a que teve o trecho mudado vence.
func rebasear(ctx context.Context, q *db.Queries, mi db.Minuta, blocos []*No, numero int32) error {
	resto, err := q.ListarPendentesDaVersao(ctx, db.ListarPendentesDaVersaoParams{TenantID: mi.TenantID, MinutaID: mi.ID, VersaoBase: mi.VersaoAtual})
	if err != nil {
		return fmt.Errorf("listar pendentes: %w", err)
	}
	for _, a := range resto {
		if !alteracaoValida(blocos, alteracaoProposta{Paragrafo: int(a.Paragrafo), Antes: a.Antes, Depois: a.Depois}) {
			continue
		}
		if _, err := q.RebasearAlteracao(ctx, db.RebasearAlteracaoParams{TenantID: mi.TenantID, ID: a.ID, VersaoBase: numero}); err != nil {
			return fmt.Errorf("rebasear alteração: %w", err)
		}
	}
	return vencerAntigas(ctx, q, mi.TenantID, mi.ID, numero)
}

// vencerAntigas vence as pendentes de versão anterior à atual.
func vencerAntigas(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, versaoAtual int32) error {
	if _, err := q.VencerAlteracoesAntigas(ctx, db.VencerAlteracoesAntigasParams{TenantID: tenant, MinutaID: minutaID, VersaoAtual: versaoAtual}); err != nil {
		return fmt.Errorf("vencer alterações: %w", err)
	}
	return nil
}

// decidirVarias aceita ou recusa as alterações travadas na transação.
func decidirVarias(ctx context.Context, q *db.Queries, quem Quem, alts []db.AlteracoesMinutum, estado string) error {
	for _, a := range alts {
		if _, err := q.DecidirAlteracao(ctx, db.DecidirAlteracaoParams{TenantID: a.TenantID, ID: a.ID, Estado: estado, DecididaPor: quem.UsuarioID}); err != nil {
			return fmt.Errorf("decidir alteração: %w", err)
		}
	}
	return nil
}
