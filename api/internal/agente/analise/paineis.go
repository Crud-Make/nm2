package analise

import (
	"context"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// diasDosPrazos é até onde os painéis levam o prazo de processo: cobre a semana inteira a partir de qualquer dia dela.
const diasDosPrazos = 7

// rotulado é o painel como o modelo o lê. Na tela, quem diz o que cada número conta é o título do cartão; aqui, é a regra.
type rotulado struct {
	Regra            string                 `json:"regra"`
	PrazosDeProcesso *processos.PrazosLidos `json:"prazosDeProcesso,omitempty"`
	Painel           any                    `json:"painel"`
}

var regras = map[string]string{
	VerPainelEmpresarial.Nome: "aConferir traz só os 5 comprovantes mais novos à espera de conferência, e o total deles não está aqui; " +
		"proximasParcelas traz só as 6 primeiras de hoje a 7 dias, e quantas são está somando proximosSeteDias",
	VerPainelJuridico.Nome: "prazo em contadores, prazosDuasSemanas e frases é de tarefa, e fatal é a não concluída que já venceu ou vence em até " +
		"48 h; tarefas traz as 200 criadas por último, concluídas inclusive; minhasPendentes traz as 6 criadas por último (o total é " +
		"contadores.pendentes) e avisos os 5 mais novos (o total é avisosAbertos); contadores.finalizadas, audienciasRealizadas, " +
		"peticoesPorPessoa, ranking e topColaborador são de todo o histórico, e só produtividade.porPessoa é do mês",
	VerPainelSemana.Nome: "prazos em porDia e as contagens de fazer, menos lembretes, são de tarefa, e fatal é a não concluída que já venceu ou " +
		"vence em até 48 h; fazer.tarefas traz até 6 (quantas são está em fazer.hoje e fazer.atrasadas); audiencias.proximas traz até 6, " +
		"de agora a domingo, e audiencias.total conta a semana inteira",
	LerResumoDoDia.Nome: "itens.prazos conta tarefas não concluídas que já venceram ou vencem em até 48 h, e elas já estão em itens.tarefas",
}

// rotular devolve o painel com a regra dele e, onde prazo é só de tarefa, com os prazos de processo da semana.
func (a *Agente) rotular(ctx context.Context, nome string, p equipe.Pedido, v any, err error, frase string) ia.Resultado {
	out := rotulado{Regra: regras[nome], Painel: v}
	if err == nil && nome != VerPainelEmpresarial.Nome {
		var ps processos.PrazosLidos
		ps, err = processos.LerPrazos(ctx, a.pool, p.Quem.TenantID, p.Agora, processo.HojeSP(p.Agora).AddDate(0, 0, diasDosPrazos))
		out.PrazosDeProcesso = &ps
	}
	return equipe.DevolverConteudo(ctx, nome, p.Quem.TenantID, "painéis do escritório", out, err, frase)
}
