package tarefa

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// donoStatus é o nó que recebe os status do ClickUp: exatamente um dos três. novo diz que acabou de nascer.
type donoStatus struct {
	espaco, pasta, lista pgtype.UUID
	novo                 bool
}

// gravarEspaco grava o espaço e o que ele contém; o espaço recusado leva junto as pastas e listas dele.
func (e *execucao) gravarEspaco(ctx context.Context, tx pgx.Tx, l espacoLido) error {
	var id pgtype.UUID
	ok, err := e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaEspaco, IDExterno: string(l.espaco.ID), Nome: l.espaco.Nome},
		func(q *db.Queries) error {
			ordem, err := ordemNoFimEspaco(ctx, q, e.tenant)
			if err != nil {
				return fmt.Errorf("ordem do espaço: %w", err)
			}
			r, err := q.ImportarEspaco(ctx, db.ImportarEspacoParams{
				TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: string(l.espaco.ID), Nome: l.espaco.Nome,
				Cor: corImportada(l.espaco.Cor), Privado: l.espaco.Privado, Ordem: ordem, CriadoPor: e.criadaPor,
				ImportacaoID: e.id, Arquivado: l.espaco.Arquivado,
			})
			if err != nil {
				return err
			}
			id = r.ID
			lerInteiras(e, r.MudouArquivo, l.listas())
			e.contar(tipoMapaEspaco, r.Criado)
			if err := q.SincronizarMembrosImportados(ctx, db.SincronizarMembrosImportadosParams{
				TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: string(l.espaco.ID), EspacoID: id,
				UsuarioIds: e.membrosDaEquipe(l.espaco.Membros), ImportacaoID: e.id,
			}); err != nil {
				return fmt.Errorf("membros do espaço: %w", err)
			}
			return e.gravarStatus(ctx, q, donoStatus{espaco: id, novo: r.Criado}, l.espaco.Status)
		})
	if err != nil || !ok {
		return err
	}
	if err := e.gravarTags(ctx, tx, id, l.espaco.ID, l.tags); err != nil {
		return err
	}
	for _, p := range l.pastas {
		if err := e.gravarPasta(ctx, tx, id, p); err != nil {
			return err
		}
	}
	return e.gravarListas(ctx, tx, id, pgtype.UUID{}, l.semPasta)
}

// membrosDaEquipe casa os membros do ClickUp pelo e-mail; quem não casa vai para o relatório.
func (e *execucao) membrosDaEquipe(membros []clickup.Membro) []pgtype.UUID {
	ids := []pgtype.UUID{}
	for _, m := range membros {
		if id, ok := e.equipe[strings.ToLower(strings.TrimSpace(m.Usuario.Email))]; ok {
			if !contem(ids, id) {
				ids = append(ids, id)
			}
			continue
		}
		e.relatorio.semPar(pessoaSemPar{Nome: m.Usuario.Nome, Email: m.Usuario.Email})
	}
	return ids
}

func (e *execucao) gravarPasta(ctx context.Context, tx pgx.Tx, espaco pgtype.UUID, p pastaLida) error {
	var id pgtype.UUID
	ok, err := e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaPasta, IDExterno: string(p.pasta.ID), Nome: p.pasta.Nome},
		func(q *db.Queries) error {
			ordem, err := ordemNoFimPasta(ctx, q, e.tenant, espaco)
			if err != nil {
				return fmt.Errorf("ordem da pasta: %w", err)
			}
			r, err := q.ImportarPasta(ctx, db.ImportarPastaParams{
				TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: string(p.pasta.ID), Nome: p.pasta.Nome, Cor: corNeutra,
				StatusProprios: p.pasta.SobrescreveStatus, EspacoID: espaco, Ordem: ordem, ImportacaoID: e.id, Arquivada: p.pasta.Arquivada,
			})
			if err != nil {
				return err
			}
			id = r.ID
			lerInteiras(e, r.MudouArquivo, p.listas)
			e.contar(tipoMapaPasta, r.Criado)
			apontarMudanca(e, tipoMapaPasta, p.pasta.ID, p.pasta.Nome, r.Mudou)
			if !p.pasta.SobrescreveStatus {
				return nil
			}
			return e.gravarStatus(ctx, q, donoStatus{pasta: id, novo: r.Criado}, p.pasta.Status)
		})
	if err != nil || !ok {
		return err
	}
	return e.gravarListas(ctx, tx, espaco, id, p.listas)
}

