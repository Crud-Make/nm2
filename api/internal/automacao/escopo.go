package automacao

import (
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
)

// Escopo espelha EscopoAutomacao: onde a regra de tarefa vale e de quem vem o fato (spec 055-E0). Filtra a
// elegibilidade e não conta no limite de condições; a regra de conversa não tem escopo.
type Escopo struct {
	NoTipo  string      `json:"noTipo,omitempty"`
	NoID    pgtype.UUID `json:"noId,omitzero"`
	AplicaA string      `json:"aplicaA,omitempty"`
	Fontes  []string    `json:"fontes,omitempty"`
}

var (
	tiposDeNo = []string{"espaco", "pasta", "lista"}
	aplicaA   = []string{"tarefas", "subtarefas", "ambas"}
	// fontesAceitas: automacao fica fora, para uma regra nunca disparar outra.
	fontesAceitas = []string{"pessoa", "agente", "formulario", "importacao", "api", "recorrencia", "sistema"}
	// fontesPadrao deixa a importação fora: mil tarefas importadas não disparam mil execuções.
	fontesPadrao = []string{"pessoa", "agente", "formulario", "api", "recorrencia"}
)

// escopoDe resolve o escopo da entrada: na regra de tarefa, o que faltar vira o padrão; na de conversa, nada.
func escopoDe(alvo gatilho.Alvo, e *Escopo) (Escopo, error) {
	if alvo != gatilho.AlvoTarefa {
		if e != nil && (e.NoTipo != "" || e.NoID.Valid || e.AplicaA != "" || e.Fontes != nil) {
			return Escopo{}, &InvalidaError{Motivo: "O escopo é só de regra de tarefa"}
		}
		return Escopo{}, nil
	}
	var s Escopo
	if e != nil {
		s = *e
	}
	if s.AplicaA == "" {
		s.AplicaA = "tarefas"
	}
	if s.Fontes == nil {
		s.Fontes = slices.Clone(fontesPadrao)
	}
	if motivo := motivoDoEscopo(s); motivo != "" {
		return Escopo{}, &InvalidaError{Motivo: "Escopo: " + motivo}
	}
	return s, nil
}

func motivoDoEscopo(s Escopo) string {
	switch {
	case (s.NoTipo == "") != !s.NoID.Valid:
		return "escolha o espaço, a pasta ou a lista"
	case s.NoTipo != "" && !slices.Contains(tiposDeNo, s.NoTipo):
		return "o nó é espaço, pasta ou lista"
	case !slices.Contains(aplicaA, s.AplicaA):
		return "vale para tarefas, subtarefas ou ambas"
	case len(s.Fontes) == 0:
		return "escolha ao menos uma fonte"
	case slices.Contains(s.Fontes, "automacao"):
		return "a automação não pode ser fonte de outra automação"
	}
	for _, f := range s.Fontes {
		if !slices.Contains(fontesAceitas, f) {
			return "fonte desconhecida: " + f
		}
	}
	return ""
}
