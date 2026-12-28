package agente

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// CacoAlvos devolve os tenants com a rodada do Caco ligada e dentro do horário (spec 078), já marcando a rodada.
func CacoAlvos(pool *pgxpool.Pool) func(context.Context, time.Time) ([]caco.Alvo, error) {
	return func(ctx context.Context, agora time.Time) ([]caco.Alvo, error) {
		q := db.New(pool)
		ts, err := q.ListarTenantsCacoLigado(ctx)
		if err != nil {
			return nil, fmt.Errorf("tenants do caco: %w", err)
		}
		h := int16(agora.Hour())
		var alvos []caco.Alvo
		for _, t := range ts {
			if h < t.HoraInicio || h >= t.HoraFim {
				continue
			}
			if err := q.MarcarCacoRodada(ctx, t.TenantID); err != nil {
				return nil, fmt.Errorf("marcar rodada do caco: %w", err)
			}
			resp, err := q.CacoResponsavel(ctx, t.TenantID)
			if err != nil {
				continue // escritório sem admin ativo: ninguém para avisar
			}
			alvos = append(alvos, caco.Alvo{Tenant: t.TenantID, Responsavel: resp})
		}
		return alvos, nil
	}
}

// CacoRegistrar grava a ação em caco_acoes; chave repetida no dia devolve novo=false.
func CacoRegistrar(pool *pgxpool.Pool) func(context.Context, caco.Alvo, pgtype.UUID, caco.Acao, string) (pgtype.UUID, bool, error) {
	return func(ctx context.Context, a caco.Alvo, rodada pgtype.UUID, acao caco.Acao, chave string) (pgtype.UUID, bool, error) {
		return registrarAcao(ctx, pool, a, rodada, acao, chave)
	}
}

func registrarAcao(ctx context.Context, b db.DBTX, a caco.Alvo, rodada pgtype.UUID, acao caco.Acao, chave string) (pgtype.UUID, bool, error) {
	r, err := db.New(b).InserirCacoAcao(ctx, db.InserirCacoAcaoParams{TenantID: a.Tenant, RodadaID: rodada,
		Tipo: acao.Tipo, Alvo: acao.Alvo, Chave: chave, Resumo: acao.Resumo})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, false, fmt.Errorf("registrar ação do caco: %w", err)
	}
	return r.ID, true, nil
}

