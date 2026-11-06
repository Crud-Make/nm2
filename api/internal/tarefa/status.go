package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

const tituloStatus = "Status inválido"

// ErrTransicao é concluída → em andamento: concluída só reabre para pendente (cenário 2); vira 400.
var ErrTransicao = errors.New("transição de status não permitida")

// MudarStatus muda o status; concluir grava quem e publica tarefa.concluida.v1 na mesma transação; repetir o status
// devolve a tarefa sem mudar (cenário 2, item 7). Fechar devolve os avisos (spec 055, itens 11 e 13).
func MudarStatus(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, status string) (Tarefa, error) {
	var avisos []string
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		avisos, err = mudarStatusNaTransacao(ctx, tx, quem, id, status)
		return err
	})
	if err != nil {
		return Tarefa{}, err
	}
	t, err := Ver(ctx, b, quem.TenantID, id)
	t.Avisos = avisos
	return t, err
}

func mudarStatusNaTransacao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, status string) ([]string, error) {
	q := db.New(tx)
	// a árvore antes da linha da tarefa, como no PUT .../lugar (acertarStatusDaLista grava o lugar)
	if err := travarArvore(ctx, q, quem.TenantID); err != nil {
		return nil, err
	}
	if _, err := tarefaVisivel(ctx, tx, quem, id); err != nil {
		return nil, err
	}
	antes, err := travarLinha(ctx, tx, quem.TenantID, id)
	if err != nil {
		return nil, err
	}
	_, err = q.MudarStatus(ctx, db.MudarStatusParams{TenantID: quem.TenantID, ID: id, Status: status, UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, semMudanca(ctx, tx, quem.TenantID, id, status)
	}
	if err != nil {
		return nil, fmt.Errorf("mudar status: %w", err)
	}
	if err := acertarStatusDaLista(ctx, tx, quem, id, status); err != nil {
		return nil, err
	}
	if status == "concluida" {
		// reabrir e concluir de novo é outra conclusão: a chave leva o instante
		chave := id.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano)
		dados := eventos.Dados{"tarefaId": id.String()}.ComID("concluidaPorId", quem.UsuarioID)
		if err := eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoConcluida, Chave: chave, Dados: dados}); err != nil {
			return nil, fmt.Errorf("publicar tarefa concluída: %w", err)
		}
	}
	return depoisDaEscrita(ctx, tx, quem, antes)
}

// acertarStatusDaLista põe a tarefa no primeiro status em vigor do grupo equivalente na lista dela (spec 055),
// publicando status_mudou e avisando a tela como o PUT .../lugar; sem lista, ou sem status do grupo, não mexe. A
// lista não muda: a 045 não tira a tarefa do espaço em que está.
func acertarStatusDaLista(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, status string) error {
	q := db.New(tx)
	atual, err := travarTarefa(ctx, q, quem.TenantID, id)
	if err != nil || !atual.ListaID.Valid {
		return err
	}
	primeiro, err := q.PrimeiroStatusDoGrupo(ctx, db.PrimeiroStatusDoGrupoParams{TenantID: quem.TenantID, ListaID: atual.ListaID, Grupo: grupoDoStatus[status]})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("primeiro status do grupo: %w", err)
	}
	return gravarLugar(ctx, tx, quem, atual, lugarNovo{listaID: atual.ListaID, statusID: primeiro})
}

// semMudanca separa a tarefa inexistente, o mesmo status (sem erro) e a transição barrada.
func semMudanca(ctx context.Context, b Banco, tenant, id pgtype.UUID, status string) error {
	t, err := Ver(ctx, b, tenant, id)
	if err != nil {
		return err
	}
	if t.Status == status {
		return nil
	}
	return ErrTransicao
}

func statusHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Status *string `json:"status"`
		}
		if err := lerCorpo(r, &c); err != nil || c.Status == nil {
			recusarCorpo(w, err)
			return
		}
		if !statusValidos[*c.Status] {
			sessao.Problema(w, http.StatusBadRequest, tituloStatus)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := MudarStatus(r.Context(), b, quem, id, *c.Status)
		if errors.Is(err, ErrTransicao) {
			sessao.Problema(w, http.StatusBadRequest, "Tarefa concluída só pode voltar a pendente")
			return
		}
		if err != nil {
			falhar(w, r, "mudar status da tarefa", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
