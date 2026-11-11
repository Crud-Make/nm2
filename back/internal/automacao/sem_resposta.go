package automacao

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/agente"
	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
)

// lote é o LIMIT das queries da varredura; página cheia quer dizer que pode haver mais.
const lote = 100

// VarrerArgs é o job periódico do gatilho "sem resposta há N horas" (item 5).
type VarrerArgs struct{}

// Kind identifica o job no River.
func (VarrerArgs) Kind() string { return "automacao.varrer_sem_resposta" }

// Varredor é o worker da varredura.
type Varredor struct {
	river.WorkerDefaults[VarrerArgs]
	m *Modulo
}

// NewVarredor recebe o módulo do main.
func NewVarredor(m *Modulo) *Varredor { return &Varredor{m: m} }

// Work percorre todas as regras ligadas de todos os escritórios por cursor, sem teto.
func (v *Varredor) Work(ctx context.Context, _ *river.Job[VarrerArgs]) error {
	return v.m.varrer(ctx, time.Now())
}

// VarreduraPeriodica roda a varredura a cada 5 min.
func VarreduraPeriodica() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(5*time.Minute), func() (river.JobArgs, *river.InsertOpts) {
		return VarrerArgs{}, nil
	}, nil)
}

func (m *Modulo) varrer(ctx context.Context, agora time.Time) error {
	depois := pgtype.UUID{Valid: true}
	for {
		linhas, err := db.New(m.pool).RegrasSemRespostaAtivas(ctx, depois)
		if err != nil {
			return fmt.Errorf("regras sem resposta: %w", err)
		}
		for _, l := range linhas {
			r := regraSemResposta{id: l.ID, tenantID: l.TenantID}
			if err := decodificar(l.ConfigGatilho, l.Condicoes, []byte("[]"), &r.cfg, &r.condicoes, new([]acao.Config)); err != nil {
				return fmt.Errorf("regra %s: %w", l.ID, err)
			}
			if err := m.varrerRegra(ctx, r, agora); err != nil {
				return err
			}
		}
		if len(linhas) < lote {
			return nil
		}
		depois = linhas[len(linhas)-1].ID
	}
}

type regraSemResposta struct {
	id, tenantID pgtype.UUID
	cfg          ConfigGatilho
	condicoes    []ItemCondicao
}

// varrerRegra lê as conversas paradas da regra página a página, pelo módulo conversa (dono das tabelas).
func (m *Modulo) varrerRegra(ctx context.Context, r regraSemResposta, agora time.Time) error {
	f := conversa.FiltroSemResposta{
		Limite: agora.Add(-time.Duration(r.cfg.Horas) * time.Hour), Direcao: r.cfg.Direcao, CursorEm: time.Unix(0, 0),
	}
	for {
		pagina, err := conversa.ConversasSemResposta(ctx, m.pool, r.tenantID, f)
		if err != nil {
			return err
		}
		cobrar, err := semRetorno(ctx, m.pool, r.tenantID, pagina)
		if err != nil {
			return err
		}
		if len(cobrar) > 0 {
			if err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error { return dispararPagina(ctx, tx, r, cobrar) }); err != nil {
				return err
			}
		}
		if len(pagina) < conversa.TamanhoPaginaSemResposta {
			return nil
		}
		f.CursorEm, f.CursorID = pagina[len(pagina)-1].UltimaMensagemEm, pagina[len(pagina)-1].ID
	}
}

// dispararPagina dispara a regra uma vez por âncora (a última mensagem real): mensagem nova rearma. A âncora fica
// registrada mesmo sem casar as condições, para a mesma conversa não disparar depois com outra etiqueta.
func dispararPagina(ctx context.Context, tx pgx.Tx, r regraSemResposta, pagina []conversa.SemResposta) error {
	q := db.New(tx)
	ids := make([]pgtype.UUID, len(pagina))
	ancoras := make([]pgtype.Timestamptz, len(pagina))
	for i, c := range pagina {
		ids[i], ancoras[i] = c.ID, pgtype.Timestamptz{Time: c.Ancora, Valid: true}
	}
	novas, err := q.RegistrarDisparosTempo(ctx, db.RegistrarDisparosTempoParams{TenantID: r.tenantID, RegraID: r.id, ConversaIds: ids, Ancoras: ancoras})
	if err != nil {
		return fmt.Errorf("registrar disparos: %w", err)
	}
	var chaves []string
	var conversas []pgtype.UUID
	for _, c := range pagina {
		al := alvo{Canal: c.Canal, Origem: c.Origem, Etiquetas: c.Etiquetas}
		if slices.Contains(novas, c.ID) && passa(r.cfg, r.condicoes, al) {
			chaves = append(chaves, c.ID.String()+"|"+c.Ancora.UTC().Format(time.RFC3339Nano))
			conversas = append(conversas, c.ID)
		}
	}
	if len(chaves) == 0 {
		return nil
	}
	execucoes, err := q.InserirExecucoesDaRegra(ctx, db.InserirExecucoesDaRegraParams{TenantID: r.tenantID, RegraID: r.id, Chaves: chaves, ConversaIds: conversas})
	if err != nil {
		return fmt.Errorf("gravar execuções: %w", err)
	}
	return enfileirar(ctx, tx, jobsDe(r.tenantID, execucoes))
}

// semRetorno tira da página as conversas com retorno combinado vivo ou disparado há menos de 24 h: o agente já cobra
// o que combinou (spec 028, cenário 11). Sem registrar a âncora: passadas as 24 h, a conversa volta a contar.
func semRetorno(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, pagina []conversa.SemResposta) ([]conversa.SemResposta, error) {
	ids := make([]pgtype.UUID, len(pagina))
	for i, c := range pagina {
		ids[i] = c.ID
	}
	com, err := agente.ConversasComRetorno(ctx, pool, tenant, ids)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(pagina), func(c conversa.SemResposta) bool { return com[c.ID] }), nil
}
