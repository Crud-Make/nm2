package tarefa

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/back/internal/tarefa/clickup"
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

// lerEspaco lê do ClickUp as pastas, as listas e as tags do espaço e soma os totais do progresso.
func lerEspaco(ctx context.Context, e *execucao, esp clickup.Espaco) (espacoLido, error) {
	lido := espacoLido{espaco: esp}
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
