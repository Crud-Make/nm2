package agente

import (
	"context"
	_ "embed" // a regra Q3 da spec 054 vem no binário
	"encoding/json"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Spec 054: o acervo de legislação da plataforma entra no turno ao lado do material do escritório.
const (
	ferramentaLegislacao = "buscar_legislacao"
	limiteLegislacao     = 5
	// FraseDaConsulta fecha toda resposta que usa um artigo (spec 054, item 4, Q3).
	FraseDaConsulta = "o advogado confirma o seu caso na consulta"
	semLegislacao   = "A consulta à legislação não respondeu; não cite lei e ofereça a consulta com o advogado."
	semArtigo       = "Nenhum artigo do acervo sobre isso. Não cite norma nem artigo; ofereça a consulta com o advogado."
)

// ArtigoLei é o que o modelo recebe de cada artigo: norma, artigo, texto e a fonte oficial (spec 054, "API").
type ArtigoLei struct {
	Norma    string `json:"norma"`
	Artigo   string `json:"artigo"`
	Texto    string `json:"texto"`
	URLFonte string `json:"urlFonte"`
}

// Legislacao é o acervo da plataforma como o turno o usa; no ensaio não publica evento (spec 027, cenário 9).
type Legislacao interface {
	Buscar(ctx context.Context, tenant pgtype.UUID, pergunta, norma string, limite int, ensaio bool) ([]ArtigoLei, error)
}

var buscarLegislacao = ia.Ferramenta{
	Nome: ferramentaLegislacao,
	Descricao: "Busca na legislação oficial (Planalto) até 5 artigos sobre a pergunta do cliente; informe só de forma geral, " +
		"cite norma e artigo devolvidos e nunca dê parecer do caso",
	Esquema: json.RawMessage(`{"type":"object","required":["pergunta"],"additionalProperties":false,"properties":{` +
		`"pergunta":{"type":"string","minLength":4,"maxLength":1000},"norma":{"type":"string","maxLength":40}}}`),
}

//go:embed instrucoes/legislacao.md
var instrucoesLegislacao string

// consultarFonte separa as duas consultas de leitura: o material do escritório e a lei da plataforma.
func (t *Turno) consultarFonte(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if c.Nome == ferramentaLegislacao {
		return t.consultarLegislacao(ctx, e, c.Entrada)
	}
	return t.consultar(ctx, e, c.Entrada)
}

// consultarLegislacao: falha vira orientação ao modelo, nunca erro do turno; a pergunta não vai ao log.
func (t *Turno) consultarLegislacao(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Pergunta, Norma string }
	if err := json.Unmarshal(entrada, &in); err != nil || len([]rune(in.Pergunta)) < 4 || len([]rune(in.Pergunta)) > 1000 || len([]rune(in.Norma)) > 40 {
		return recusa("Informe a pergunta, de 4 a 1000 caracteres, e a norma (opcional) pelo apelido."), nil
	}
	if t.Legislacao == nil {
		return recusa(semLegislacao), nil
	}
	artigos, err := t.Legislacao.Buscar(ctx, e.tenant, in.Pergunta, in.Norma, limiteLegislacao, e.ensaio)
	if err != nil {
		slog.WarnContext(ctx, "agente: buscar legislação", "erro", err)
		return recusa(semLegislacao), nil
	}
	if len(artigos) == 0 {
		return ok(semArtigo), nil
	}
	return emJSON(artigos)
}
