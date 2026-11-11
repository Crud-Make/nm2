package chat

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
)

// Limites do corpo de grupo e canal (itens 7 e 8); o CHECK da 0081 repete nome e descrição.
const (
	maxNome          = 120
	maxDescricao     = 2000
	maxParticipantes = 200
)

var prioridades = map[string]bool{"normal": true, "importante": true, "urgente": true}

// Nova é o grupo ou canal já conferido; Participantes não inclui quem cria.
type Nova struct {
	Tipo, Nome, Descricao, Prioridade string
	Publico                           bool
	Participantes                     []pgtype.UUID
	ClienteID, ProcessoID             pgtype.UUID
	EncerraEm                         pgtype.Timestamptz
}

type corpoNova struct {
	Tipo          string   `json:"tipo"`
	Nome          string   `json:"nome"`
	Descricao     *string  `json:"descricao"`
	Participantes []string `json:"participantes"`
	Prioridade    *string  `json:"prioridade"`
	EncerraEm     *string  `json:"encerraEm"`
	ClienteID     *string  `json:"clienteId"`
	ProcessoID    *string  `json:"processoId"`
	Publico       *bool    `json:"publico"`
}

// formato devolve false (400) para id fora do formato; as regras ficam em regras.
func (c corpoNova) formato(eu pgtype.UUID) (Nova, bool) {
	n := Nova{Tipo: c.Tipo, Nome: strings.TrimSpace(c.Nome), Prioridade: "normal", Publico: c.Publico == nil || *c.Publico}
	vistos := map[pgtype.UUID]bool{eu: true}
	for _, s := range c.Participantes {
		var id pgtype.UUID
		if id.Scan(s) != nil {
			return n, false
		}
		if !vistos[id] {
			vistos[id] = true
			n.Participantes = append(n.Participantes, id)
		}
	}
	ok := uuidOpcional(c.ClienteID, &n.ClienteID) && uuidOpcional(c.ProcessoID, &n.ProcessoID)
	if c.Descricao != nil {
		n.Descricao = strings.TrimSpace(*c.Descricao)
	}
	if c.Prioridade != nil {
		n.Prioridade = *c.Prioridade
	}
	return n, ok
}

// regras devolve o título do 422 ou vazio; agora entra para conferir o encerramento no futuro.
func (c corpoNova) regras(n *Nova, agora time.Time) string {
	if titulo := n.comum(); titulo != "" {
		return titulo
	}
	if titulo := c.doTipo(n); titulo != "" {
		return titulo
	}
	if c.EncerraEm == nil {
		return ""
	}
	t, err := time.Parse(time.RFC3339, *c.EncerraEm)
	if err != nil || !t.After(agora) {
		return "Encerramento deve ser uma data futura"
	}
	n.EncerraEm = pgtype.Timestamptz{Time: t, Valid: true}
	return ""
}

// comum confere o que vale para grupo e canal.
func (n *Nova) comum() string {
	switch {
	case n.Tipo != "grupo" && n.Tipo != "canal":
		return "Tipo deve ser grupo ou canal"
	case n.Nome == "" || utf8.RuneCountInString(n.Nome) > maxNome || temNUL(n.Nome):
		return "Nome é obrigatório e vai até 120 caracteres"
	case utf8.RuneCountInString(n.Descricao) > maxDescricao || temNUL(n.Descricao):
		return "Descrição vai até 2000 caracteres"
	case len(n.Participantes) > maxParticipantes:
		return "Até 200 participantes"
	case !prioridades[n.Prioridade]:
		return "Prioridade inválida"
	}
	return ""
}

// doTipo separa o que só o grupo tem (prioridade, encerramento, vínculo) do que só o canal tem (público).
func (c corpoNova) doTipo(n *Nova) string {
	if n.Tipo == "canal" {
		if c.Prioridade != nil || c.EncerraEm != nil || n.ClienteID.Valid || n.ProcessoID.Valid {
			return "Prioridade, encerramento e vínculo só valem para grupo"
		}
		return ""
	}
	if len(n.Participantes) == 0 {
		return "Escolha ao menos um participante"
	}
	if c.Publico != nil {
		return "Público e privado só valem para canal"
	}
	return ""
}

func uuidOpcional(s *string, destino *pgtype.UUID) bool {
	return s == nil || destino.Scan(*s) == nil
}

// temNUL acusa o byte 0, que o Postgres recusa em text: vira 422 na borda, não 500.
func temNUL(s string) bool { return strings.IndexByte(s, 0) >= 0 }
