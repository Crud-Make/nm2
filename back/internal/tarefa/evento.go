package tarefa

import (
	"net/http"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Títulos do 422 dos campos da agenda (spec 051-A).
const (
	tituloTipo    = "Tipo do evento inválido"
	tituloInicio  = "Início inválido"
	tituloDuracao = "Duração deve ser de 15 a 120 minutos"
	tituloLink    = "Link da reunião deve ter de 1 a 500 caracteres"
)

// duracaoPadrao é a do NM ONE (EventModal.tsx:48-53) quando o evento tem início e não diz a duração.
const duracaoPadrao = 30

// tiposDeEvento batem com o CHECK da 0122 (spec 051, decisão 2).
var tiposDeEvento = map[string]bool{"tarefa": true, "ligacao": true, "reuniao": true, "compromisso": true, "audiencia": true}

// Evento são os campos que fazem da tarefa um evento da agenda; tudo zero = tarefa sem hora, tipo tarefa.
type Evento struct {
	Tipo        pgtype.Text
	Inicio      pgtype.Timestamptz
	DuracaoMin  pgtype.Int4
	ContatoID   pgtype.UUID
	LinkReuniao pgtype.Text
}

type corpoEvento struct {
	Tipo        *string `json:"tipo"`
	Inicio      *string `json:"inicio"`
	DuracaoMin  *int    `json:"duracaoMin"`
	ContatoID   *string `json:"contatoId"`
	LinkReuniao *string `json:"linkReuniao"`
}

// evento confere os campos do POST; devolve o status e o título do erro (400 formato, 422 regra).
func (c corpoEvento) evento() (Evento, int, string) {
	var e Evento
	if !uuidOpcional(c.ContatoID, &e.ContatoID) {
		return e, http.StatusBadRequest, "Dados da tarefa inválidos"
	}
	if c.Tipo != nil {
		if !tiposDeEvento[*c.Tipo] {
			return e, http.StatusUnprocessableEntity, tituloTipo
		}
		e.Tipo = pgtype.Text{String: *c.Tipo, Valid: true}
	}
	if c.Inicio != nil && !prazoDe(*c.Inicio, &e.Inicio) {
		return e, http.StatusUnprocessableEntity, tituloInicio
	}
	if titulo := duracaoDe(c.DuracaoMin, &e.DuracaoMin); titulo != "" {
		return e, http.StatusUnprocessableEntity, titulo
	}
	if !e.DuracaoMin.Valid && e.Inicio.Valid {
		e.DuracaoMin = pgtype.Int4{Int32: duracaoPadrao, Valid: true}
	}
	if titulo := linkDe(c.LinkReuniao, &e.LinkReuniao); titulo != "" {
		return e, http.StatusUnprocessableEntity, titulo
	}
	return e, 0, ""
}

func duracaoDe(minutos *int, destino *pgtype.Int4) string {
	if minutos == nil {
		return ""
	}
	if *minutos < 15 || *minutos > 120 {
		return tituloDuracao
	}
	*destino = pgtype.Int4{Int32: int32(*minutos), Valid: true}
	return ""
}

func linkDe(s *string, destino *pgtype.Text) string {
	if s == nil {
		return ""
	}
	if n := utf8.RuneCountInString(*s); n < 1 || n > 500 || temNUL(*s) {
		return tituloLink
	}
	*destino = pgtype.Text{String: *s, Valid: true}
	return ""
}

// eventoDoAgente: o agente marca tarefa, ligação, reunião ou compromisso, nunca audiência (vem do processo, spec 051,
// Agente integrado), e a duração fica entre 15 e 120 min.
func eventoDoAgente(e Evento) bool {
	if e.Tipo.Valid && (!tiposDeEvento[e.Tipo.String] || e.Tipo.String == "audiencia") {
		return false
	}
	return !e.DuracaoMin.Valid || (e.DuracaoMin.Int32 >= 15 && e.DuracaoMin.Int32 <= 120)
}

// comEvento põe os campos da agenda na gravação.
func comEvento(p *db.CriarTarefaParams, e Evento) {
	p.Tipo, p.Inicio, p.DuracaoMin, p.ContatoID, p.LinkReuniao = e.Tipo, e.Inicio, e.DuracaoMin, e.ContatoID, e.LinkReuniao
}

// corpoEditarEvento separa ausente de null em início, contato e link (o PATCH limpa com null).
type corpoEditarEvento struct {
	Tipo        *string  `json:"tipo"`
	Inicio      opcional `json:"inicio"`
	DuracaoMin  *int     `json:"duracaoMin"`
	ContatoID   opcional `json:"contatoId"`
	LinkReuniao opcional `json:"linkReuniao"`
}

func (c corpoEditarEvento) vazio() bool {
	return c.Tipo == nil && !c.Inicio.presente && c.DuracaoMin == nil && !c.ContatoID.presente && !c.LinkReuniao.presente
}

// aplicar põe os campos presentes na edição; devolve o status e o título do erro.
func (c corpoEditarEvento) aplicar(p *db.EditarTarefaParams) (int, string) {
	if !uuidOpcional(c.ContatoID.valor, &p.ContatoID) {
		return http.StatusBadRequest, "Dados da tarefa inválidos"
	}
	p.MudarInicio, p.MudarContato, p.MudarLink = c.Inicio.presente, c.ContatoID.presente, c.LinkReuniao.presente
	if c.Tipo != nil {
		if !tiposDeEvento[*c.Tipo] {
			return http.StatusUnprocessableEntity, tituloTipo
		}
		p.Tipo = pgtype.Text{String: *c.Tipo, Valid: true}
	}
	if c.Inicio.valor != nil && !prazoDe(*c.Inicio.valor, &p.Inicio) {
		return http.StatusUnprocessableEntity, tituloInicio
	}
	if titulo := duracaoDe(c.DuracaoMin, &p.DuracaoMin); titulo != "" {
		return http.StatusUnprocessableEntity, titulo
	}
	return http.StatusUnprocessableEntity, linkDe(c.LinkReuniao.valor, &p.LinkReuniao)
}
