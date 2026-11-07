package automacao

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Operadores que só a tarefa usa (spec 055-E1); "inclui" e "não inclui" são o e/nao_e das listas, como em etiquetas.
const (
	opVazio        = "vazio"
	opVencido      = "vencido"
	opProximosDias = "proximos_dias"
	maxDias        = 365
)

// operadoresDoCampo é o mapa fechado de campo para operador; campo fora dele aceita os três da conversa.
var operadoresDoCampo = map[string][]string{
	"status": {"e", "nao_e"}, "grupo": {"e", "nao_e"}, "prioridade": {"e", "nao_e"}, "tipo": {"e", "nao_e"},
	"tag": {"e", "nao_e"}, "responsavel": {"e", "nao_e", opVazio}, "nome": {"contem"}, "criada_via": {"e"},
	"prazo": {opVazio, opVencido, opProximosDias},
}

// valoresFechados são os campos de tarefa cujo valor sai de uma lista conhecida.
var valoresFechados = map[string][]string{
	"grupo":      {"nao_iniciado", "ativo", "fechado"},
	"prioridade": {"urgente", "alta", "media", "baixa"},
	"criada_via": fontesAceitas,
}

func operadoresDe(campo string) []string {
	if ops, ok := operadoresDoCampo[campo]; ok {
		return ops
	}
	return operadores
}

// semValor são os operadores que não comparam com o valor.
func semValor(operador string) bool { return operador == opVazio || operador == opVencido }

// motivoDoValor confere o valor da condição de tarefa que tem forma fechada; vazio é valor válido.
func motivoDoValor(c Condicao) string {
	switch {
	case semValor(c.Operador):
		return ""
	case c.Operador == opProximosDias:
		if n, err := strconv.Atoi(c.Valor); err != nil || n < 1 || n > maxDias {
			return "o número de dias vai de 1 a 365"
		}
	case c.Campo == "status" || c.Campo == "responsavel" || c.Campo == "tag":
		var id pgtype.UUID
		if id.Scan(c.Valor) != nil {
			return "escolha " + c.Campo + " da lista"
		}
	case valoresFechados[c.Campo] != nil && !slices.Contains(valoresFechados[c.Campo], c.Valor):
		return c.Campo + " não aceita o valor " + c.Valor
	}
	return ""
}

// alvoTarefa é o que as condições de tarefa olham: a tarefa lida na hora, a fonte do fato e o relógio do disparo.
type alvoTarefa struct {
	t     tarefa.AlvoTarefa
	fonte string
	agora time.Time
}

// casaTarefa compara a condição com a tarefa; e/nao_e nas listas é ter ou não o id.
func casaTarefa(c Condicao, a alvoTarefa) bool {
	switch c.Campo {
	case "responsavel":
		return casaIDs(c, a.t.Responsaveis)
	case "tag":
		return casaIDs(c, a.t.Tags)
	case "prazo":
		return casaPrazo(c, a.t.Prazo, a.agora)
	case "nome":
		return strings.Contains(strings.ToLower(a.t.Nome), strings.ToLower(c.Valor))
	case "tipo":
		// O valor é o tipo do ClickNM (id) ou o tipo antigo (tarefa, reuniao…).
		igual := strings.EqualFold(a.t.Tipo, c.Valor) || (a.t.TipoID.Valid && a.t.TipoID.String() == c.Valor)
		return igual == (c.Operador == "e")
	}
	valor := map[string]string{"status": idTexto(a.t.StatusID), "grupo": a.t.Grupo, "prioridade": a.t.Prioridade, "criada_via": a.fonte}[c.Campo]
	return strings.EqualFold(valor, c.Valor) == (c.Operador == "e")
}

func idTexto(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return id.String()
}

func casaIDs(c Condicao, ids []pgtype.UUID) bool {
	if c.Operador == opVazio {
		return len(ids) == 0
	}
	tem := slices.ContainsFunc(ids, func(id pgtype.UUID) bool { return strings.EqualFold(idTexto(id), c.Valor) })
	return tem == (c.Operador == "e")
}

func casaPrazo(c Condicao, prazo pgtype.Timestamptz, agora time.Time) bool {
	switch c.Operador {
	case opVazio:
		return !prazo.Valid
	case opVencido:
		return prazo.Valid && prazo.Time.Before(agora)
	}
	n, _ := strconv.Atoi(c.Valor)
	return prazo.Valid && !prazo.Time.Before(agora) && !prazo.Time.After(agora.AddDate(0, 0, n))
}

// passaTarefa: todos os itens valem juntos e o grupo casa por uma das condições, como na conversa.
func passaTarefa(condicoes []ItemCondicao, a alvoTarefa) bool {
	for _, item := range condicoes {
		if !slices.ContainsFunc(item.folhas(), func(c Condicao) bool { return casaTarefa(c, a) }) {
			return false
		}
	}
	return true
}
