package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Estados da sprint (CHECK da 0145).
const (
	SprintFutura  = "futura"
	SprintAtual   = "atual"
	SprintFechada = "fechada"
)

// ConfigSprints é a config da pasta de sprints (contrato ConfigSprints).
type ConfigSprints struct {
	PastaID         string    `json:"pastaId"`
	EspacoID        string    `json:"espacoId"`
	DuracaoSemanas  int       `json:"duracaoSemanas"`
	DiaInicio       int       `json:"diaInicio"`
	ModeloNome      string    `json:"modeloNome"`
	Medida          string    `json:"medida"`
	PularNaoUteis   bool      `json:"pularNaoUteis"`
	AoFechar        string    `json:"aoFechar"`
	PainelPorSprint bool      `json:"painelPorSprint"`
	CriadoEm        time.Time `json:"criadoEm"`
	AtualizadoEm    time.Time `json:"atualizadoEm"`
}

// Sprint é uma lista da pasta de sprints com a previsão e a medida (contrato Sprint).
type Sprint struct {
	ListaID   string     `json:"listaId"`
	Numero    int        `json:"numero"`
	Nome      string     `json:"nome"`
	Inicio    string     `json:"inicio"`
	Fim       string     `json:"fim"`
	Estado    string     `json:"estado"`
	Previsao  float64    `json:"previsao"`
	Travada   bool       `json:"travada"`
	TravadaEm *time.Time `json:"travadaEm,omitempty"`
	Total     float64    `json:"total"`
	Concluido float64    `json:"concluido"`
}

// SprintsDaPasta é a resposta de ativar, ver e editar (contrato SprintsDaPasta).
type SprintsDaPasta struct {
	Config     ConfigSprints `json:"config"`
	Sprints    []Sprint      `json:"sprints"`
	Velocidade *float64      `json:"velocidade"`
}

func configDe(c db.SprintsConfig) ConfigSprints {
	return ConfigSprints{PastaID: c.PastaID.String(), EspacoID: c.EspacoID.String(), DuracaoSemanas: int(c.DuracaoSemanas),
		DiaInicio: int(c.DiaInicio), ModeloNome: c.ModeloNome, Medida: c.Medida, PularNaoUteis: c.PularNaoUteis,
		AoFechar: c.AoFechar, PainelPorSprint: c.PainelPorSprint, CriadoEm: c.CriadoEm.Time, AtualizadoEm: c.AtualizadoEm.Time}
}

func regraDaSprint(c db.SprintsConfig) RegraSprint {
	return RegraSprint{DuracaoSemanas: int(c.DuracaoSemanas), DiaInicio: time.Weekday(c.DiaInicio),
		PularNaoUteis: c.PularNaoUteis, ModeloNome: c.ModeloNome}
}

func sprintDe(s db.ListarSprintsDaPastaRow) Sprint {
	r := Sprint{ListaID: s.ID.String(), Numero: int(s.Numero), Nome: s.Nome, Inicio: dataTexto(s.Inicio),
		Fim: dataTexto(s.Fim), Estado: s.Estado, Previsao: float64(s.Total), Total: float64(s.Total), Concluido: float64(s.Concluido)}
	if s.PrevisaoTravadaEm.Valid {
		v, _ := s.PrevisaoTravada.Float64Value()
		em := s.PrevisaoTravadaEm.Time
		r.Previsao, r.Travada, r.TravadaEm = v.Float64, true, &em
	}
	return r
}

func dataTexto(d pgtype.Date) string { return d.Time.Format(time.DateOnly) }

// pastaDeSprints lê a config da pasta visível; pasta que não é de sprints é 404.
func pastaDeSprints(ctx context.Context, q *db.Queries, quem sessao.Identidade, pasta pgtype.UUID) (db.SprintsConfig, error) {
	if _, err := pastaVisivel(ctx, q, quem, pasta); err != nil {
		return db.SprintsConfig{}, err
	}
	c, err := q.SprintsConfigDaPasta(ctx, db.SprintsConfigDaPastaParams{TenantID: quem.TenantID, PastaID: pasta})
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNoNaoEncontrado
	}
	if err != nil {
		return c, fmt.Errorf("config das sprints: %w", err)
	}
	return c, nil
}

// VerSprintsDaPasta devolve a config, as sprints por número e a velocidade (null sem fechada).
func VerSprintsDaPasta(ctx context.Context, b db.DBTX, quem sessao.Identidade, pasta pgtype.UUID) (SprintsDaPasta, error) {
	q := db.New(b)
	c, err := pastaDeSprints(ctx, q, quem, pasta)
	if err != nil {
		return SprintsDaPasta{}, err
	}
	return montarSprints(ctx, q, c)
}

func montarSprints(ctx context.Context, q *db.Queries, c db.SprintsConfig) (SprintsDaPasta, error) {
	linhas, err := q.ListarSprintsDaPasta(ctx, db.ListarSprintsDaPastaParams{TenantID: c.TenantID, PastaID: c.PastaID})
	if err != nil {
		return SprintsDaPasta{}, fmt.Errorf("listar sprints: %w", err)
	}
	r := SprintsDaPasta{Config: configDe(c), Sprints: make([]Sprint, 0, len(linhas))}
	fechada := false
	for i := len(linhas) - 1; i >= 0; i-- {
		r.Sprints = append(r.Sprints, sprintDe(linhas[i]))
		fechada = fechada || linhas[i].Estado == SprintFechada
	}
	if fechada {
		v, err := q.VelocidadeDaPasta(ctx, db.VelocidadeDaPastaParams{TenantID: c.TenantID, PastaID: c.PastaID})
		if err != nil {
			return SprintsDaPasta{}, fmt.Errorf("velocidade: %w", err)
		}
		r.Velocidade = &v
	}
	return r, nil
}

// sprintPorLista acha a sprint da lista na pasta dela (para devolver depois de travar ou criar).
func sprintPorLista(ctx context.Context, q *db.Queries, tenant, pasta, lista pgtype.UUID) (Sprint, error) {
	linhas, err := q.ListarSprintsDaPasta(ctx, db.ListarSprintsDaPastaParams{TenantID: tenant, PastaID: pasta})
	if err != nil {
		return Sprint{}, fmt.Errorf("listar sprints: %w", err)
	}
	for _, l := range linhas {
		if l.ID == lista {
			return sprintDe(l), nil
		}
	}
	return Sprint{}, ErrNoNaoEncontrado
}
