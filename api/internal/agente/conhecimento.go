package agente

import (
	"context"
	_ "embed" // as regras de uso do material vêm no binário
	"encoding/json"
	"log/slog"
	"slices"
	"unicode/utf8"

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
	Mencao   bool    `json:"-"` // só cita o ID do ClickUp da pergunta, dentro de outra tarefa (spec 091); fora do contrato
	// Situacao é a da fonte em frase ("histórica, valeu até 10/03/2026"), só na busca da equipe (spec 106); fora do contrato.
	Situacao string `json:"-"`
}

// Conhecimento é a base do escritório como o turno a usa; no ensaio, Buscar não grava nem emite evento (027, cenário 9).
type Conhecimento interface {
	TemFontes(ctx context.Context, tenant pgtype.UUID, papel string) (bool, error)
	Buscar(ctx context.Context, tenant pgtype.UUID, papel, pergunta string, limite int, ensaio bool) ([]Trecho, error)
}

var consultarConhecimento = ia.Ferramenta{
	Nome: ferramentaConhecimento,
	Descricao: "Consulta o material do escritório antes de responder dúvida de fato; " +
		"sem resultado, diga que vai confirmar e nunca chute",
	Esquema: json.RawMessage(`{"type":"object","required":["pergunta"],"additionalProperties":false,` +
		`"properties":{"pergunta":{"type":"string","minLength":1,"maxLength":1000}}}`),
}

//go:embed instrucoes/material.md
var instrucoesMaterial string // completam as regras da plataforma só quando há material (spec 027, cenário 1)

// temMaterial: sem material (ou sem saber), nem a ferramenta nem a regra entram no turno (022, cenário 12; 027, cenário 1).
func (t *Turno) temMaterial(ctx context.Context, e *execucao) bool {
	if t.Conhecimento == nil {
		return false
	}
	tem, err := t.Conhecimento.TemFontes(ctx, e.tenant, e.chave())
	if err != nil {
		slog.WarnContext(ctx, "agente: ler fontes do conhecimento", "erro", err)
	}
	return tem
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
	trechos, err := t.Conhecimento.Buscar(ctx, e.tenant, e.chave(), in.Pergunta, limiteConhecimento, e.ensaio)
	if err != nil {
		slog.WarnContext(ctx, "agente: consultar conhecimento", "erro", err)
		return recusa(semConhecimento), nil
	}
	if len(trechos) == 0 {
		return ok(semResultado), nil
	}
	e.guardarMaterial(trechos)
	return emJSON(trechos)
}

// tetoMaterial: ~1.500 tokens de trechos seguram o custo do classificador por envio dentro do teto da spec 023.
const tetoMaterial = 6000

// guardarMaterial junta os trechos do turno para o veto de promessa, sem repetir e até tetoMaterial caracteres.
func (e *execucao) guardarMaterial(trechos []Trecho) {
	total := 0
	for _, m := range e.material {
		total += utf8.RuneCountInString(m)
	}
	for _, tr := range trechos {
		n := utf8.RuneCountInString(tr.Conteudo)
		if slices.Contains(e.material, tr.Conteudo) || total+n > tetoMaterial {
			continue
		}
		e.material = append(e.material, tr.Conteudo)
		total += n
	}
}
