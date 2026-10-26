package agente

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Spec 022, cenários 12 a 16: a consulta à base de conhecimento entra no turno só quando o agente tem material.
const (
	ferramentaConhecimento = "consultar_conhecimento"
	limiteConhecimento     = 5
	semConhecimento        = "A consulta ao material não respondeu; responda com o que já sabe e não invente fatos."
	semResultado           = "Nada no material sobre isso; diga ao cliente que vai confirmar e não chute."
)

// Trecho é o que o modelo recebe de cada acerto: texto, nota e nome da fonte, nunca id interno (cenário 15).
type Trecho struct {
	Conteudo string  `json:"conteudo"`
	Nota     float64 `json:"nota"`
	Fonte    string  `json:"fonte"`
}

// Conhecimento é a base do escritório como o turno a usa; o main liga o módulo conhecimento.
type Conhecimento interface {
	TemFontes(ctx context.Context, tenant pgtype.UUID, papel string) (bool, error)
	Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int) ([]Trecho, error)
}

var consultarConhecimento = ia.Ferramenta{
	Nome: ferramentaConhecimento,
	Descricao: "Consulta o material do escritório antes de responder dúvida de fato; " +
		"sem resultado, diga que vai confirmar e nunca chute",
	Esquema: json.RawMessage(`{"type":"object","required":["pergunta"],"additionalProperties":false,` +
		`"properties":{"pergunta":{"type":"string","minLength":1,"maxLength":1000}}}`),
}

// ferramentasDoTurno: sem material (ou sem saber), a lista não muda (cenário 12).
func (t *Turno) ferramentasDoTurno(ctx context.Context, e *execucao) []ia.Ferramenta {
	if t.Conhecimento == nil {
		return ferramentas
	}
	tem, err := t.Conhecimento.TemFontes(ctx, e.tenant, PapelAtendimento)
	if err != nil {
		slog.WarnContext(ctx, "agente: ler fontes do conhecimento", "erro", err)
	}
	if !tem {
		return ferramentas
	}
	return append(append([]ia.Ferramenta(nil), ferramentas...), consultarConhecimento)
}

// consultar: falha ou falta de chave vira orientação ao modelo, nunca erro do turno; a pergunta não vai ao log.
func (t *Turno) consultar(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Pergunta string }
	if err := json.Unmarshal(entrada, &in); err != nil || in.Pergunta == "" || len([]rune(in.Pergunta)) > 1000 {
		return recusa("Informe a pergunta, até 1000 caracteres."), nil
	}
	if t.Conhecimento == nil {
		return recusa(semConhecimento), nil
	}
	trechos, err := t.Conhecimento.Buscar(ctx, e.tenant, PapelAtendimento, in.Pergunta, limiteConhecimento)
	if err != nil {
		slog.WarnContext(ctx, "agente: consultar conhecimento", "erro", err)
		return recusa(semConhecimento), nil
	}
	if len(trechos) == 0 {
		return ok(semResultado), nil
	}
	return emJSON(trechos)
}
