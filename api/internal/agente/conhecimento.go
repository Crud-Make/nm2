package agente

import (
	"context"
	_ "embed" // as regras de uso do material vêm no binário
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
// Buscar com EmEnsaio(ctx) busca sem gravar a consulta nem emitir o evento (spec 027, cenário 9).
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

// instrucoesMaterial completam as regras da plataforma só quando o escritório tem material (spec 027, cenário 1).
//
//go:embed instrucoes/material.md
var instrucoesMaterial string

// temMaterial: sem material (ou sem saber), nem a ferramenta nem a regra entram no turno (022, cenário 12; 027, cenário 1).
func (t *Turno) temMaterial(ctx context.Context, e *execucao) bool {
	if t.Conhecimento == nil {
		return false
	}
	tem, err := t.Conhecimento.TemFontes(ctx, e.tenant, PapelAtendimento)
	if err != nil {
		slog.WarnContext(ctx, "agente: ler fontes do conhecimento", "erro", err)
	}
	return tem
}

// chaveEnsaio marca no contexto a busca do Testar; a chave é privada e só ComEnsaio a põe.
type chaveEnsaio struct{}

// ComEnsaio marca a busca como do Testar da tela Agente.
func ComEnsaio(ctx context.Context) context.Context {
	return context.WithValue(ctx, chaveEnsaio{}, true)
}

// EmEnsaio diz se a busca vem do Testar da tela Agente, que não grava consulta nem emite evento (spec 027, cenário 9).
func EmEnsaio(ctx context.Context) bool {
	ensaio, _ := ctx.Value(chaveEnsaio{}).(bool)
	return ensaio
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
	if e.ensaio {
		ctx = ComEnsaio(ctx)
	}
	trechos, err := t.Conhecimento.Buscar(ctx, e.tenant, PapelAtendimento, in.Pergunta, limiteConhecimento)
	if err != nil {
		slog.WarnContext(ctx, "agente: consultar conhecimento", "erro", err)
		return recusa(semConhecimento), nil
	}
	if len(trechos) == 0 {
		return ok(semResultado), nil
	}
	for _, tr := range trechos {
		e.material = append(e.material, tr.Conteudo)
	}
	return emJSON(trechos)
}
