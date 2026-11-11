package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Padrões da config ao ativar (contrato EntradaConfigSprints).
const (
	modeloSprintPadrao = "Sprint {N} ({INICIO} – {FIM})"
	nomePastaSprints   = "Sprints"
)

// EntradaConfigSprints é o corpo do ativar e do PATCH; ausente fica como está (no ativar, o padrão).
type EntradaConfigSprints struct {
	DuracaoSemanas  *int    `json:"duracaoSemanas"`
	DiaInicio       *int    `json:"diaInicio"`
	ModeloNome      *string `json:"modeloNome"`
	Medida          *string `json:"medida"`
	PularNaoUteis   *bool   `json:"pularNaoUteis"`
	AoFechar        *string `json:"aoFechar"`
	PainelPorSprint *bool   `json:"painelPorSprint"`
}

// errJaAtivado desfaz a pasta criada quando outra ativação ganhou a corrida.
var errJaAtivado = errors.New("sprints já ativadas no espaço")

// AtivarSprints cria a pasta "Sprints", a config, a sprint atual e a futura (com o painel, se a config pede) numa
// transação. Ativar de novo devolve a
// pasta que já existia (criou = false).
func AtivarSprints(ctx context.Context, b Transacional, quem sessao.Identidade, espaco pgtype.UUID, e EntradaConfigSprints) (SprintsDaPasta, bool, error) {
	q := db.New(b)
	if _, err := espacoVisivel(ctx, q, quem, espaco); err != nil {
		return SprintsDaPasta{}, false, err
	}
	if c, err := q.SprintsConfigDoEspaco(ctx, db.SprintsConfigDoEspacoParams{TenantID: quem.TenantID, EspacoID: espaco}); err == nil {
		r, err := montarSprints(ctx, q, c)
		return r, false, err
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return SprintsDaPasta{}, false, fmt.Errorf("config do espaço: %w", err)
	}
	var c db.SprintsConfig
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		c, err = ativarNaTransacao(ctx, tx, quem.TenantID, espaco, e)
		return err
	})
	criou := err == nil
	if errors.Is(err, errJaAtivado) {
		c, err = q.SprintsConfigDoEspaco(ctx, db.SprintsConfigDoEspacoParams{TenantID: quem.TenantID, EspacoID: espaco})
	}
	if err != nil {
		return SprintsDaPasta{}, false, fmt.Errorf("ativar sprints: %w", err)
	}
	r, err := montarSprints(ctx, q, c)
	return r, criou, err
}

func ativarNaTransacao(ctx context.Context, tx pgx.Tx, tenant, espaco pgtype.UUID, e EntradaConfigSprints) (db.SprintsConfig, error) {
	q := db.New(tx)
	ordem, err := ordemNoFimPasta(ctx, q, tenant, espaco)
	if err != nil {
		return db.SprintsConfig{}, err
	}
	pasta, err := q.CriarPasta(ctx, db.CriarPastaParams{TenantID: tenant, EspacoID: espaco, Nome: nomePastaSprints, Ordem: ordem})
	if err != nil {
		return db.SprintsConfig{}, fmt.Errorf("criar pasta de sprints: %w", err)
	}
	c, err := q.CriarSprintsConfig(ctx, configInicial(tenant, espaco, pasta, e))
	if errors.Is(err, pgx.ErrNoRows) {
		return c, errJaAtivado
	}
	if err != nil {
		return c, fmt.Errorf("criar config das sprints: %w", err)
	}
	for _, estado := range []string{SprintAtual, SprintFutura} {
		id, err := CriarSprintSeguinte(ctx, tx, tenant, pasta, estado)
		if err != nil {
			return c, err
		}
		if err := painelDaSprint(ctx, tx, tenant, id, c.PainelPorSprint); err != nil {
			return c, err
		}
	}
	return c, nil
}

func configInicial(tenant, espaco, pasta pgtype.UUID, e EntradaConfigSprints) db.CriarSprintsConfigParams {
	p := db.CriarSprintsConfigParams{TenantID: tenant, PastaID: pasta, EspacoID: espaco, DuracaoSemanas: 1, DiaInicio: 1,
		ModeloNome: modeloSprintPadrao, Medida: "estimativa", AoFechar: "perguntar"}
	if e.DuracaoSemanas != nil {
		p.DuracaoSemanas = int16(*e.DuracaoSemanas) //nolint:gosec // conferido 1–4
	}
	if e.DiaInicio != nil {
		p.DiaInicio = int16(*e.DiaInicio) //nolint:gosec // conferido 0–6
	}
	if e.ModeloNome != nil {
		p.ModeloNome = strings.TrimSpace(*e.ModeloNome)
	}
	if e.Medida != nil {
		p.Medida = *e.Medida
	}
	if e.AoFechar != nil {
		p.AoFechar = *e.AoFechar
	}
	p.PularNaoUteis = e.PularNaoUteis != nil && *e.PularNaoUteis
	p.PainelPorSprint = e.PainelPorSprint != nil && *e.PainelPorSprint
	return p
}

// conferir devolve o título do 422 do primeiro campo fora da faixa ("" = válido).
func (e EntradaConfigSprints) conferir() string {
	switch {
	case e.DuracaoSemanas != nil && (*e.DuracaoSemanas < 1 || *e.DuracaoSemanas > 4):
		return "A duração vai de 1 a 4 semanas"
	case e.DiaInicio != nil && (*e.DiaInicio < 0 || *e.DiaInicio > 6):
		return "O dia de início vai de 0 (domingo) a 6"
	case e.ModeloNome != nil && (len([]rune(strings.TrimSpace(*e.ModeloNome))) < 1 || len([]rune(*e.ModeloNome)) > 80):
		return "O modelo do nome tem de 1 a 80 caracteres"
	case !umDe(e.Medida, "estimativa", "pontos"):
		return "Medida inválida"
	case !umDe(e.AoFechar, "perguntar", "mover", "manter"):
		return "Ao fechar inválido"
	}
	return ""
}

// umDe: ausente vale; presente tem que ser um dos valores.
func umDe(v *string, valores ...string) bool { return v == nil || slices.Contains(valores, *v) }

func (e EntradaConfigSprints) vazia() bool {
	return e.DuracaoSemanas == nil && e.DiaInicio == nil && e.ModeloNome == nil && e.Medida == nil &&
		e.PularNaoUteis == nil && e.AoFechar == nil && e.PainelPorSprint == nil
}
