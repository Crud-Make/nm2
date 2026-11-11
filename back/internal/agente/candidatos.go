package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento"
)

// Ferramenta de POST /v1/candidatos (spec 048 parte a, x-agente). O Turno fala com cliente (Thiago, 03/11): o candidato
// é sempre o contato da conversa, com o WhatsApp dela, nunca um número vindo do modelo.
const ferramentaCadastrarCandidato = "cadastrar_candidato"

var cadastrarCandidato = ia.Ferramenta{
	Nome: ferramentaCadastrarCandidato,
	Descricao: "Cadastra o contato da conversa que pediu vaga (nome e vaga; o WhatsApp é o da conversa) e devolve " +
		"o link para enviar a foto do nome e da assinatura",
	Esquema: json.RawMessage(`{"type":"object","required":["nome","vaga"],"additionalProperties":false,` +
		`"properties":{"nome":{"type":"string"},"vaga":{"type":"string"},"email":{"type":"string"},"notas":{"type":"string"}}}`),
}

// cadastrarCandidato usa o tenant e o telefone da conversa; no ensaio não grava.
func (t *Turno) cadastrarCandidato(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	if t.Recrutamento == nil {
		return recusa("Recrutamento indisponível agora."), nil
	}
	var in struct{ Nome, Vaga, Email, Notas string }
	if json.Unmarshal(entrada, &in) != nil {
		return recusa("Informe nome e vaga."), nil
	}
	if e.c.ContatoWhatsapp == "" {
		return recusa("Esta conversa não tem WhatsApp; o cadastro de candidato é pelo WhatsApp."), nil
	}
	if e.ensaio {
		return emJSON(map[string]string{"link": "/interview/ensaio"})
	}
	// Sem usuário: criado_por fica vazio, que é o agente.
	c, err := t.Recrutamento.Cadastrar(ctx, sessao.Identidade{TenantID: e.tenant}, recrutamento.Novo{
		Nome: in.Nome, Vaga: in.Vaga, Whatsapp: e.c.ContatoWhatsapp, Email: in.Email, Notas: in.Notas,
	})
	if errors.Is(err, recrutamento.ErrInvalido) {
		return recusa("Dados inválidos: nome e vaga obrigatórios, e o WhatsApp da conversa precisa ser do Brasil."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: cadastrar candidato", "erro", err)
		return recusa("Não deu para cadastrar agora."), nil
	}
	return emJSON(c)
}
