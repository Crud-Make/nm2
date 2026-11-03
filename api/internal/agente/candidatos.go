package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
)

// Ferramentas de /v1/candidatos (spec 048 parte a, x-agente). Decidir assinatura ou candidato não é do agente.
const (
	ferramentaListarCandidatos   = "listar_candidatos"
	ferramentaCadastrarCandidato = "cadastrar_candidato"
	ferramentaVerCandidato       = "ver_candidato"
)

var listarCandidatos = ia.Ferramenta{
	Nome: ferramentaListarCandidatos, Descricao: "Lista os candidatos a vaga, com filtro de status e busca por nome ou vaga",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{` +
		`"status":{"type":"string","enum":["registrado","agendado","entrevistado","aprovado","rejeitado"]},` +
		`"busca":{"type":"string","maxLength":100},"pagina":{"type":"integer","minimum":1}}}`),
}

var cadastrarCandidato = ia.Ferramenta{
	Nome:      ferramentaCadastrarCandidato,
	Descricao: "Cadastra quem pediu vaga pelo WhatsApp (nome, vaga, WhatsApp) e devolve o link para enviar a foto do nome e da assinatura",
	Esquema: json.RawMessage(`{"type":"object","required":["nome","vaga","whatsapp"],"additionalProperties":false,` +
		`"properties":{"nome":{"type":"string"},"vaga":{"type":"string"},"whatsapp":{"type":"string"},` +
		`"email":{"type":"string"},"notas":{"type":"string"}}}`),
}

var verCandidato = ia.Ferramenta{
	Nome: ferramentaVerCandidato, Descricao: "Mostra o candidato e a análise da assinatura feita pela IA",
	Esquema: json.RawMessage(`{"type":"object","required":["id"],"additionalProperties":false,` +
		`"properties":{"id":{"type":"string","format":"uuid"}}}`),
}

// chamarCandidatos usa o tenant da conversa; no ensaio não grava.
func (t *Turno) chamarCandidatos(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if t.Recrutamento == nil {
		return recusa("Recrutamento indisponível agora."), nil
	}
	switch c.Nome {
	case ferramentaListarCandidatos:
		var in struct {
			Status, Busca string
			Pagina        int
		}
		if json.Unmarshal(c.Entrada, &in) != nil {
			return recusa("Filtro inválido."), nil
		}
		itens, err := t.Recrutamento.Listar(ctx, e.tenant, in.Status, in.Busca, min(max(in.Pagina, 1), 10000))
		if err != nil {
			slog.WarnContext(ctx, "agente: listar candidatos", "erro", err)
			return recusa("Não deu para ler os candidatos agora."), nil
		}
		return emJSON(map[string]any{"itens": itens})
	case ferramentaVerCandidato:
		var in struct{ ID string }
		var id pgtype.UUID
		if json.Unmarshal(c.Entrada, &in) != nil || id.Scan(in.ID) != nil {
			return recusa("Candidato não encontrado."), nil
		}
		d, err := t.Recrutamento.Ver(ctx, e.tenant, id)
		return resultadoCandidato(ctx, d, err)
	}
	return t.cadastrarCandidato(ctx, e, c.Entrada)
}

func (t *Turno) cadastrarCandidato(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in recrutamento.Novo
	if json.Unmarshal(entrada, &in) != nil {
		return recusa("Informe nome, vaga e WhatsApp."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"link": "/interview/ensaio"})
	}
	// Sem usuário: criado_por fica vazio, que é o agente.
	c, err := t.Recrutamento.Cadastrar(ctx, sessao.Identidade{TenantID: e.tenant}, in)
	if errors.Is(err, recrutamento.ErrInvalido) {
		return recusa("Dados inválidos: nome e vaga obrigatórios e WhatsApp do Brasil com DDD."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: cadastrar candidato", "erro", err)
		return recusa("Não deu para cadastrar agora."), nil
	}
	return emJSON(c)
}

func resultadoCandidato(ctx context.Context, d recrutamento.Detalhe, err error) (ia.Resultado, error) {
	if errors.Is(err, recrutamento.ErrNaoEncontrado) {
		return recusa("Candidato não encontrado."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: ver candidato", "erro", err)
		return recusa("Não deu para ler o candidato agora."), nil
	}
	return emJSON(d)
}
