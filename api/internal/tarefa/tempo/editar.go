package tempo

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
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EdicaoTempo é o corpo do PATCH; notas null limpa, campo ausente fica como está.
type EdicaoTempo struct {
	Duracao   *string         `json:"duracao"`
	Inicio    *time.Time      `json:"inicio"`
	Fim       *time.Time      `json:"fim"`
	Notas     tarefa.Opcional `json:"notas"`
	Tags      *[]string       `json:"tags"`
	Faturavel *bool           `json:"faturavel"`
}

// EditarTempo aplica a edição do dono, do gestor ou do admin; o cronômetro ativo é ErrCronometroAtivo (409). A
// duração mantém o início e recalcula o fim; início ou fim sozinhos recalculam a duração.
func EditarTempo(ctx context.Context, b tarefa.Transacional, d tarefa.Donos, quem sessao.Identidade, id pgtype.UUID, c EdicaoTempo) (LancamentoTempo, error) {
	antes, err := tempoVisivel(ctx, b, quem, id)
	if err != nil {
		return LancamentoTempo{}, err
	}
	p, err := c.edicao(antes)
	if err != nil {
		return LancamentoTempo{}, err
	}
	var depois db.TempoLancamento
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		depois, err = db.New(tx).EditarTempo(ctx, p)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTempoNaoEncontrado
		}
		if err != nil {
			return fmt.Errorf("editar lançamento: %w", err)
		}
		return registrarTempo(ctx, tx, quem, antes.TarefaID, &antes, &depois, false)
	})
	if err != nil {
		return LancamentoTempo{}, err
	}
	return montarLancamento(ctx, d, quem.TenantID, depois)
}

// edicao monta os parâmetros do UPDATE; início, fim e duração vão sempre juntos e coerentes.
func (c EdicaoTempo) edicao(antes db.TempoLancamento) (db.EditarTempoParams, error) {
	p := db.EditarTempoParams{TenantID: antes.TenantID, ID: antes.ID, Faturavel: pgtype.Bool{Bool: c.Faturavel != nil && *c.Faturavel, Valid: c.Faturavel != nil}}
	if c.Duracao != nil || c.Inicio != nil || c.Fim != nil {
		inicio, fim := c.Inicio, c.Fim
		if c.Duracao != nil && inicio == nil {
			inicio = &antes.Inicio.Time
		}
		if c.Duracao == nil {
			inicio, fim = ptrOu(inicio, antes.Inicio.Time), ptrOu(fim, antes.Fim.Time)
		}
		de, ate, seg, err := intervalo(c.Duracao, inicio, fim, time.Now())
		if err != nil {
			return p, err
		}
		p.Inicio, p.Fim = pgtype.Timestamptz{Time: de, Valid: true}, pgtype.Timestamptz{Time: ate, Valid: true}
		p.DuracaoSeg = pgtype.Int4{Int32: seg, Valid: true}
	}
	if c.Notas.Presente {
		vazio := ""
		n, err := notasDoTempo(ptrOu(c.Notas.Valor, vazio))
		if err != nil {
			return p, err
		}
		p.Notas = n
	}
	if c.Tags != nil {
		ts, err := tagsDoTempo(semTagsNulas(*c.Tags))
		if err != nil {
			return p, err
		}
		p.Tags = ts
	}
	return p, nil
}

func ptrOu[T any](v *T, padrao T) *T {
	if v == nil {
		return &padrao
	}
	return v
}

func editarTempoHTTP(b tarefa.Transacional, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tempoDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := tempoVisivel(r.Context(), b, quem, id); err != nil {
			falharTempo(w, r, "ver lançamento", err)
			return
		}
		var c EdicaoTempo
		if err := tarefa.LerCorpo(r, &c); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		vazio := c.Duracao == nil && c.Inicio == nil && c.Fim == nil && !c.Notas.Presente && c.Tags == nil && c.Faturavel == nil
		if vazio || (c.Duracao != nil && c.Fim != nil) {
			sessao.Problema(w, http.StatusBadRequest, "Dados do lançamento inválidos")
			return
		}
		l, err := EditarTempo(r.Context(), b, d, quem, id, c)
		if err != nil {
			falharTempo(w, r, "editar lançamento", err)
			return
		}
		tarefa.Responder(w, http.StatusOK, l)
	}
}
