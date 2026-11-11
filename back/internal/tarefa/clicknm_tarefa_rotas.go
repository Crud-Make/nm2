package tarefa

import (
	"net/http"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpo-max do contrato nas rotas da tarefa completa (spec 055-B).
const (
	corpoMaxDuplicar  = 1024
	corpoMaxChecklist = 4096
	corpoMaxItem      = 2048
	corpoMaxCadastro  = 1024
)

// RotasClickNMTarefa entrega a ficha, subtarefas, duplicar, checklists, tags e tipos (spec 055-B, parte B1).
func RotasClickNMTarefa(v sessao.Validador, b Transacional, d Donos) []rota.Rota {
	p := func(minimo sessao.Papel, porMinuto int, maximo int64, h http.HandlerFunc) http.HandlerFunc {
		h = sessao.Proteger(v, minimo, limite.Novo(porMinuto, time.Minute), h)
		if maximo == 0 {
			return h
		}
		return limitarCorpo(maximo, h)
	}
	at, ge := sessao.Atendente, sessao.Gestor
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/tarefas/{id}", Handler: p(at, 120, 0, verTarefaCompletaHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/subtarefas", Handler: p(at, 30, corpoMaxTarefa, criarSubtarefaHTTP(b, d))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/duplicar", Handler: p(at, 10, corpoMaxDuplicar, duplicarHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/tarefas/{id}/checklists", Handler: p(at, 30, corpoMaxChecklist, criarChecklistHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/checklists/{id}", Handler: p(at, 30, corpoMaxCadastro, editarChecklistHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/checklists/{id}", Handler: p(at, 30, 0, apagarChecklistHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/checklists/{id}/itens", Handler: p(at, 60, corpoMaxItem, criarItemHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/checklist-itens/{id}", Handler: p(at, 60, corpoMaxItem, editarItemHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/checklist-itens/{id}", Handler: p(at, 60, 0, apagarItemHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/espacos/{id}/tags", Handler: p(at, 120, 0, listarTagsHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/espacos/{id}/tags", Handler: p(ge, 30, corpoMaxCadastro, criarTagHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/tags/{id}", Handler: p(ge, 30, corpoMaxCadastro, editarTagHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/tags/{id}", Handler: p(ge, 30, 0, apagarTagHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clicknm/tipos-tarefa", Handler: p(at, 120, 0, listarTiposHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clicknm/tipos-tarefa", Handler: p(ge, 30, corpoMaxCadastro, criarTipoHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clicknm/tipos-tarefa/{id}", Handler: p(ge, 30, corpoMaxCadastro, editarTipoHTTP(b))},
		{Metodo: http.MethodDelete, Caminho: "/v1/clicknm/tipos-tarefa/{id}", Handler: p(ge, 30, 0, apagarTipoHTTP(b))},
	}
}
