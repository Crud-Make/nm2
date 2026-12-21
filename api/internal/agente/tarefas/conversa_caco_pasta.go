package tarefas

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// VincularTarefaAPasta é o x-agente de vincularTarefaAPasta (spec 096, item D): só liga ao cliente que a pessoa disse.
var VincularTarefaAPasta = ia.Ferramenta{
	Nivel:     3,
	Nome:      "vincular_tarefa_a_pasta",
	Descricao: "Só quando a pessoa disser de qual cliente é a tarefa: liga a tarefa à pasta desse cliente, com os anexos; nunca escolhe o cliente sozinho; fica em Ações do Caco com Desfazer (spec 096)",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["tarefaId","clienteId"],"properties":{
		"tarefaId":{"type":"string","format":"uuid"},"clienteId":{"type":"string","format":"uuid"}}}`),
}

// vincularAPasta liga pela porta da pasta do cliente; não cria pasta, não troca o cliente de uma tarefa e recusa
// cliente sem processamento autorizado. Só a ligação nova vai para Ações do Caco (repetir não tem o que desfazer).
func (v *vez) vincularAPasta(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct{ TarefaID, ClienteID string }
	var id, cliente pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.TarefaID) != nil || cliente.Scan(e.ClienteID) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Informe o id da tarefa e o id do cliente que a pessoa disse.")
	}
	if v.c.pasta == nil {
		return equipe.Recusar(ctx, ch.Nome, t, "A ligação com a pasta do cliente não está disponível agora.")
	}
	resumo := "Liguei a tarefa à pasta do cliente."
	r, err := equipe.UmaVez(ctx, ch, func() (tarefa.VinculoPasta, error) {
		return v.ligarNaPasta(ctx, ch.Nome, e.TarefaID, resumo, id, cliente)
	})
	var regra *tarefa.ErrRegraClickNM
	switch {
	case errors.Is(err, tarefa.ErrNaoEncontrada):
		return equipe.Recusar(ctx, ch.Nome, t, "Tarefa não encontrada.")
	case errors.As(err, &regra):
		return equipe.Recusar(ctx, ch.Nome, t, regra.Titulo+"; não liguei.")
	}
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"feito": true, "resumo": resumo, "subtarefas": r.Subtarefas,
		"anexosNaPasta": r.AnexosNaPasta}, err, "Não consegui ligar a tarefa à pasta agora.")
}

// ligarNaPasta liga e, só se a ligação aconteceu agora, grava a ação; a tarefa já está ligada quando os anexos falham,
// então a ação vai mesmo assim, para o Desfazer.
func (v *vez) ligarNaPasta(ctx context.Context, tipo, alvo, resumo string, id, cliente pgtype.UUID) (tarefa.VinculoPasta, error) {
	t := v.p.Quem.TenantID
	autor := tarefa.AutorPasta{UsuarioID: v.p.Quem.UsuarioID, Caco: true}
	r, err := tarefa.VincularAPasta(ctx, v.c.pool, v.c.pasta, v.p.Quem, autor, id, cliente)
	if !r.Ligou() {
		return r, err
	}
	if errAcao := pgx.BeginFunc(ctx, v.c.pool, func(tx pgx.Tx) error {
		return registrarNoCaco(ctx, tx, t, tipo, alvo, resumo, id, cliente, pgtype.UUID{})
	}); errAcao != nil {
		return r, errAcao
	}
	return r, err
}
