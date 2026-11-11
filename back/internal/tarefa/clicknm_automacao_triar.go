package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/calendario"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Critérios da ação triar (spec 055-L1).
const (
	CriterioMenosCarga = "menos_carga"
	CriterioRodizio    = "rodizio"
)

// ErrSemCandidato diz que a tarefa precisa de responsável e nenhum candidato da triagem está ativo na equipe.
var ErrSemCandidato = errors.New("tarefa: nenhum candidato da triagem na equipe")

// prioridadeVazia é o padrão da coluna (NOT NULL DEFAULT 'media'): a tarefa não tem "sem prioridade", então a triagem
// trata a média como não preenchida, salvo se o histórico tem a prioridade (mudada, ou a média escolhida ao criar pelo
// corpo ou pela pergunta do formulário; spec 055-L1).
const prioridadeVazia = "media"

// Triagem é a config da ação triar com o último escolhido pela regra (rodízio) e a data de hoje em São Paulo.
type Triagem struct {
	Candidatos     []pgtype.UUID
	Criterio       string
	Ultimo         pgtype.UUID
	Prioridade     string
	PrazoDiasUteis int
	Hoje           time.Time
}

// errNadaATriar desfaz a transação sem escrita quando a tarefa já tem tudo preenchido.
var errNadaATriar = errors.New("tarefa: nada a triar")

// TriarPelaAutomacao preenche só o que está vazio: responsável pelo critério, prioridade e prazo em dias úteis.
// Devolve quem foi escolhido (inválido quando a tarefa já tinha responsável).
func TriarPelaAutomacao(ctx context.Context, b Transacional, tenant, id pgtype.UUID, tr Triagem) (pgtype.UUID, error) {
	var escolhido pgtype.UUID
	err := editarPelaAutomacao(ctx, b, tenant, id, func(tx pgx.Tx) (Edicao, error) {
		t, err := AlvoDaTarefa(ctx, tx, tenant, id)
		if err != nil {
			return Edicao{}, err
		}
		var e Edicao
		mudou := false
		if len(t.Responsaveis) == 0 {
			if escolhido, err = escolherCandidato(ctx, tx, tenant, tr); err != nil {
				return Edicao{}, err
			}
			e.ResponsavelIDs = []pgtype.UUID{escolhido}
			e.Campos.MudarResponsavel, e.Campos.ResponsavelID, mudou = true, escolhido, true
		}
		if tr.Prioridade != "" && t.Prioridade == prioridadeVazia && tr.Prioridade != prioridadeVazia {
			definida, err := db.New(tx).PrioridadeJaDefinida(ctx, db.PrioridadeJaDefinidaParams{TenantID: tenant, TarefaID: id})
			if err != nil {
				return Edicao{}, fmt.Errorf("prioridade já definida: %w", err)
			}
			if !definida {
				e.Campos.Prioridade, mudou = pgtype.Text{String: tr.Prioridade, Valid: true}, true
			}
		}
		if tr.PrazoDiasUteis > 0 && !t.Prazo.Valid {
			e.Campos.MudarPrazo, e.Campos.Prazo = true, pgtype.Timestamptz{Time: PrazoEmDiasUteis(tr.Hoje, tr.PrazoDiasUteis), Valid: true}
			e.Campos.PrazoComHora, mudou = pgtype.Bool{Bool: false, Valid: true}, true
		}
		if !mudou {
			return Edicao{}, errNadaATriar
		}
		return e, nil
	})
	if errors.Is(err, errNadaATriar) {
		return pgtype.UUID{}, nil
	}
	return escolhido, err
}

// PrazoEmDiasUteis é hoje mais n dias úteis (sem fim de semana nem feriado nacional), no fim do dia em São Paulo.
func PrazoEmDiasUteis(hoje time.Time, n int) time.Time {
	d := calendario.Data(hoje)
	for n > 0 {
		d = d.AddDate(0, 0, 1)
		if !calendario.FimDeSemana(d) && !calendario.FeriadoNacional(d) {
			n--
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 0, 0, FusoSP)
}

// escolherCandidato fica com os candidatos ativos na equipe, na ordem da regra, e escolhe pelo critério.
func escolherCandidato(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, tr Triagem) (pgtype.UUID, error) {
	fora, err := ForaDaEquipe(ctx, tx, tenant, tr.Candidatos)
	if err != nil {
		return pgtype.UUID{}, err
	}
	validos := slices.DeleteFunc(slices.Clone(tr.Candidatos), func(u pgtype.UUID) bool { return slices.Contains(fora, u) })
	if len(validos) == 0 {
		return pgtype.UUID{}, ErrSemCandidato
	}
	if tr.Criterio == CriterioRodizio {
		return proximoDoRodizio(tr.Candidatos, validos, tr.Ultimo), nil
	}
	cargas, err := db.New(tx).CargaAbertaDasPessoas(ctx, db.CargaAbertaDasPessoasParams{Ids: validos, TenantID: tenant})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("carga da equipe: %w", err)
	}
	carga := make(map[pgtype.UUID]int64, len(cargas))
	for _, c := range cargas {
		carga[c.UsuarioID] = c.Abertas
	}
	melhor := validos[0]
	for _, u := range validos[1:] {
		if carga[u] < carga[melhor] {
			melhor = u
		}
	}
	return melhor, nil
}

// proximoDoRodizio é o primeiro válido depois do último na ordem da regra, dando a volta; sem último (ou fora da
// lista), o primeiro válido.
func proximoDoRodizio(todos, validos []pgtype.UUID, ultimo pgtype.UUID) pgtype.UUID {
	i := slices.Index(todos, ultimo)
	if i < 0 {
		return validos[0]
	}
	for k := 1; k <= len(todos); k++ {
		if u := todos[(i+k)%len(todos)]; slices.Contains(validos, u) {
			return u
		}
	}
	return validos[0]
}
