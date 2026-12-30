package acervo

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// ValidarFragmentos compara o original de cada fonte com os fragmentos gravados (spec 091, "Correção e validação").
var ValidarFragmentos = ia.Ferramenta{
	Nivel: 1,
	Nome:  "validar_fragmentos",
	Descricao: "Valida automaticamente os fragmentos do acervo contra o original de cada fonte: o ID do cabeçalho [Tarefa x] " +
		"bate com a tarefa gravada, o texto do fragmento existe no original, nenhum fragmento traz o ID de outra tarefa " +
		"(mistura de tarefas e de clientes), toda tarefa do original tem fragmento, o título bate com a tarefa importada do " +
		"ClickUp e o mesmo conteúdo não se repete entre fontes (duplicidades). Devolve os totais, a conta por fonte e " +
		"até 50 exemplos (fonte, parte, tarefa, IDs estranhos, última linha), nunca credencial; parcial=true se passou do " +
		"tempo. Sem arquivo: todas as fontes com tarefa e as do Drive; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{
		"arquivo":{"type":"string","maxLength":500,"description":"trecho do nome da fonte, ex. espacos/12/006.md (vazio: todo o acervo)"}}}`),
}

// ValidarBase valida os fragmentos do tenant, filtrando pelo trecho do nome da fonte.
type ValidarBase func(ctx context.Context, tenant pgtype.UUID, arquivo string) (any, error)

// ComValidacao liga validar_fragmentos.
func (a *Agente) ComValidacao(f ValidarBase) *Agente { a.validacao = f; return a }

// chamarValidacao roda validar_fragmentos com o prazo do chat; ok diz se a conta veio.
func (a *Agente) chamarValidacao(ctx context.Context, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	var e struct{ Arquivo string }
	if json.Unmarshal(c.Entrada, &e) != nil || utf8.RuneCountInString(e.Arquivo) > 500 {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o nome do arquivo, até 500 caracteres, ou nada para o acervo todo."), false
	}
	ctx, cancelar := context.WithTimeout(ctx, limiteAuditoria)
	defer cancelar()
	r, err := a.validacao(ctx, t, strings.TrimSpace(e.Arquivo))
	return equipe.DevolverConteudo(ctx, c.Nome, t, "fragmentos do acervo", r, err, "Não consegui validar os fragmentos agora; diga isso à pessoa."), err == nil
}

// chamarConferencia roda as ferramentas de conferência e as leituras do NM ligadas; tratada diz se a chamada era delas.
func (a *Agente) chamarConferencia(ctx context.Context, c ia.Chamada, p equipe.Pedido) (r ia.Resultado, ok, tratada bool) {
	switch {
	case a.auditoria != nil && c.Nome == AuditarAcervo.Nome:
		r, ok = a.chamarAuditoriaAcervo(ctx, c, p)
	case a.validacao != nil && c.Nome == ValidarFragmentos.Nome:
		r, ok = a.chamarValidacao(ctx, c, p)
	case a.tarefaPorID != nil && c.Nome == VerTarefaClickUp.Nome:
		r, ok = chamarVerTarefa(ctx, a.tarefaPorID, c, p)
	case a.historico != nil && c.Nome == VerHistoricoDoCliente.Nome:
		r, ok = chamarVerHistorico(ctx, a.historico, c, p)
	default:
		return r, false, false
	}
	return r, ok, true
}

// comConferencia acrescenta as ferramentas de conferência e as leituras do NM ligadas; o histórico do cliente pede mais rodadas.
func (a *Agente) comConferencia(fs []ia.Ferramenta, passos int) ([]ia.Ferramenta, int) {
	if a.auditoria != nil {
		fs = append(fs, AuditarAcervo)
	}
	if a.validacao != nil {
		fs = append(fs, ValidarFragmentos)
	}
	if a.tarefaPorID != nil {
		fs = append(fs, VerTarefaClickUp)
	}
	if a.historico != nil {
		fs, passos = append(fs, VerHistoricoDoCliente), max(passos, passosNoNM)
	}
	return fs, passos
}
