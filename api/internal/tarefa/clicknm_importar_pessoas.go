package tarefa

import (
	"cmp"
	"encoding/json"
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

// pessoasDaTarefa são os responsáveis, os observadores e as pessoas dos campos personalizados.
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
