package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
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
	lote := make([]eventos.Lancamento, 0, len(aceitas))
	for _, a := range aceitas {
		dados := daMinuta(mi.ID, mi.ContatoID).ComID("alteracaoId", a.ID)
		lote = append(lote, eventos.Lancamento{TenantID: mi.TenantID,
			Evento: eventos.Evento{Nome: EventoAlteracaoAceita, Chave: a.ID.String(), Dados: dados}})
	}
	if err := eventos.PublicarLote(ctx, tx, lote); err != nil {
		return 0, 0, fmt.Errorf("publicar %s: %w", EventoAlteracaoAceita, err)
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
	var ids []pgtype.UUID
	for _, a := range resto {
		if alteracaoValida(blocos, alteracaoProposta{Paragrafo: int(a.Paragrafo), Antes: a.Antes, Depois: a.Depois}) {
			ids = append(ids, a.ID)
		}
	}
	if len(ids) > 0 {
		if _, err := q.RebasearAlteracoes(ctx, db.RebasearAlteracoesParams{TenantID: mi.TenantID, Ids: ids, VersaoBase: numero}); err != nil {
			return fmt.Errorf("rebasear alterações: %w", err)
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

// decidirVarias aceita ou recusa numa ida as alterações (de uma minuta) travadas na transação; a que não muda, como
// antes no :one, é pgx.ErrNoRows.
func decidirVarias(ctx context.Context, q *db.Queries, quem Quem, alts []db.AlteracoesMinutum, estado string) error {
	if len(alts) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, 0, len(alts))
	for _, a := range alts {
		ids = append(ids, a.ID)
	}
	n, err := q.DecidirAlteracoes(ctx, db.DecidirAlteracoesParams{TenantID: alts[0].TenantID, Ids: ids, Estado: estado, DecididaPor: quem.UsuarioID})
	if err == nil && n != int64(len(ids)) {
		err = pgx.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("decidir alterações: %w", err)
	}
	return nil
}
