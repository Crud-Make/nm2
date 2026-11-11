package agente

import (
	"context"
	_ "embed" // a regra de trocar de agente vem no binário
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// ferramentaTrocarAgente é a rota POST /v1/conversas/{id}/trocar-agente, com o nome e a descrição do contrato.
const ferramentaTrocarAgente = "trocar_de_agente"

// trocarDeAgente só entra no turno de um agente criado: o Atendimento geral não tem para quem devolver (spec 029, cenário 12).
var trocarDeAgente = ia.Ferramenta{
	Nome:      ferramentaTrocarAgente,
	Descricao: "Devolve a conversa para o sistema escolher outro agente quando o assunto não é seu",
	Esquema: json.RawMessage(`{"type":"object","required":["motivo"],"additionalProperties":false,` +
		`"properties":{"motivo":{"type":"string","minLength":1,"maxLength":500}}}`),
}

//go:embed instrucoes/criado.md
var instrucoesCriado string // completam as regras da plataforma só no turno de um agente criado (spec 029, cenário 12)

// chamarTrocar é o último elo das ferramentas do turno; outro nome, ou trocar no turno do geral, é desconhecida.
func (t *Turno) chamarTrocar(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if c.Nome != ferramentaTrocarAgente || !e.agente.Valid {
		return recusa("Ferramenta desconhecida."), nil
	}
	return t.trocarNoTurno(ctx, e, c.Entrada)
}

// trocarNoTurno solta a conversa pela mesma função da rota; o roteador escolhe na próxima mensagem do cliente.
func (t *Turno) trocarNoTurno(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ Motivo string }
	if err := json.Unmarshal(entrada, &in); err != nil {
		return recusa("Informe o motivo, até 500 caracteres."), nil
	}
	if !e.ensaio {
		err := conversa.TrocarAgente(ctx, t.Pool, e.tenant, e.conv, in.Motivo)
		if errors.Is(err, conversa.ErrMotivoInvalido) {
			return recusa("Informe o motivo, até 500 caracteres."), nil
		}
		if err != nil {
			return ia.Resultado{}, fmt.Errorf("trocar de agente: %w", err)
		}
	}
	return ok("Conversa devolvida: na próxima mensagem do cliente o sistema escolhe outro agente. " +
		"Não responda ao assunto que não é seu; se precisar, diga ao cliente que vai encaminhar."), nil
}
