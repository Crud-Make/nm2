package tarefa

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Pessoa que entra na equipe depois da importação (spec 102, cenários 4 e 10): a base anota quem estava sem par, então
// só quem ganhou par depois é atribuído, e quem alguém tirou no NM não volta.

// pessoaDaTarefa é a pessoa do ClickUp num campo da tarefa.
type pessoaDaTarefa struct {
	campo   string
	usuario clickup.Usuario
}

// chave é o item do extra: campo e id do ClickUp, sem nome nem e-mail.
func (p pessoaDaTarefa) chave() string { return p.campo + ":" + string(p.usuario.ID) }

// pessoasDaTarefa são os responsáveis, os observadores, os responsáveis dos itens e as pessoas dos campos personalizados.
func pessoasDaTarefa(t clickup.Tarefa) []pessoaDaTarefa {
	var ps []pessoaDaTarefa
	juntar := func(campo string, us []clickup.Usuario) {
		for _, u := range us {
			if u.ID != "" {
				ps = append(ps, pessoaDaTarefa{campo, u})
			}
		}
	}
	juntar(campoResponsaveis, t.Responsaveis)
	juntar(campoObservadores, t.Observadores)
	for _, ck := range t.Checklists {
		for _, i := range ck.Itens {
			juntar(campoChecklists, responsaveisDoItem(i))
		}
	}
	for _, c := range t.Campos {
		juntar(campoPersonaliz, pessoasDoCampo(c))
	}
	return ps
}

// pessoasDoCampo são as citadas no campo de pessoas; a equipe do ClickUp (include_groups) vem só com o nome dela.
func pessoasDoCampo(c clickup.Campo) []clickup.Usuario {
	var citadas []struct {
		clickup.Usuario
		Equipe string `json:"name"`
	}
	if c.Tipo != "users" || json.Unmarshal(c.Valor, &citadas) != nil {
		return nil
	}
	us := make([]clickup.Usuario, len(citadas))
	for i, u := range citadas {
		us[i] = u.Usuario
		us[i].Nome = cmp.Or(u.Nome, u.Equipe)
	}
	return us
}

// pessoasSemPar é o extra da base com quem não está na equipe.
func pessoasSemPar(t clickup.Tarefa, equipe map[string]pgtype.UUID) string {
	var chaves []string
	for _, p := range pessoasDaTarefa(t) {
		if _, ok := equipe[emailChave(p.usuario.Email)]; !ok {
			chaves = append(chaves, p.chave())
		}
	}
	slices.Sort(chaves)
	return strings.Join(slices.Compact(chaves), " ")
}

// ganhouPar são os campos com alguém que estava sem par na última gravação e agora está na equipe.
func (l *ladoDaTarefa) ganhouPar(t clickup.Tarefa, equipe map[string]pgtype.UUID) []string {
	var campos []string
	for _, p := range pessoasDaTarefa(t) {
		if _, ok := equipe[emailChave(p.usuario.Email)]; ok && l.tem(extraSemPar, p.chave()) {
			campos = append(campos, p.campo)
		}
	}
	return naOrdemDoContrato(campos)
}

// Equipe do ClickUp responsável pela tarefa ou pelo item (spec 102, cenário 21): os membros entram como se citados um a um.
const (
	motivoEquipeSemMembros = "entrou sem a equipe %s do ClickUp: ele não devolveu os membros dela"
	motivoEquipeSemPar     = "entrou sem a equipe %s do ClickUp: ninguém dela está na equipe do NM"
	motivoSoUmDaEquipe     = "entrou com um responsável só: o item de checklist não aceita os outros da equipe %s do ClickUp"
)

// juntarEquipes completa as equipes citadas nas tarefas e põe os membros das da tarefa entre os responsáveis dela.
func juntarEquipes(ctx context.Context, e *execucao, ts []clickup.Tarefa) error {
	for i := range ts {
		t := &ts[i]
		for j := range t.Equipes {
			if err := completarEquipe(ctx, e, &t.Equipes[j]); err != nil {
				return err
			}
			for _, m := range t.Equipes[j].Membros {
				if !slices.ContainsFunc(t.Responsaveis, func(u clickup.Usuario) bool { return u.ID == m.ID }) {
					t.Responsaveis = append(t.Responsaveis, m)
				}
			}
		}
		for _, ck := range t.Checklists {
			for _, it := range ck.Itens {
				if err := completarEquipe(ctx, e, it.Equipe); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// completarEquipe põe na equipe o nome e os membros que a tarefa não trouxe. Se o ClickUp recusa a lista de equipes, ela fica
// sem membros e o relatório aponta.
func completarEquipe(ctx context.Context, e *execucao, q *clickup.Equipe) error {
	if q == nil || q.ID == "" || len(q.Membros) > 0 {
		return nil
	}
	if e.equipesDoClickUp == nil {
		lidas, err := e.cliente.Equipes(ctx, e.workspaceID)
		if errors.Is(err, clickup.ErrTokenInvalido) { // como em paraAPagina: se o token ainda serve, a recusa é só das equipes
			_, err = e.cliente.Workspaces(ctx)
		}
		if _, recusa := errors.AsType[*clickup.ErrResposta](err); err != nil && !recusa {
			return fmt.Errorf("equipes do ClickUp: %w", err)
		}
		e.equipesDoClickUp = map[clickup.ID]clickup.Equipe{}
		for _, l := range lidas {
			e.equipesDoClickUp[l.ID] = l
		}
	}
	lida := e.equipesDoClickUp[q.ID]
	q.Nome, q.Membros = cmp.Or(q.Nome, lida.Nome, string(q.ID)), lida.Membros
	return nil
}

// apontarEquipe aponta a equipe que não pôs ninguém na tarefa ou no item, e a que o item, de um responsável só, não aceita toda.
func apontarEquipe(e *execucao, f falhaImportacao, q *clickup.Equipe) {
	if q == nil || q.ID == "" {
		return
	}
	comPar := 0
	for _, m := range q.Membros {
		if _, ok := e.equipe[emailChave(m.Email)]; ok {
			comPar++
		}
	}
	motivo := motivoSoUmDaEquipe
	switch {
	case len(q.Membros) == 0:
		motivo = motivoEquipeSemMembros
	case comPar == 0:
		motivo = motivoEquipeSemPar
	case comPar == 1 || f.Tipo != "item_checklist":
		return
	}
	nome, _ := CortarRunas(q.Nome, maxNomeNoRelatorio)
	f.Motivo = fmt.Sprintf(motivo, nome)
	apontarEntrou(e, f)
}

// responsaveisDoItem são a pessoa do item e os membros da equipe dele.
func responsaveisDoItem(i clickup.ItemChecklist) []clickup.Usuario {
	var us []clickup.Usuario
	if i.Responsavel != nil {
		us = append(us, *i.Responsavel)
	}
	if i.Equipe != nil {
		us = append(us, i.Equipe.Membros...)
	}
	return us
}
