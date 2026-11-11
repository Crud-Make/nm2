package automacao

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
	"github.com/Crud-Make/nm2/back/internal/tarefa"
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

// Fonte é quem pode causar o fato de tarefa, com o rótulo da tela e se vale quando a regra não diz (spec 055-E3).
type Fonte struct {
	Chave  string
	Rotulo string
	Padrao bool
}

// fontes é o registro das fontes aceitas: automacao fica fora, para uma regra nunca disparar outra; a importação
// fica fora do padrão, para mil tarefas importadas não dispararem mil execuções.
var fontes = []Fonte{
	{"pessoa", "Pessoa", true}, {"agente", "Agente", true}, {"formulario", "Formulário", true},
	{"importacao", "Importação", false}, {"api", "API", true}, {"recorrencia", "Recorrência", true},
	{"sistema", "Sistema", false},
}

var (
	tiposDeNo     = []string{"espaco", "pasta", "lista"}
	aplicaA       = []string{"tarefas", "subtarefas", "ambas"}
	fontesAceitas = chavesDasFontes(func(Fonte) bool { return true })
	fontesPadrao  = chavesDasFontes(func(f Fonte) bool { return f.Padrao })
)

func chavesDasFontes(filtro func(Fonte) bool) []string {
	var chaves []string
	for _, f := range fontes {
		if filtro(f) {
			chaves = append(chaves, f.Chave)
		}
	}
	return chaves
}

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

// validarAcoesDoAlvo recusa a ação de conversa na regra de tarefa e a de tarefa na de conversa (spec 055-E2).
func validarAcoesDoAlvo(alvo gatilho.Alvo, acoes []acao.Config) error {
	for i, a := range acoes {
		if !acao.CabeNoAlvo(a.Tipo, alvo) {
			return &InvalidaError{Motivo: fmt.Sprintf("Ação %d: a ação não serve para regra de %s", i+1, alvo)}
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
