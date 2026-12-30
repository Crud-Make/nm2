package orquestrador

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/pesquisas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// limiteConsultas é o padrão e o teto de GET /v1/agente-interno/consultas.
const limiteConsultas = 100

// ConsultaAgenteInterno é uma ferramenta que o agente interno executou, como o contrato entrega (spec 089).
type ConsultaAgenteInterno struct {
	CriadaEm   time.Time `json:"criadaEm"`
	Usuario    string    `json:"usuario,omitempty"`
	Ferramenta string    `json:"ferramenta"`
	Resultado  string    `json:"resultado"`
	Itens      int32     `json:"itens"`
	Fontes     []string  `json:"fontes"`
	Motivo     string    `json:"motivo,omitempty"`
	// Só na consulta a julgado e a lei (spec 115, item 12a, e spec 116, item 14).
	Enviado string       `json:"enviado,omitempty"`
	DurMs   *int64       `json:"durMs,omitempty"`
	Alvo    *equipe.Alvo `json:"alvo,omitempty"` // de quem foi, só pelo ID (spec 116, item 13)
}

// resultadosConsulta são os valores aceitos no filtro resultado.
var resultadosConsulta = map[string]bool{"ok": true, "erro": true, "recusada": true, "negada": true}

// ListarConsultas devolve as últimas consultas do tenant, da mais recente, com o nome de quem perguntou; resultado
// vazio traz todas.
func ListarConsultas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, resultado string, lim int32) ([]ConsultaAgenteInterno, error) {
	rs, err := db.New(pool).ListarConsultasAgenteInterno(ctx, db.ListarConsultasAgenteInternoParams{TenantID: tenant,
		Resultado: pgtype.Text{String: resultado, Valid: resultado != ""}, Limite: lim})
	if err != nil {
		return nil, fmt.Errorf("listar consultas do agente interno: %w", err)
	}
	cs := make([]ConsultaAgenteInterno, 0, len(rs))
	for _, r := range rs {
		envio, alvo := equipe.LerParametros(r.Parametros)
		_, enviado := pesquisas.OQueSaiu(r.Ferramenta, envio)
		cs = append(cs, ConsultaAgenteInterno{CriadaEm: r.CriadaEm.Time, Usuario: r.Usuario, Ferramenta: r.Ferramenta, Resultado: r.Resultado,
			Itens: r.Itens, Fontes: r.Fontes, Motivo: r.Motivo, Enviado: enviado, DurMs: envio.DurMs, Alvo: alvo})
	}
	return cs, nil
}

// RotasConsultas entrega GET /v1/agente-interno/consultas: a fiscalização do agente, só admin.
func RotasConsultas(v sessao.Validador, pool *pgxpool.Pool) []rota.Rota {
	h := func(w http.ResponseWriter, r *http.Request) {
		lim := int64(limiteConsultas)
		if s := r.URL.Query().Get("limite"); s != "" {
			n, err := strconv.ParseInt(s, 10, 32)
			if err != nil || n < 1 || n > limiteConsultas {
				sessao.Problema(w, http.StatusBadRequest, "limite deve ser de 1 a 100")
				return
			}
			lim = n
		}
		res := r.URL.Query().Get("resultado")
		if res != "" && !resultadosConsulta[res] {
			sessao.Problema(w, http.StatusBadRequest, "resultado deve ser ok, erro, recusada ou negada")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		cs, err := ListarConsultas(r.Context(), pool, quem.TenantID, res, int32(lim))
		if err != nil {
			falhar(w, r, "consultas do agente interno", err)
			return
		}
		responder(w, map[string]any{"itens": cs})
	}
	return []rota.Rota{{Metodo: http.MethodGet, Caminho: "/v1/agente-interno/consultas",
		Handler: sessao.Proteger(v, sessao.Admin, limite.Novo(120, time.Minute), h)}}
}
