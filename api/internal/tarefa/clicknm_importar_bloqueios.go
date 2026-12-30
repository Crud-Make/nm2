package tarefa

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// O que a rodada deixou de fora (importacoes_bloqueios, spec 102, cenário 9). O nome do item nunca é gravado: só o tipo, o
// id, o lugar e o motivo.

const tipoMapaTarefa = "tarefa"

// Motivos de importacoes_bloqueios (0245).
const (
	motivoPrivado         = "privado"
	motivoGestorSemAcesso = "gestor_sem_acesso"
	motivoNaoVerificado   = "nao_verificado"
	motivoFicouPrivado    = "ficou_privado"
	motivoAnexoGrande     = "anexo_grande"
)

// bloquear anota o item para a próxima gravação. O não verificado segura o marco, para a próxima rodada tentar de novo;
// menos o Doc, que é relido em toda rodada.
func (e *execucao) bloquear(tipo, id, motivo string, onde lugarClickUp, tarefas int) {
	if motivo == motivoNaoVerificado && tipo != tipoMapaDoc {
		e.relatorio.impede = true
	}
	e.bloqueios = append(e.bloqueios, db.RegistrarBloqueioParams{
		TenantID: e.tenant, ImportacaoID: e.id, Tipo: tipo, IDExterno: id, Motivo: motivo, EspacoExterno: onde.Espaco,
		ListaExterna: pgtype.Text{String: onde.Lista, Valid: onde.Lista != ""}, Tarefas: int32(min(max(tarefas, 0), math.MaxInt32)),
	})
}

// gravarBloqueios apaga os da rodada anterior, no começo desta, e grava os anotados desde o último passo.
func (e *execucao) gravarBloqueios(ctx context.Context, q *db.Queries) error {
	if e.limparBloqueios {
		if err := q.LimparBloqueios(ctx, db.LimparBloqueiosParams{TenantID: e.tenant, ImportacaoID: e.id}); err != nil {
			return fmt.Errorf("limpar bloqueios: %w", err)
		}
	}
	for _, b := range e.bloqueios {
		if err := q.RegistrarBloqueio(ctx, b); err != nil {
			return fmt.Errorf("registrar bloqueio: %w", err)
		}
	}
	return nil
}

// motivoComMapa troca privado por ficou_privado nos que já estão no NM.
func (e *execucao) motivoComMapa(ctx context.Context, tipo, id, motivo string) (string, error) {
	if motivo == citadaFora {
		return motivoNaoVerificado, nil
	}
	if motivo != motivoPrivado {
		return motivo, nil
	}
	m, err := e.doMapa(ctx, db.New(e.banco), tipo, []string{id})
	if _, ja := m[id]; ja && err == nil {
		return motivoFicouPrivado, nil
	}
	return motivo, err
}

// relerInteira marca a lista para a próxima rodada ler sem filtro: o que ficou de fora pode não ter mudado de data.
func (e *execucao) relerInteira(listas ...string) {
	for _, l := range listas {
		if !slices.Contains(e.aReler, l) {
			e.aReler = append(e.aReler, l)
		}
	}
}

// bloquearLugar anota o espaço, a pasta ou a lista que não entra, com as pastas, listas e tarefas que caem junto; as
// tarefas não são lidas, só contadas pelo task_count da lista.
func (e *execucao) bloquearLugar(ctx context.Context, tipo, id, motivo string, onde lugarClickUp, pastas int, listas []clickup.Lista) error {
	motivo, err := e.motivoComMapa(ctx, tipo, id, motivo)
	if err != nil {
		return err
	}
	tarefas := 0
	for _, l := range listas {
		tarefas += int(l.Tarefas)
		e.relerInteira(string(l.ID))
	}
	e.bloquear(tipo, id, motivo, onde, tarefas)
	e.previa.fora(tipoMapaPasta, motivo, pastas)
	if tipo != tipoMapaLista {
		e.previa.fora(tipo, motivo, 1)
	}
	e.previa.fora(tipoMapaLista, motivo, len(listas))
	e.previa.fora(tipoMapaTarefa, motivo, tarefas)
	return nil
}

// listaLivre confere de novo o lugar antes de cada fase ler a lista; o que fechou no meio da rodada é anotado.
func (e *execucao) listaLivre(ctx context.Context, onde lugarClickUp) (bool, error) {
	motivo, err := e.motivoDoLugar(ctx, onde)
	if err != nil || motivo == "" {
		return motivo == "", err
	}
	if motivo, err = e.motivoComMapa(ctx, tipoMapaLista, onde.Lista, motivo); err != nil {
		return false, err
	}
	e.relerInteira(onde.Lista)
	e.bloquear(tipoMapaLista, onde.Lista, motivo, onde, 0)
	return false, nil
}

