package registros

// MÍNIMO PARA COMPILAR (p2-ligacao): substituído na integração pelo vocabulário do dono (p2-adaptador). Apagar este.

import "github.com/Crud-Make/nm2/api/internal/agente/fatos"

func vocabularioRegistros() fatos.Vocabulario {
	return fatos.Vocabulario{Dominio: "registros", Entidade: fatos.Nome{Singular: "tarefa", Plural: "tarefas"},
		Bases: map[string]string{"historico": "na fotografia histórica", "atual": "na base atual"}}
}
