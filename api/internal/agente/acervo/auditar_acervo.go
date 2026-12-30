package acervo

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AuditarAcervo é a auditoria da base inteira do escritório (spec 091, item 8): só leitura, só contagens.
var AuditarAcervo = ia.Ferramenta{
	Nivel: 1,
	Nome:  "auditar_acervo",
	Descricao: "Audita a base do acervo do escritório: fontes por estado, total de trechos, trechos ligados a tarefa do ClickUp, " +
		"tarefas distintas e quantas batem com tarefas importadas no NM, trechos que ainda têm valor de credencial (só a conta " +
		"e o nome da fonte, nunca o valor) e fontes internas ligadas a agente de atendimento externo (tem de ser 0); só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{}}`),
}

// AuditarBase devolve a auditoria do tenant, já sem nenhum valor de credencial.
type AuditarBase func(ctx context.Context, tenant pgtype.UUID) (any, error)

// ComAuditoria liga auditar_acervo.
func (a *Agente) ComAuditoria(f AuditarBase) *Agente { a.auditoria = f; return a }

// chamarAuditoriaAcervo roda auditar_acervo; ok diz se a conta veio (conta como material achado).
func (a *Agente) chamarAuditoriaAcervo(ctx context.Context, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	if p.Quem.Papel != sessao.Admin { // a auditoria é do acervo inteiro, com nomes de fontes de toda área (spec 092, regra 1)
		equipe.Negar(ctx, c.Nome, equipe.MotivoSemAcesso, nil)
		return ia.Resultado{Conteudo: "Sem acesso: a auditoria do acervo inteiro é só da direção.", Erro: true}, false
	}
	r, err := a.auditoria(ctx, t)
	return equipe.DevolverConteudo(ctx, c.Nome, t, "auditoria do acervo", r, err, "Não consegui auditar o acervo agora; diga isso à pessoa."), err == nil
}