// RotasCaco são GET /v1/caco/acoes, POST /v1/caco/acoes/{id}/desfazer e GET/PUT /v1/caco/config (spec 078).
func RotasCaco(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	p := func(papel sessao.Papel, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(120, time.Minute), h)
	}
	p30 := func(papel sessao.Papel, h http.HandlerFunc) http.HandlerFunc { // escrita: 30/min no contrato
		return sessao.Proteger(v, papel, limite.Novo(30, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/caco/acoes", Handler: p(sessao.Atendente, cacoListar(pool))},
		{Metodo: http.MethodPost, Caminho: "/v1/caco/acoes/{id}/desfazer", Handler: p30(sessao.Atendente, cacoDesfazer(pool))},
		{Metodo: http.MethodGet, Caminho: "/v1/caco/config", Handler: p(sessao.Atendente, cacoVerConfig(pool))},
		{Metodo: http.MethodPut, Caminho: "/v1/caco/config", Handler: sessao.LimitarCorpo(1<<10, p30(sessao.Admin, cacoSalvarConfig(pool)))},
	}
}

type cacoAcaoJSON struct {
	ID           string     `json:"id"`
	Tipo         string     `json:"tipo"`
	Alvo         string     `json:"alvo"`
	Resumo       string     `json:"resumo"`
	PodeDesfazer bool       `json:"podeDesfazer"`
	DesfeitaEm   *time.Time `json:"desfeitaEm,omitempty"`
	CriadaEm     time.Time  `json:"criadaEm"`
}

var errAcaoNaoEncontrada = errors.New("ação do caco não encontrada")

// vePrivado: gestor e admin veem a tarefa de todo espaço (tarefa.podeVerPrivado).
func vePrivado(quem sessao.Identidade) bool { return quem.Papel.Alcanca(sessao.Gestor) }

func cacoListar(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		as, err := db.New(pool).ListarCacoAcoes(r.Context(), db.ListarCacoAcoesParams{TenantID: quem.TenantID,
			VePrivado: vePrivado(quem), UsuarioID: quem.UsuarioID, Limite: 100})
		if err != nil {
			falhar(w, r, "listar acoes do caco", err)
			return
		}
		itens := make([]cacoAcaoJSON, len(as))
		for i, a := range as {
			itens[i] = cacoAcaoJSON{ID: a.ID.String(), Tipo: a.Tipo, Alvo: a.Alvo, Resumo: a.Resumo,
				PodeDesfazer: !a.DesfeitaEm.Valid && a.Tipo != "avisar", CriadaEm: a.CriadaEm.Time}
			if a.DesfeitaEm.Valid {
				itens[i].DesfeitaEm = &a.DesfeitaEm.Time
			}
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}

// cacoDesfazer marca a ação desfeita e, na mesma transação, apaga a tarefa ou resolve a pendência que ela criou.
// A ação sobre tarefa que a pessoa não vê é 404, igual à que não existe.
func cacoDesfazer(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, "acao nao encontrada")
			return
		}
		err := pgx.BeginFunc(r.Context(), pool, func(tx pgx.Tx) error {
			q := db.New(tx)
			ve, err := q.CacoAcaoVisivel(r.Context(), db.CacoAcaoVisivelParams{TenantID: quem.TenantID, ID: id,
				VePrivado: vePrivado(quem), UsuarioID: quem.UsuarioID})
			if err != nil {
				return err
			}
			if !ve {
				return errAcaoNaoEncontrada
			}
			a, err := q.DesfazerCacoAcao(r.Context(), db.DesfazerCacoAcaoParams{TenantID: quem.TenantID, ID: id})
			if err != nil {
				return err
			}
			return cacoDesfazerCriado(r.Context(), tx, quem, a)
		})
		if errors.Is(err, errAcaoNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, "acao nao encontrada")
			return
		}
		if errors.Is(err, pgx.ErrNoRows) { // a pessoa vê a ação, então ela já foi desfeita
			sessao.Problema(w, http.StatusConflict, "acao nao pode ser desfeita")
			return
		}
		if err != nil {
			falhar(w, r, "desfazer acao do caco", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type cacoConfigJSON struct {
	Ligado     bool  `json:"ligado"`
	HoraInicio int16 `json:"horaInicio"`
	HoraFim    int16 `json:"horaFim"`
}

// cacoVerConfigJSON é a config lida com o estado da emergência e o teto (spec 092); o PUT segue com cacoConfigJSON.
type cacoVerConfigJSON struct {
	cacoConfigJSON
	Suspenso   bool       `json:"suspenso"`
	SuspensoEm *time.Time `json:"suspensoEm,omitempty"`
	TetoNivel  int16      `json:"tetoNivel"`
}

func cacoVerConfig(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenant, _ := sessao.TenantID(r.Context())
		c, err := db.New(pool).LerCacoConfig(r.Context(), tenant)
		if err != nil {
			falhar(w, r, "ler config do caco", err)
			return
		}
		out := cacoVerConfigJSON{cacoConfigJSON: cacoConfigJSON{c.Ligado, c.HoraInicio, c.HoraFim}, Suspenso: c.Suspenso, TetoNivel: c.TetoNivel}
		if c.SuspensoEm.Valid {
			out.SuspensoEm = &c.SuspensoEm.Time
		}
		responder(w, http.StatusOK, out)
	}
}

func cacoSalvarConfig(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c cacoConfigJSON
		if !lerCorpo(w, r, 1<<10, &c) {
			return
		}
		if c.HoraInicio < 0 || c.HoraFim > 23 || c.HoraInicio >= c.HoraFim {
			sessao.Problema(w, http.StatusBadRequest, "horario invalido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		if err := db.New(pool).SalvarCacoConfig(r.Context(), db.SalvarCacoConfigParams{TenantID: tenant, Ligado: c.Ligado,
			HoraInicio: c.HoraInicio, HoraFim: c.HoraFim}); err != nil {
			falhar(w, r, "salvar config do caco", err)
			return
		}
		responder(w, http.StatusOK, c)
	}
}
