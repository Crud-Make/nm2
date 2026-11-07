package automacao

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// fonteAutomacao é o fato causado por ação de regra: nunca dispara regra (camada 3 do anti-laço).
const fonteAutomacao = "automacao"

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
	case slices.Contains(s.Fontes, fonteAutomacao):
		return "a automação não pode ser fonte de outra automação"
	}
	for _, f := range s.Fontes {
		if !slices.Contains(fontesAceitas, f) {
			return "fonte desconhecida: " + f
		}
	}
	return ""
}

// validarAcoesDoAlvo segura a regra de tarefa em avisar_sistema até as ações de tarefa existirem (spec 055-E2).
func validarAcoesDoAlvo(alvo gatilho.Alvo, acoes []acao.Config) error {
	if alvo != gatilho.AlvoTarefa {
		return nil
	}
	for i, a := range acoes {
		if a.Tipo != acao.AvisarSistema {
			return &InvalidaError{Motivo: fmt.Sprintf("Ação %d: por enquanto a regra de tarefa só avisa um sistema", i+1)}
		}
	}
	return nil
}

// validarNo confere ao salvar que o espaço, a pasta ou a lista é deste escritório (o de outro dá 422).
func (m *Modulo) validarNo(ctx context.Context, tenantID pgtype.UUID, s Escopo) error {
	if !s.NoID.Valid {
		return nil
	}
	existe, err := tarefa.NoExiste(ctx, m.pool, tenantID, s.NoTipo, s.NoID)
	if err != nil {
		return fmt.Errorf("conferir nó do escopo: %w", err)
	}
	if !existe {
		return &InvalidaError{Motivo: "Escopo: o espaço, a pasta ou a lista não existe"}
	}
	return nil
}

// fontesDe são as fontes que a regra aceita; a regra sem fontes gravadas fica com o padrão.
func (s Escopo) fontesDe() []string {
	if s.Fontes == nil {
		return fontesPadrao
	}
	return s.Fontes
}

// cobre diz se a tarefa está no escopo: nó, tarefa ou subtarefa e a fonte do fato; a automação nunca entra.
func (s Escopo) cobre(t tarefa.AlvoTarefa, fonte string) bool {
	if fonte == fonteAutomacao || !slices.Contains(s.fontesDe(), fonte) {
		return false
	}
	switch {
	case s.AplicaA == "subtarefas" && !t.PaiID.Valid, (s.AplicaA == "" || s.AplicaA == "tarefas") && t.PaiID.Valid:
		return false
	}
	if !s.NoID.Valid {
		return true
	}
	no := map[string]pgtype.UUID{"lista": t.ListaID, "pasta": t.PastaID, "espaco": t.EspacoID}[s.NoTipo]
	return no.Valid && no == s.NoID
}
