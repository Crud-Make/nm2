package tarefa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// grupoDoTipoClickUp traduz o tipo do status do ClickUp para o grupo do NM (spec 055-K).
var grupoDoTipoClickUp = map[string]string{
	"open": GrupoNaoIniciado, "custom": GrupoAtivo, "closed": GrupoFechado, "done": GrupoFechado,
}

// gravarStatus grava os status do ClickUp no nó: o já mapeado atualiza, o novo cria; o resto do nó fica como está.
func (e *execucao) gravarStatus(ctx context.Context, q *db.Queries, dono donoStatus, status []clickup.Status) error {
	if len(status) == 0 {
		return nil
	}
	externos := make([]string, len(status))
	for i, s := range status {
		externos[i] = s.ID
	}
	mapa, err := e.doMapa(ctx, q, tipoMapaStatus, externos)
	if err != nil {
		return err
	}
	p := db.GravarStatusDoDonoParams{TenantID: e.tenant, EspacoID: dono.espaco, PastaID: dono.pasta, ListaID: dono.lista}
	for i, s := range status {
		grupo, ok := grupoDoTipoClickUp[s.Tipo]
		if !ok {
			grupo = GrupoAtivo
		}
		p.Ids = append(p.Ids, mapa[s.ID])
		p.Nomes = append(p.Nomes, nomeDoStatus(s.Nome))
		p.Cores = append(p.Cores, corImportada(s.Cor))
		p.Grupos = append(p.Grupos, grupo)
		p.Ordens = append(p.Ordens, int32(i)) //nolint:gosec // o ClickUp devolve poucas dezenas de status por nó
	}
	gravados, err := q.GravarStatusDoDono(ctx, p)
	if err != nil {
		return fmt.Errorf("gravar status: %w", err)
	}
	return e.mapearStatus(ctx, q, status, p.Nomes, gravados, mapa)
}

// mapearStatus liga cada status do ClickUp ao gravado pelo nome (único no nó) e conta; ja é o mapa de antes.
func (e *execucao) mapearStatus(ctx context.Context, q *db.Queries, status []clickup.Status, nomes []string, gravados []db.GravarStatusDoDonoRow, ja map[string]pgtype.UUID) error {
	porNome := make(map[string]pgtype.UUID, len(gravados))
	for _, g := range gravados {
		porNome[g.Nome] = g.ID
	}
	var externos []string
	var internos []pgtype.UUID
	e.somarTotal(tipoMapaStatus, len(status))
	for i, s := range status {
		id, ok := porNome[nomes[i]]
		if !ok {
			e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaStatus, IDExterno: s.ID, Nome: s.Nome, Motivo: motivoDadoRecusado})
			continue
		}
		externos = append(externos, s.ID)
		internos = append(internos, id)
		_, existia := ja[s.ID]
		e.contar(tipoMapaStatus, !existia)
	}
	return e.mapear(ctx, q, tipoMapaStatus, externos, internos)
}

// nomeDoStatus corta o nome no máximo do NM (40).
func nomeDoStatus(nome string) string {
	nome = strings.TrimSpace(nome)
	if utf8.RuneCountInString(nome) <= 40 {
		return nome
	}
	return string([]rune(nome)[:40])
}

// gravarTags grava as tags do espaço; casa pelo nome (a que já existe no espaço é adotada).
func (e *execucao) gravarTags(ctx context.Context, tx pgx.Tx, espaco pgtype.UUID, espacoExterno clickup.ID, tags []clickup.Tag) error {
	for _, t := range tags {
		externo := string(espacoExterno) + ":" + strings.ToLower(t.Nome)
		_, err := e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaTag, IDExterno: externo, Nome: t.Nome},
			func(q *db.Queries) error {
				r, err := q.ImportarTag(ctx, db.ImportarTagParams{
					TenantID: e.tenant, EspacoID: espaco, Nome: t.Nome, Cor: corImportada(t.Fundo), Limite: maxTagsPorEspaco,
					Fonte: FonteClickUp, IDExterno: externo, ImportacaoID: e.id,
				})
				if errors.Is(err, pgx.ErrNoRows) {
					e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaTag, IDExterno: externo, Nome: t.Nome, Motivo: "o espaço chegou ao limite de tags"})
					return nil
				}
				if err != nil {
					return err
				}
				e.contar(tipoMapaTag, r.Criado)
				return nil
			})
		if err != nil {
			return err
		}
	}
	return nil
}
