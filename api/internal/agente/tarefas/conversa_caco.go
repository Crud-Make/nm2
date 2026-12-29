package tarefas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Ferramentas do Caco no chat (spec 084): cada uma vira caco_acao com Desfazer.
var (
	AtribuirResponsavel = ia.Ferramenta{
		Nivel:     3,
		Nome:      "atribuir_responsavel",
		Descricao: "Põe a pessoa da equipe (pelo nome) como responsável da tarefa; depois do aceite no cartão, fica em Ações do Caco com Desfazer (spec 084)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["tarefaId","responsavel"],"properties":{
			"tarefaId":{"type":"string","format":"uuid"},"responsavel":{"type":"string","minLength":2,"maxLength":200}}}`),
	}
	CriarPrazo = ia.Ferramenta{
		Nivel:     3,
		Nome:      "criar_prazo",
		Descricao: "Lança no processo (pelo CNJ) a movimentação e o prazo até a data limite; depois do aceite no cartão, fica em Ações do Caco com Desfazer (spec 084)",
		Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["cnj","data","texto"],"properties":{
			"cnj":{"type":"string","maxLength":30},"data":{"type":"string","description":"AAAA-MM-DD, a data limite"},
			"texto":{"type":"string","minLength":3,"maxLength":1000}}}`),
	}
)

const tarefaNaoEncontrada = "Tarefa não encontrada."

// conferirAlvo recusa a proposta de trocar o responsável ou de ligar à pasta a tarefa que quem pede não vê, como a que
// não existe. Troca o cartão de só confirmar pelo próprio em dois casos: a tarefa nova sem todos os dados (o de completar,
// spec 057) e a ligação à pasta (o que mostra o nome do cliente achado).
func (v *vez) conferirAlvo(ctx context.Context, ch ia.Chamada) (ia.Resultado, bool) {
	if v.temCartao(ctx) {
		return equipe.Recusar(ctx, ch.Nome, v.p.Quem.TenantID, umaPorResposta), true
	}
	if ch.Nome == CriarTarefaPelaConversa.Nome {
		_, res, completo := v.rascunho(ctx, ch)
		return res, !completo
	}
	if ch.Nome != AtribuirResponsavel.Nome && ch.Nome != VincularTarefaAPasta.Nome {
		return ia.Resultado{}, false
	}
	t := v.p.Quem.TenantID
	var e struct{ TarefaID string }
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.TarefaID) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Informe o id da tarefa."), true
	}
	err := tarefa.ConferirVisivel(ctx, v.c.pool, v.p.Quem, id)
	if errors.Is(err, tarefa.ErrNaoEncontrada) {
		return equipe.Recusar(ctx, ch.Nome, t, tarefaNaoEncontrada), true
	}
	if err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui ler a tarefa agora."), true
	}
	if ch.Nome == VincularTarefaAPasta.Nome {
		return v.proporVinculo(ctx, ch), true
	}
	return ia.Resultado{}, false
}

func (v *vez) atribuirResponsavel(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct{ TarefaID, Responsavel string }
	var id pgtype.UUID
	if !ler(ch.Entrada, &e) || id.Scan(e.TarefaID) != nil {
		return equipe.Recusar(ctx, ch.Nome, t, "Informe o id da tarefa.")
	}
	novo, err := v.responsavel(ctx, e.Responsavel)
	if err != nil || !novo.ID.Valid {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não achei uma só pessoa da equipe com esse nome; pergunte qual.")
	}
	resumo := "Pus " + novo.Nome + " como responsável da tarefa."
	_, err = equipe.UmaVez(ctx, ch, func() (bool, error) {
		return true, pgx.BeginFunc(ctx, v.c.pool, func(tx pgx.Tx) error {
			if err := tarefa.ConferirVisivel(ctx, tx, v.p.Quem, id); err != nil {
				return err
			}
			anterior, err := tarefa.TrocarResponsavelDoCaco(ctx, tx, t, id, novo.ID)
			if err != nil {
				return err
			}
			return registrarNoCaco(ctx, tx, t, ch.Nome, e.TarefaID, resumo, id, pgtype.UUID{}, anterior)
		})
	})
	if errors.Is(err, tarefa.ErrNaoEncontrada) {
		return equipe.Recusar(ctx, ch.Nome, t, tarefaNaoEncontrada)
	}
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"feito": true, "resumo": resumo}, err, "Não consegui trocar o responsável agora.")
}

func (v *vez) criarPrazo(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	var e struct{ CNJ, Data, Texto string }
	if !ler(ch.Entrada, &e) {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada fora do esquema.")
	}
	limite, err := time.Parse(time.DateOnly, e.Data)
	if err != nil || len(strings.TrimSpace(e.Texto)) < 3 {
		return equipe.Recusar(ctx, ch.Nome, t, "Informe a data limite (AAAA-MM-DD) e o texto; data incerta: pergunte à pessoa.")
	}
	proc, err := processo.ProcessoPorCNJ(ctx, v.c.pool, t, e.CNJ)
	if errors.Is(err, processo.ErrNaoEncontrada) {
		return equipe.Recusar(ctx, ch.Nome, t, "Processo não encontrado pelo CNJ.")
	}
	resumo := fmt.Sprintf("Lancei o prazo de %s no processo %s: %s", e.Data, e.CNJ, e.Texto)
	if err == nil {
		_, err = equipe.UmaVez(ctx, ch, func() (bool, error) {
			return true, pgx.BeginFunc(ctx, v.c.pool, func(tx pgx.Tx) error {
				mov, err := processo.CriarPrazoDoCaco(ctx, tx, t, proc, v.p.Quem.UsuarioID, e.Texto, limite)
				if err != nil {
					return err
				}
				return registrarNoCaco(ctx, tx, t, ch.Nome, e.CNJ, resumo, mov, pgtype.UUID{}, pgtype.UUID{})
			})
		})
	}
	if errors.Is(err, processo.ErrPrazoForaDoAlcance) {
		return equipe.Recusar(ctx, ch.Nome, t, "A data tem que ser futura e no máximo 180 dias à frente.")
	}
	return equipe.Devolver(ctx, ch.Nome, t, map[string]any{"feito": true, "resumo": resumo}, err, "Não consegui lançar o prazo agora.")
}

// registrarNoCaco grava a ação já feita em caco_acoes, na mesma transação, para a lista de ações e o Desfazer.
func registrarNoCaco(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, tipo, alvo, resumo string, criado, cliente, anterior pgtype.UUID) error {
	if _, err := db.New(tx).InserirCacoAcaoFeita(ctx, db.InserirCacoAcaoFeitaParams{TenantID: tenant, Tipo: tipo, Alvo: alvo,
		Resumo: resumo, CriadoID: criado, ClienteID: cliente, ResponsavelAnterior: anterior}); err != nil {
		return fmt.Errorf("registrar ação do caco: %w", err)
	}
	return nil
}
