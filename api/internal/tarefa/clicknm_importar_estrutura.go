package tarefa

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Tipos do importacoes_mapa e das contagens (0138).
const (
	tipoMapaEspaco = "espaco"
	tipoMapaPasta  = "pasta"
	tipoMapaLista  = "lista"
	tipoMapaStatus = "status"
	tipoMapaCampo  = "campo"
	tipoMapaOpcao  = "opcao"
	tipoMapaTag    = "tag"
)

// espacoLido é o que a fase estrutura lê do ClickUp sobre um espaço, antes de abrir a transação.
type espacoLido struct {
	espaco   clickup.Espaco
	pastas   []pastaLida
	semPasta []clickup.Lista
	tags     []clickup.Tag
}

// pastaLida é a pasta com as listas dela.
type pastaLida struct {
	pasta  clickup.Pasta
	listas []clickup.Lista
}

// importarEstrutura importa um espaço por chamada (com membros, status, tags, pastas e listas); o cursor guarda em
// Pagina o índice do próximo espaço na ordem do ClickUp.
func importarEstrutura(ctx context.Context, e *execucao) (bool, error) {
	espacos, err := e.cliente.Espacos(ctx, e.workspaceID)
	if err != nil {
		return false, fmt.Errorf("ler espaços: %w", err)
	}
	i := e.cursor.Pagina
	espacos = e.escolhidos(espacos)
	if i == 0 {
		e.somarTotal(tipoMapaEspaco, len(espacos))
	}
	if i >= len(espacos) {
		return true, nil
	}
	lido, err := lerEspaco(ctx, e, espacos[i])
	if err != nil {
		return false, err
	}
	proximo := cursorImportacao{Fase: faseEstrutura, Pagina: i + 1}
	return false, e.gravar(ctx, proximo, func(tx pgx.Tx) error { return e.gravarEspaco(ctx, tx, lido) })
}

// escolhidos filtra os espaços pela escolha (vazia = todos), na ordem do ClickUp; o escolhido que o ClickUp deixou de
// devolver vai uma vez para o relatório.
func (e *execucao) escolhidos(todos []clickup.Espaco) []clickup.Espaco {
	if len(e.espacoIDs) == 0 {
		return todos
	}
	var es []clickup.Espaco
	vistos := map[string]bool{}
	for _, esp := range todos {
		if slices.Contains(e.espacoIDs, string(esp.ID)) {
			es = append(es, esp)
			vistos[string(esp.ID)] = true
		}
	}
	for _, id := range e.espacoIDs {
		if e.cursor.Pagina == 0 && !vistos[id] {
			e.relatorio.falhou(falhaImportacao{Tipo: tipoMapaEspaco, IDExterno: id, Motivo: "o ClickUp não devolve mais o espaço escolhido"})
		}
	}
	return es
}

// comQuemVe acrescenta ao espaço público os membros do workspace, que o veem sem estar nele. Convidado (e quem vem sem
// papel) só vê o que foi compartilhado com ele: entra só se o ClickUp o devolve no próprio espaço (spec 102, cenário 6).
func (e *execucao) comQuemVe(ctx context.Context, esp clickup.Espaco) (clickup.Espaco, error) {
	if esp.Privado {
		return esp, nil
	}
	ms, err := e.membrosDoWorkspace(ctx)
	if err != nil {
		return esp, err
	}
	esp.Membros = slices.Clone(esp.Membros)
	for _, m := range ms {
		if m.Usuario.Papel > 0 && m.Usuario.Papel != clickup.PapelConvidado {
			esp.Membros = append(esp.Membros, m)
		}
	}
	return esp, nil
}

// membrosDoWorkspace lê as pessoas do workspace uma vez por rodada; chame fora de transação.
func (e *execucao) membrosDoWorkspace(ctx context.Context) ([]clickup.Membro, error) {
	if e.membros != nil {
		return e.membros, nil
	}
	ws, err := e.cliente.Workspaces(ctx)
	if err != nil {
		return nil, fmt.Errorf("membros do workspace: %w", err)
	}
	e.membros = []clickup.Membro{}
	for _, w := range ws {
		if string(w.ID) == e.workspaceID {
			e.membros = append(e.membros, w.Membros...)
		}
	}
	return e.membros, nil
}

// lerEspaco lê do ClickUp as pastas, as listas, as tags e quem vê o espaço e soma os totais do progresso.
func lerEspaco(ctx context.Context, e *execucao, esp clickup.Espaco) (espacoLido, error) {
	esp, err := e.comQuemVe(ctx, esp)
	lido := espacoLido{espaco: esp}
	if err != nil {
		return lido, err
	}
	pastas, err := e.cliente.Pastas(ctx, string(esp.ID))
	if err != nil {
		return lido, fmt.Errorf("ler pastas: %w", err)
	}
	listas := 0
	for _, p := range pastas {
		ls, err := e.cliente.Listas(ctx, string(p.ID))
		if err != nil {
			return lido, fmt.Errorf("ler listas da pasta: %w", err)
		}
		lido.pastas = append(lido.pastas, pastaLida{pasta: p, listas: ls})
		listas += len(ls)
	}
	if lido.semPasta, err = e.cliente.ListasSemPasta(ctx, string(esp.ID)); err != nil {
		return lido, fmt.Errorf("ler listas sem pasta: %w", err)
	}
	if lido.tags, err = e.cliente.Tags(ctx, string(esp.ID)); err != nil {
		return lido, fmt.Errorf("ler tags: %w", err)
	}
	e.somarTotal(tipoMapaPasta, len(pastas))
	e.somarTotal(tipoMapaLista, listas+len(lido.semPasta))
	e.somarTotal(tipoMapaTag, len(lido.tags))
	return lido, nil
}
