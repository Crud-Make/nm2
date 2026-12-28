package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// lerEspaco lê do ClickUp quem vê o espaço, as pastas e as listas, e deixa só o que pode entrar (spec 102, cenário 9): do
// espaço, da pasta ou da lista bloqueada só se conta o que tem dentro.
func (e *execucao) lerEspaco(ctx context.Context, esp clickup.Espaco) (espacoLido, error) {
	lido := espacoLido{espaco: esp}
	id := string(esp.ID)
	motivo, err := e.motivoDoEspaco(ctx, id)
	if err != nil {
		return lido, err
	}
	pastas, err := e.pastasDe(ctx, id)
	if err != nil {
		return lido, err
	}
	if motivo != "" {
		lido.bloqueado = true
		return lido, e.bloquearEspaco(ctx, id, motivo, pastas)
	}
	if lido.espaco, err = e.comQuemVe(ctx, esp); err != nil {
		return lido, err
	}
	for _, p := range pastas {
		if err := e.lerPasta(ctx, &lido, id, p); err != nil {
			return lido, err
		}
	}
	soltas, err := e.cliente.ListasSemPasta(ctx, id)
	if err != nil {
		return lido, fmt.Errorf("ler listas sem pasta: %w", err)
	}
	if lido.semPasta, err = e.listasLivres(ctx, lugarClickUp{Espaco: id}, soltas); err != nil {
		return lido, err
	}
	if e.nomes == nil {
		e.nomes = map[string]string{}
	}
	e.nomes[id] = esp.Nome
	return lido, nil
}

// bloquearEspaco conta as pastas, listas e tarefas do espaço que não entra.
func (e *execucao) bloquearEspaco(ctx context.Context, id, motivo string, pastas []clickup.Pasta) error {
	todas, err := soParaContar(e.cliente.ListasSemPasta(ctx, id))
	if err != nil {
		return err
	}
	for _, p := range pastas {
		ls, err := soParaContar(e.cliente.Listas(ctx, string(p.ID)))
		if err != nil {
			return err
		}
		todas = append(todas, ls...)
	}
	return e.bloquearLugar(ctx, tipoMapaEspaco, id, motivo, lugarClickUp{Espaco: id}, len(pastas), todas)
}

// soParaContar aceita a recusa do ClickUp: do que está bloqueado, sem acesso às listas conta zero.
func soParaContar(ls []clickup.Lista, err error) ([]clickup.Lista, error) {
	if _, recusa := errors.AsType[*clickup.ErrResposta](err); recusa {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("contar listas bloqueadas: %w", err)
	}
	return ls, nil
}

func (e *execucao) lerPasta(ctx context.Context, lido *espacoLido, espaco string, p clickup.Pasta) error {
	id := string(p.ID)
	motivo, err := e.motivoDaPasta(ctx, espaco, id)
	if err != nil {
		return err
	}
	ls, err := e.cliente.Listas(ctx, id)
	if motivo != "" {
		if ls, err = soParaContar(ls, err); err != nil {
			return err
		}
		return e.bloquearLugar(ctx, tipoMapaPasta, id, motivo, lugarClickUp{Espaco: espaco}, 0, ls)
	}
	if err != nil {
		return fmt.Errorf("ler listas da pasta: %w", err)
	}
	livres, err := e.listasLivres(ctx, lugarClickUp{Espaco: espaco, Pasta: id}, ls)
	if err != nil {
		return err
	}
	lido.pastas = append(lido.pastas, pastaLida{pasta: p, listas: livres})
	return nil
}

// listasLivres tira as listas bloqueadas e anota o lugar das que entram, para as fases seguintes.
func (e *execucao) listasLivres(ctx context.Context, onde lugarClickUp, ls []clickup.Lista) ([]clickup.Lista, error) {
	var livres []clickup.Lista
	for _, l := range ls {
		onde.Lista = string(l.ID)
		motivo, err := e.motivoDoItem(ctx, clickup.TipoLista, onde.Lista)
		if err != nil {
			return nil, err
		}
		if motivo != "" {
			if err := e.bloquearLugar(ctx, tipoMapaLista, onde.Lista, motivo, onde, 0, []clickup.Lista{l}); err != nil {
				return nil, err
			}
			continue
		}
		livres = append(livres, l)
		e.lugares = append(e.lugares, onde)
	}
	return livres, nil
}
