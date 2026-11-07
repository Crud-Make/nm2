package tarefa

import (
	"math"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// Conversões de um campo da tarefa do ClickUp para o NM (spec 055-K, "O que importa").

// prioridadesClickUp: urgent|high|normal|low; sem prioridade fica media, o padrão da 045.
var prioridadesClickUp = map[string]string{"urgent": "urgente", "high": "alta", "normal": "media", "low": "baixa"}

func prioridadeDoClickUp(p *clickup.Prioridade) string {
	if p == nil {
		return "media"
	}
	if v, ok := prioridadesClickUp[p.Nome]; ok {
		return v
	}
	return "media"
}

// estimativaDoClickUp converte ms em minutos (1–100000), arredondando para cima; zero ou nada = sem estimativa.
func estimativaDoClickUp(ms *clickup.Numero) pgtype.Int4 {
	if ms == nil || *ms <= 0 {
		return pgtype.Int4{}
	}
	m := math.Ceil(float64(*ms) / 60000)
	return pgtype.Int4{Int32: int32(min(m, 100000)), Valid: true}
}

// pontosDoClickUp arredonda e prende em 0–1000.
func pontosDoClickUp(p *clickup.Numero) pgtype.Int4 {
	if p == nil {
		return pgtype.Int4{}
	}
	v := math.Round(float64(*p))
	return pgtype.Int4{Int32: int32(max(0, min(v, 1000))), Valid: true}
}

// horaDoClickUp lê a data em ms; nula ou zero = sem data.
func horaDoClickUp(n *clickup.Numero) pgtype.Timestamptz {
	if n == nil || *n <= 0 {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: n.Hora(), Valid: true}
}

// prazoComHoraDoClickUp: due_date_time nulo (ou sem prazo) = sem hora.
func prazoComHoraDoClickUp(t clickup.Tarefa) pgtype.Bool {
	if t.Prazo == nil || *t.Prazo <= 0 {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: t.PrazoComHora != nil && *t.PrazoComHora, Valid: true}
}

// datasDoClickUp: início depois do prazo quebra o CHECK da 0135; o início sai e a tarefa entra.
func datasDoClickUp(t clickup.Tarefa) (inicio, prazo pgtype.Timestamptz) {
	inicio, prazo = horaDoClickUp(t.Inicio), horaDoClickUp(t.Prazo)
	if inicio.Valid && prazo.Valid && inicio.Time.After(prazo.Time) {
		inicio = pgtype.Timestamptz{}
	}
	return inicio, prazo
}

// nomeDaTarefa limpa o nome para a coluna descricao (1–500).
func nomeDaTarefa(nome string) string {
	nome = strings.TrimSpace(strings.ReplaceAll(nome, "\x00", ""))
	if nome == "" {
		return "(sem nome)"
	}
	nome, _ = cortarRunas(nome, 500)
	return nome
}

// textoDoComentario: sem autor na equipe, o texto começa com "(do ClickUp: Nome)"; cabe em 1–10000.
func textoDoComentario(c clickup.Comentario, comPar bool) string {
	texto := strings.TrimSpace(strings.ReplaceAll(c.Texto, "\x00", ""))
	if !comPar {
		texto = strings.TrimSpace("(do ClickUp: " + c.Autor.Nome + ") " + texto)
	}
	if texto == "" {
		texto = "(comentário vazio no ClickUp)"
	}
	texto, _ = cortarRunas(texto, textoComentarioMax)
	return texto
}

// esperaDaDependencia devolve quem espera por quem: type 0 = task_id espera depends_on; 1 = task_id bloqueia.
func esperaDaDependencia(d clickup.Dependencia) (espera, esperaPor string, ok bool) {
	switch d.Tipo {
	case clickup.DependenciaEspera:
		return d.TarefaID, d.DependeDe, true
	case clickup.DependenciaBloqueia:
		return d.DependeDe, d.TarefaID, true
	}
	return "", "", false
}

// emailChave é o e-mail como a equipe o guarda (minúsculas, sem espaço).
func emailChave(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