// lerInteiras faz a rodada incremental ler sem filtro as listas que entraram agora no NM ou cujo lugar foi arquivado ou
// desarquivado (spec 102, cenário 27).
func lerInteiras(e *execucao, mudou bool, ls []clickup.Lista) {
	for _, l := range ls {
		if mudou && !e.marco.IsZero() && !slices.Contains(e.inteiras, string(l.ID)) {
			e.inteiras = append(e.inteiras, string(l.ID))
		}
	}
}

func (e *execucao) gravarListas(ctx context.Context, tx pgx.Tx, espaco, pasta pgtype.UUID, listas []clickup.Lista) error {
	for _, l := range listas {
		_, err := e.item(ctx, tx, falhaImportacao{Tipo: tipoMapaLista, IDExterno: string(l.ID), Nome: l.Nome},
			func(q *db.Queries) error {
				ordem, err := ordemNoFimLista(ctx, q, e.tenant, espaco, pasta)
				if err != nil {
					return fmt.Errorf("ordem da lista: %w", err)
				}
				r, err := q.ImportarLista(ctx, db.ImportarListaParams{
					TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: string(l.ID), Nome: l.Nome, Cor: corNeutra,
					StatusProprios: l.SobrescreveStatus, EspacoID: espaco, PastaID: pasta, Ordem: ordem, ImportacaoID: e.id, Arquivada: l.Arquivada,
				})
				if err != nil {
					return err
				}
				e.contar(tipoMapaLista, r.Criado)
				apontarMudanca(e, tipoMapaLista, l.ID, l.Nome, r.Mudou)
				lerInteiras(e, r.Criado || r.MudouArquivo, []clickup.Lista{l})
				if !l.SobrescreveStatus {
					return nil
				}
				return e.gravarStatus(ctx, q, donoStatus{lista: r.ID, novo: r.Criado}, l.Status)
			})
		if err != nil {
			return err
		}
	}
	return nil
}

const motivoMudou = "entrou no lugar novo: mudou de espaço no ClickUp, e a antiga ficou no NM só com o que não veio de lá (%s)"

func apontarMudanca(e *execucao, tipo string, id clickup.ID, nome string, mudou bool) {
	if mudou {
		apontarEntrou(e, falhaImportacao{Tipo: tipo, IDExterno: string(id), Nome: nome,
			Motivo: fmt.Sprintf(motivoMudou, urlNoClickUp(e.workspaceID, tipo, string(id), ""))})
	}
}

// soNoEspaco tira da rodada as listas que não estão no espaço do NM que é o delas no ClickUp: o lugar novo foi recusado, e no
// mapa ainda está a de antes, que pode ser aberta.
func soNoEspaco(ctx context.Context, e *execucao, tx pgx.Tx, espaco string) error {
	var ids []string
	for _, l := range e.lugares {
		if l.Espaco == espaco {
			ids = append(ids, l.Lista)
		}
	}
	no, err := db.New(tx).NomesImportados(ctx, db.NomesImportadosParams{TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipoMapaLista,
		IdsExternos: ids, EspacoExterno: espaco})
	if err != nil {
		return fmt.Errorf("listas do espaço: %w", err)
	}
	e.lugares = slices.DeleteFunc(e.lugares, func(l lugarClickUp) bool {
		return l.Espaco == espaco && !slices.ContainsFunc(no, func(n db.NomesImportadosRow) bool { return n.IDExterno == l.Lista })
	})
	return nil
}
