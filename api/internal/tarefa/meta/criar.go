package meta

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EntradaMeta é o corpo do criarMeta (EntradaMeta).
type EntradaMeta struct {
	Nome      *string        `json:"nome"`
	PastaID   *pgtype.UUID   `json:"pastaId"`
	Descricao *string        `json:"descricao"`
	Cor       *string        `json:"cor"`
	Prazo     *string        `json:"prazo"`
	Privada   *bool          `json:"privada"`
	DonoIDs   *[]pgtype.UUID `json:"donoIds"`
	// Chave é a Idempotency-Key do POST (nula = sem repetição protegida).
	Chave pgtype.UUID `json:"-"`
}

// CriarMeta cria a meta com o próximo número do escritório; sem donoIds, o dono é quem cria. A mesma chave de quem
// criou devolve a já criada; a de outra pessoa é 422.
func CriarMeta(ctx context.Context, b tarefa.Transacional, d tarefa.Donos, quem sessao.Identidade, e EntradaMeta) (tarefa.Meta, error) {
	prazo, err := conferirMeta(e.Nome, e.Descricao, e.Cor, e.Prazo)
	if err != nil {
		return tarefa.Meta{}, err
	}
	donos := []pgtype.UUID{quem.UsuarioID}
	if e.DonoIDs != nil {
		donos = *e.DonoIDs
	}
	if err := conferirDonos(ctx, d, quem.TenantID, donos); err != nil {
		return tarefa.Meta{}, err
	}
	var id pgtype.UUID
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.CriarMeta(ctx, db.CriarMetaParams{
			TenantID: quem.TenantID, PastaID: ouPadrao(e.PastaID, pgtype.UUID{}), Nome: *e.Nome, Descricao: ouPadrao(e.Descricao, ""),
			Cor: tarefa.TextoDe(e.Cor), Prazo: prazo, Privada: ouPadrao(e.Privada, false), CriadoPor: quem.UsuarioID, Chave: e.Chave,
		})
		if errors.Is(err, pgx.ErrNoRows) && e.Chave.Valid {
			id, err = metaDaChave(ctx, q, quem, e.Chave)
			return err
		}
		if err != nil {
			return campoDaFK(fmt.Errorf("criar meta: %w", err), "pastaId")
		}
		id = m.ID
		return trocarDonos(ctx, q, quem.TenantID, id, donos)
	})
	if err != nil {
		return tarefa.Meta{}, err
	}
	return metaMontada(ctx, b, d, quem, id)
}

// metaDaChave devolve a meta já criada com a chave, só se foi a mesma pessoa (a de outra vazaria).
func metaDaChave(ctx context.Context, q *db.Queries, quem sessao.Identidade, chave pgtype.UUID) (pgtype.UUID, error) {
	m, err := q.MetaPorChave(ctx, db.MetaPorChaveParams{TenantID: quem.TenantID, Chave: chave})
	if err != nil {
		return m.ID, fmt.Errorf("meta pela chave: %w", err)
	}
	if m.CriadoPor != quem.UsuarioID {
		return m.ID, errChaveMetaDeOutro
	}
	return m.ID, nil
}

// conferirMeta valida nome, descrição, cor e prazo (nil passa) e devolve o prazo como date.
func conferirMeta(nome, descricao, cor, prazo *string) (pgtype.Date, error) {
	var p pgtype.Date
	if nome != nil && conferirTextoMeta(nome, "nome", 1, 120) != nil {
		return p, regraCampoMeta("Nome da meta inválido", "nome")
	}
	if descricao != nil && (len([]rune(*descricao)) > 2000 || tarefa.TemNUL(*descricao)) {
		return p, regraCampoMeta("Descrição grande demais", "descricao")
	}
	if cor != nil && !tarefa.PadraoCor.MatchString(*cor) {
		return p, regraCampoMeta("Cor inválida", "cor")
	}
	if prazo != nil {
		t, err := time.Parse(time.DateOnly, *prazo)
		if err != nil {
			return p, regraCampoMeta("Prazo inválido", "prazo")
		}
		p = pgtype.Date{Time: t, Valid: true}
	}
	return p, nil
}

// conferirDonos: até 20, sem repetir, todos da equipe do escritório (422 em donoIds).
func conferirDonos(ctx context.Context, d tarefa.Donos, tenant pgtype.UUID, ids []pgtype.UUID) error {
	vistos := make(map[pgtype.UUID]bool, len(ids))
	for _, id := range ids {
		if !id.Valid || vistos[id] {
			return regraCampoMeta("Dono repetido ou inválido", "donoIds")
		}
		vistos[id] = true
	}
	if len(ids) > maxDonosMeta {
		return regraCampoMeta("A meta tem até 20 donos", "donoIds")
	}
	nomes, err := d.Nomes(ctx, tenant, ids)
	if err != nil {
		return fmt.Errorf("donos da meta: %w", err)
	}
	if len(nomes) != len(ids) {
		return regraCampoMeta("Dono fora da equipe", "donoIds")
	}
	return nil
}

func trocarDonos(ctx context.Context, q *db.Queries, tenant, meta pgtype.UUID, ids []pgtype.UUID) error {
	err := q.TrocarDonosMeta(ctx, db.TrocarDonosMetaParams{TenantID: tenant, MetaID: meta, UsuarioIds: ids})
	if err != nil {
		return campoDaFK(fmt.Errorf("donos da meta: %w", err), "donoIds")
	}
	return nil
}

// campoDaFK troca a FK composta violada (referência de outro tenant, 23503) pelo 422 com o campo.
func campoDaFK(err error, campo string) error {
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok && pe.Code == "23503" {
		return regraCampoMeta("Referência fora do escritório", campo)
	}
	return err
}

// metaMontada relê a meta para a resposta das escritas, sem o histórico.
func metaMontada(ctx context.Context, b tarefa.Banco, d tarefa.Donos, quem sessao.Identidade, id pgtype.UUID) (tarefa.Meta, error) {
	m, err := metaVisivel(ctx, db.New(b), quem, id)
	if err != nil {
		return tarefa.Meta{}, err
	}
	ms, err := tarefa.MontarMetas(ctx, b, d, quem, []db.Meta{m.Meta}, false)
	if err != nil {
		return tarefa.Meta{}, err
	}
	return ms[0], nil
}

func ouPadrao[T any](v *T, padrao T) T {
	if v == nil {
		return padrao
	}
	return *v
}

func criarMetaHTTP(b tarefa.Transacional, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chave, ok := tarefa.ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var e EntradaMeta
		if err := tarefa.LerCorpo(r, &e); err != nil || e.Nome == nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		e.Chave = chave
		quem, _ := sessao.Ler(r.Context())
		m, err := CriarMeta(r.Context(), b, d, quem, e)
		responderMeta(w, r, "criar meta", http.StatusCreated, m, err)
	}
}
