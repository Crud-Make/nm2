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

// espacoLido é o que a estrutura e a prévia leem do ClickUp sobre um espaço, antes de abrir a transação.
type espacoLido struct {
	espaco   clickup.Espaco
	pastas   []pastaLida
	semPasta []clickup.Lista
	tags     []clickup.Tag
	// bloqueado diz que o espaço inteiro fica de fora.
	bloqueado bool
}

// listas são todas as que entram, as das pastas e as soltas.
func (l espacoLido) listas() []clickup.Lista {
	var ls []clickup.Lista
	for _, p := range l.pastas {
		ls = append(ls, p.listas...)
	}
	return append(ls, l.semPasta...)
}

// pastaLida é a pasta com as listas dela.
type pastaLida struct {
	pasta  clickup.Pasta
	listas []clickup.Lista
}

// importarEstrutura importa um espaço por chamada (com membros, status, tags, pastas e listas); o cursor guarda em
// Pagina o índice do próximo espaço na ordem do ClickUp. O que é privado não chega à gravação.
func importarEstrutura(ctx context.Context, e *execucao) (bool, error) {
	espacos, err := e.todosEspacos(ctx)
	if err != nil {
		return false, err
	}
	i := e.cursor.Pagina
	espacos = e.escolhidos(espacos)
	if i == 0 {
		e.somarTotal(tipoMapaEspaco, len(espacos))
		e.lugares, e.limparBloqueios = []lugarClickUp{}, true
	}
	if i >= len(espacos) {
		return true, nil
	}
	proximo := cursorImportacao{Fase: faseEstrutura, Pagina: i + 1}
	lido, err := e.lerEspaco(ctx, espacos[i])
	if err != nil {
		return false, err
	}
	if lido.bloqueado {
		return false, e.gravar(ctx, proximo, func(tx pgx.Tx) error { return e.fecharEspaco(ctx, tx, lido.espaco) })
	}
	if lido.tags, err = e.cliente.Tags(ctx, string(lido.espaco.ID)); err != nil {
		return false, fmt.Errorf("ler tags: %w", err)
	}
	e.somarTotal(tipoMapaPasta, len(lido.pastas))
	e.somarTotal(tipoMapaLista, len(lido.listas()))
	e.somarTotal(tipoMapaTag, len(lido.tags))
	return false, e.gravar(ctx, proximo, func(tx pgx.Tx) error {
		if err := e.gravarEspaco(ctx, tx, lido); err != nil {
			return err
		}
		return soNoEspaco(ctx, e, tx, string(lido.espaco.ID))
	})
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
