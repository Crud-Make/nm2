package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Cronometro é o schema Cronometro: o ativo da pessoa, para a faixa do topo do app.
type Cronometro struct {
	LancamentoID string         `json:"lancamentoId"`
	Inicio       time.Time      `json:"inicio"`
	Tarefa       tarefaResumida `json:"tarefa"`
}

// tarefaResumida é a tarefa resumida do cronômetro e da linha da folha.
type tarefaResumida struct {
	ID        string `json:"id"`
	Descricao string `json:"descricao"`
	ListaID   string `json:"listaId,omitempty"`
}

// VerCronometro devolve o cronômetro ativo da pessoa; sem cronômetro é ErrSemCronometro (204).
func VerCronometro(ctx context.Context, b Banco, quem sessao.Identidade) (Cronometro, error) {
	l, err := db.New(b).CronometroAtivo(ctx, db.CronometroAtivoParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Cronometro{}, ErrSemCronometro
	}
	if err != nil {
		return Cronometro{}, fmt.Errorf("cronômetro ativo: %w", err)
	}
	return montarCronometro(ctx, b, quem, l.ID, l.Inicio, l.TarefaID, l.TarefaDescricao)
}

// descricaoSemAcesso fica no lugar do nome da tarefa que a pessoa não vê mais (o semAcesso da Atividade, 055-A1): a
// descrição é obrigatória no contrato e a faixa precisa do lancamentoId para ela poder parar.
const descricaoSemAcesso = "Tarefa sem acesso"

// montarCronometro põe a lista da tarefa quando a pessoa ainda a vê (o link da faixa); se não vê, mascara o nome.
func montarCronometro(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID, inicio pgtype.Timestamptz, tarefa pgtype.UUID, descricao string) (Cronometro, error) {
	c := Cronometro{LancamentoID: id.String(), Inicio: inicio.Time, Tarefa: tarefaResumida{ID: tarefa.String(), Descricao: descricao}}
	acesso, err := tarefaVisivel(ctx, b, quem, tarefa)
	if errors.Is(err, ErrNaoEncontrada) {
		c.Tarefa.Descricao = descricaoSemAcesso
		return c, nil
	}
	if err != nil {
		return c, err
	}
	c.Tarefa.ListaID = idOuVazio(acesso.ListaID)
	return c, nil
}

func verCronometroHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		c, err := VerCronometro(r.Context(), b, quem)
		if errors.Is(err, ErrSemCronometro) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			falharTempo(w, r, "ver cronômetro", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}
