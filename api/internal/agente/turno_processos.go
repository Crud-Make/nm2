package agente

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Spec 026, parte D: a consulta do andamento pelo cliente, presa à conversa do turno; o CPF nunca vai ao log.
const (
	ferramentaConfirmarCPF = "confirmar_cpf"
	ferramentaProcessos    = "consultar_processos"
	cpfMaximo              = 20
	pedirCPF               = "Peça o CPF ao cliente e chame confirmar_cpf com o que ele digitar."
	cpfNaoConfere          = "O CPF não confere. Peça ao cliente para conferir e digitar de novo; " +
		"não diga qual dígito errou nem repita o CPF."
	cpfConfirmado = "CPF confirmado. Chame consultar_processos."
	// noEnsaio é o que as duas ferramentas devolvem no teste da tela: não há cliente real (cenário 19).
	noEnsaio = "Teste da tela: não há cliente real. Aqui você pediria o CPF ao cliente antes de consultar o processo."
	passada  = "Conversa passada à equipe."
)

// Passagens da consulta (cenários 13, 14, 18 e falha 21); o texto vai à Central e escolhe o aviso ao cliente.
var (
	fimCPFNaoConfere  = motivo{"cpf_nao_confere", "CPF não confere"}
	fimSemCPF         = motivo{"sem_cpf", "Pediu o andamento; sem CPF no cadastro"}
	fimSemProcesso    = motivo{"sem_processo", "Pediu o andamento; contato sem processo ligado"}
	fimSegredo        = motivo{"segredo_justica", "Pediu o andamento; processo em segredo de justiça"}
	fimConsultaFalhou = motivo{"consulta_processo_falhou", motivoFalhou}
)

var confirmarCPF = ia.Ferramenta{
	Nome: ferramentaConfirmarCPF, Descricao: "Confere o CPF que o cliente informou antes de falar do processo dele",
	Esquema: json.RawMessage(`{"type":"object","required":["cpf"],"additionalProperties":false,` +
		`"properties":{"cpf":{"type":"string","minLength":1,"maxLength":20}}}`),
}

var consultarProcessos = ia.Ferramenta{
	Nome: ferramentaProcessos, Descricao: "Lê o andamento dos processos do cliente desta conversa, depois do CPF confirmado",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// confirmar: a 3ª errada do dia e o contato sem CPF passam ao advogado; falha técnica também (falha 21).
func (t *Turno) confirmar(ctx context.Context, e *execucao, entrada json.RawMessage) (ia.Resultado, error) {
	var in struct{ CPF string }
	if err := json.Unmarshal(entrada, &in); err != nil || in.CPF == "" || len(in.CPF) > cpfMaximo {
		return recusa("Informe o CPF que o cliente digitou, até 20 caracteres."), nil
	}
	if e.ensaio {
		return ok(noEnsaio), nil
	}
	resultado, err := conversa.ConfirmarCPF(ctx, t.Pool, t.ChaveCPF, e.tenant, e.conv, in.CPF)
	switch {
	case err != nil:
		slog.WarnContext(ctx, "agente: confirmar cpf", "erro", err)
		return ok(passada), t.passar(ctx, e, fimConsultaFalhou)
	case resultado == conversa.CPFConfirmado:
		return ok(cpfConfirmado), nil
	case resultado == conversa.CPFNaoConfere:
		return ok(cpfNaoConfere), nil
	case resultado == conversa.CPFSemCadastro:
		return ok(passada), t.passar(ctx, e, fimSemCPF)
	}
	return ok(passada), t.passar(ctx, e, fimCPFNaoConfere)
}

// consultarAndamento devolve ao modelo só o que o cliente pode saber (cenário 15); o resto passa ao advogado.
func (t *Turno) consultarAndamento(ctx context.Context, e *execucao) (ia.Resultado, error) {
	if e.ensaio {
		return ok(noEnsaio), nil
	}
	c, err := processo.Consultar(ctx, t.Pool, e.tenant, e.conv)
	switch {
	case err != nil:
		slog.WarnContext(ctx, "agente: consultar processos", "erro", err)
		return ok(passada), t.passar(ctx, e, fimConsultaFalhou)
	case c.Ligados == 0:
		return ok(passada), t.passar(ctx, e, fimSemProcesso)
	case !c.Confirmado:
		return ok(pedirCPF), nil
	case len(c.Itens) == 0:
		return ok(passada), t.passar(ctx, e, fimSegredo)
	}
	return emJSON(c.Itens)
}
