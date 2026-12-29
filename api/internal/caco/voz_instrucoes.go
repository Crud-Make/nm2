package caco

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// regraSoNoChat corrige, na voz, a lista de equipe.OQueOSistemaFaz: a sessão não declara ferramenta para estas quatro.
const regraSoNoChat = "Da lista do que o sistema faz, quatro coisas não estão disponíveis nesta conversa por voz: calcular prazo processual, fazer cálculo judicial, " +
	"pesquisar na internet e pesquisar jurisprudência. Não prometa nenhuma delas nem faça conta de prazo de cabeça: diga que por voz não dá e que no chat você faz. "

// agoraEQuem é o que o chat diz em equipe.Pedir: a hora de Brasília e de quem é a conta. Sem o nome, a sessão abre igual.
func (v VozAoVivo) agoraEQuem(ctx context.Context, quem sessao.Identidade) string {
	nomes, err := v.Nomes(ctx, quem.TenantID, []pgtype.UUID{quem.UsuarioID})
	if err != nil {
		slog.WarnContext(ctx, "caco.voz_ao_vivo.nome", "tenant_id", quem.TenantID.String(), "erro", err)
	}
	return "\nAgora: " + time.Now().In(fusoSP).Format("02/01/2006 15:04") + " (horário de Brasília)." + equipe.QuemPergunta(nomes[quem.UsuarioID]) + "\n"
}
