package agente

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FerramentaChaveConsulta é o nome gravado no registro quando o admin troca a chave (spec 094, cenário 33).
const FerramentaChaveConsulta = "trocar_consulta_estruturada"

// ConsultaEstruturada é a chave do Caco que liga a consulta estruturada por escritório (caco_config, padrão desligada,
// lida a cada chamada; spec 094, cenário 33).
type ConsultaEstruturada struct {
	pool *pgxpool.Pool
	// auditar grava a troca em consultas_agente_interno (orquestrador, ligado no cmd/nm); falhar só loga.
	auditar func(ctx context.Context, quem sessao.Identidade, r equipe.Registro)
}

// NovaConsultaEstruturada recebe o pool e quem audita a troca.
func NovaConsultaEstruturada(pool *pgxpool.Pool, auditar func(context.Context, sessao.Identidade, equipe.Registro)) *ConsultaEstruturada {
	return &ConsultaEstruturada{pool: pool, auditar: auditar}
}

// Ligada diz se a consulta estruturada está ligada no tenant; sem linha de config, desligada.
func (c *ConsultaEstruturada) Ligada(ctx context.Context, tenant pgtype.UUID) (bool, error) {
	l, err := db.New(c.pool).LerConsultaEstruturada(ctx, tenant)
	if err != nil {
		return false, fmt.Errorf("ler consulta estruturada: %w", err)
	}
	return l, nil
}

// Trocar liga ou desliga a chave no tenant e devolve o valor gravado (repetir é idempotente).
func (c *ConsultaEstruturada) Trocar(ctx context.Context, tenant pgtype.UUID, ligada bool) (bool, error) {
	l, err := db.New(c.pool).TrocarConsultaEstruturada(ctx, db.TrocarConsultaEstruturadaParams{TenantID: tenant, Ligada: ligada})
	if err != nil {
		return false, fmt.Errorf("trocar consulta estruturada: %w", err)
	}
	return l, nil
}

// Rotas são GET e PUT /v1/caco/consulta-estruturada, só admin (60/min e 30/min, corpo até 1 KiB).
func (c *ConsultaEstruturada) Rotas(v sessao.Validador) []rota.Rota {
	const caminho = "/v1/caco/consulta-estruturada"
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: caminho, Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(60, time.Minute), c.ver)},
		{Metodo: http.MethodPut, Caminho: caminho, Handler: sessao.LimitarCorpo(1<<10,
			sessao.Proteger(v, sessao.Admin, limite.Novo(30, time.Minute), c.trocar))},
	}
}

type estadoChave struct {
	Ligada *bool `json:"ligada"`
}

func (c *ConsultaEstruturada) ver(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	l, err := c.Ligada(r.Context(), quem.TenantID)
	if err != nil {
		falhar(w, r, "ver consulta estruturada", err)
		return
	}
	responder(w, http.StatusOK, estadoChave{Ligada: &l})
}

// trocar grava a chave e audita a troca (ok com o valor novo no motivo: ligada ou desligada).
func (c *ConsultaEstruturada) trocar(w http.ResponseWriter, r *http.Request) {
	var e estadoChave
	if !lerCorpo(w, r, 1<<10, &e) {
		return
	}
	if e.Ligada == nil {
		sessao.Problema(w, http.StatusBadRequest, "ligada obrigatorio")
		return
	}
	quem, _ := sessao.Ler(r.Context())
	l, err := c.Trocar(r.Context(), quem.TenantID, *e.Ligada)
	if err != nil {
		falhar(w, r, "trocar consulta estruturada", err)
		return
	}
	motivo := "desligada"
	if l {
		motivo = "ligada"
	}
	if c.auditar != nil {
		c.auditar(r.Context(), quem, equipe.Registro{Ferramenta: FerramentaChaveConsulta, Resultado: equipe.ResultadoOk,
			Motivo: motivo, Origem: "http", Fontes: []string{}})
	}
	responder(w, http.StatusOK, estadoChave{Ligada: &l})
}
