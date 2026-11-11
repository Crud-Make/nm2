package acao

import (
	"bytes"
	"context"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa"
)

// maxResponsaveis é o teto de usuarioIds na ação, o mesmo da lista de responsáveis da tarefa.
const maxResponsaveis = 20

var (
	modos       = []string{tarefa.ModoAdicionar, tarefa.ModoRemover, tarefa.ModoSubstituir}
	prioridades = []string{"baixa", "media", "alta", "urgente"}
)

// validarDeTarefa confere a ação de tarefa ao salvar: os campos do tipo e os ids neste escritório (spec 055-E2).
func (e *Executor) validarDeTarefa(ctx context.Context, tenantID pgtype.UUID, a Config) error {
	switch a.Tipo {
	case MudarStatus:
		return e.exigirCadastro(ctx, tenantID, "statusId", "status", a.StatusID)
	case MoverLista:
		return e.exigirCadastro(ctx, tenantID, "listaId", "lista", a.ListaID)
	case MandarParaSprintAtual:
		return e.exigirPastaDeSprints(ctx, tenantID, a.PastaID)
	case PorTag, TirarTag:
		return e.exigirCadastro(ctx, tenantID, "tagId", "tag", a.TagID)
	case Comentar:
		return exigirTexto("texto", a.Texto, 2000)
	case DefinirPrioridade:
		if !slices.Contains(prioridades, a.Prioridade) {
			return &ErrInvalida{"prioridade", "escolha a prioridade"}
		}
		return nil
	case Triar:
		return e.validarTriagem(ctx, tenantID, a)
	}
	return e.validarResponsaveis(ctx, tenantID, a)
}

func (e *Executor) exigirCadastro(ctx context.Context, tenantID pgtype.UUID, campo, tipo string, id pgtype.UUID) error {
	if !id.Valid {
		return &ErrInvalida{campo, "escolha o " + tipo}
	}
	existe, err := tarefa.CadastroExiste(ctx, e.pool, tenantID, tipo, id)
	if err != nil {
		return err
	}
	if !existe {
		return &ErrInvalida{campo, tipo + " não encontrado"}
	}
	return nil
}

func (e *Executor) exigirPastaDeSprints(ctx context.Context, tenantID, id pgtype.UUID) error {
	if !id.Valid {
		return &ErrInvalida{"pastaId", "escolha a pasta de sprints"}
	}
	existe, err := tarefa.PastaDeSprintsExiste(ctx, e.pool, tenantID, id)
	if err != nil {
		return err
	}
	if !existe {
		return &ErrInvalida{"pastaId", "pasta de sprints não encontrada"}
	}
	return nil
}

func compararUUID(a, b pgtype.UUID) int { return bytes.Compare(a.Bytes[:], b.Bytes[:]) }

func (e *Executor) validarResponsaveis(ctx context.Context, tenantID pgtype.UUID, a Config) error {
	if !slices.Contains(modos, a.Modo) {
		return &ErrInvalida{"modo", "escolha adicionar, remover ou substituir"}
	}
	n := len(a.UsuarioIDs)
	unicos := slices.Compact(slices.SortedFunc(slices.Values(a.UsuarioIDs), compararUUID))
	if n > maxResponsaveis || (n == 0 && a.Modo != tarefa.ModoSubstituir) || len(unicos) != n || slices.Contains(unicos, pgtype.UUID{}) {
		return &ErrInvalida{"usuarioIds", "escolha de 1 a 20 pessoas"}
	}
	fora, err := tarefa.ForaDaEquipe(ctx, e.pool, tenantID, a.UsuarioIDs)
	if err != nil {
		return err
	}
	if len(fora) > 0 {
		return &ErrInvalida{"usuarioIds", "pessoa não encontrada na equipe"}
	}
	return nil
}