// tarefasLivres tira da página as tarefas privadas, as que estão abaixo delas e as que não deu para conferir. A subtarefa
// conta na tarefa que a bloqueia, uma vez por rodada (na prévia e na fase de tarefas).
func (e *execucao) tarefasLivres(ctx context.Context, onde lugarClickUp, ts []clickup.Tarefa) ([]clickup.Tarefa, error) {
	for _, t := range ts {
		e.anotarTarefa(t.ID, lugarDaTarefa{pai: t.Pai, onde: onde, achou: true, pagina: true})
	}
	if e.cursor.Fase == faseLigacoes {
		ts = slices.DeleteFunc(ts, func(t clickup.Tarefa) bool { return !temLigacao(t) })
	}
	conta := e.cursor.Fase == faseTarefas || e.cursor.Fase == fasePrevia
	var livres []clickup.Tarefa
	for _, t := range ts {
		raiz, motivo, err := e.motivoDaTarefa(ctx, t.ID)
		if err != nil {
			return nil, err
		}
		if motivo == "" {
			livres = append(livres, t)
			continue
		}
		if motivo, err = e.motivoComMapa(ctx, tipoMapaTarefa, raiz, motivo); err != nil {
			return nil, err
		}
		junto := 0
		if conta && raiz != t.ID {
			junto = 1
		}
		e.relerInteira(onde.Lista)
		e.bloquear(tipoMapaTarefa, raiz, motivo, onde, junto)
		e.previa.fora(tipoDaTarefa(t), motivo, 1)
	}
	return livres, nil
}

const motivoPresa = "entrou e ficou em outro espaço no NM, mas o dela no ClickUp é fechado aqui: nada novo entra até o conflito ser resolvido com ela " +
	"na lista nova"

// tarefasPresas são as que o NM tem fora do espaço delas no ClickUp, que aqui é fechado: a em conflito não é movida. Nada novo
// pode ir para elas, e cada uma sai no relatório (spec 102, cenário 26).
func tarefasPresas(ctx context.Context, e *execucao, q *db.Queries, ids []string) ([]string, error) {
	p := db.TarefasPresasEmOutroEspacoParams{TenantID: e.tenant, Fonte: FonteClickUp}
	for _, id := range ids {
		if espaco := e.conferido.tarefas[id].onde.Espaco; espaco != "" {
			p.IdsExternos, p.EspacosExternos = append(p.IdsExternos, id), append(p.EspacosExternos, espaco)
		}
	}
	linhas, err := q.TarefasPresasEmOutroEspaco(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("tarefas em outro espaço: %w", err)
	}
	presas := make([]string, 0, len(linhas))
	for _, l := range linhas {
		presas = append(presas, l.IDExterno)
		apontarEntrou(e, falhaImportacao{Tipo: tipoMapaTarefa, IDExterno: l.IDExterno, Nome: e.limpo(l.Nome), TarefaIDExterno: l.IDExterno, Motivo: motivoPresa})
	}
	return presas, nil
}

// fecharEspaco fecha no NM o espaço já importado que ficou privado no ClickUp e está bloqueado, e tira quem perdeu o
// acesso lá (cenário 6: a permissão nunca fica mais aberta); o conteúdo não é atualizado.
func (e *execucao) fecharEspaco(ctx context.Context, tx pgx.Tx, esp clickup.Espaco) error {
	q := db.New(tx)
	ids, err := q.FecharEspacoImportado(ctx, db.FecharEspacoImportadoParams{TenantID: e.tenant, Fonte: FonteClickUp, IDExterno: string(esp.ID)})
	if err != nil {
		return fmt.Errorf("fechar espaço: %w", err)
	}
	for _, id := range ids {
		if err := q.SincronizarMembrosImportados(ctx, db.SincronizarMembrosImportadosParams{TenantID: e.tenant, Fonte: FonteClickUp,
			IDExterno: string(esp.ID), EspacoID: id, UsuarioIds: e.membrosDaEquipe(esp.Membros), ImportacaoID: e.id}); err != nil {
			return fmt.Errorf("membros do espaço fechado: %w", err)
		}
	}
	return nil
}
