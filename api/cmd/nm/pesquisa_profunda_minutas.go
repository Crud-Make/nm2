package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// buscasPesquisa liga à pesquisa profunda do MinutoNM (spec 066-E) o acervo de legislação, a base do escritório e o
// teto de gasto, sem o minutas importar outros módulos.
func buscasPesquisa(cfg config.Config, pool *pgxpool.Pool, base *conhecimento.Servico) minutas.BuscasPesquisa {
	return minutas.BuscasPesquisa{
		Nomes: minutas.NomesComPalavra(nomesDoEscritorio(pool)),
		Lei: func(ctx context.Context, q string) ([]minutas.ArtigoLido, error) {
			achados, err := producao.BuscarArtigos(ctx, pool, q, "")
			out := make([]minutas.ArtigoLido, 0, len(achados))
			for _, a := range achados {
				out = append(out, minutas.ArtigoLido{Norma: a.Norma, Numero: a.Numero, Texto: a.Texto})
			}
			return out, err
		},
		Base: func(ctx context.Context, tenant pgtype.UUID, q string) ([]minutas.TrechoBase, error) {
			// Papel vazio busca em todas as fontes; ensaio não grava a consulta como se fosse do agente.
			// Sem pessoa: a correção do Caco que cita tarefa de espaço privado fica de fora.
			r, err := semCorrecaoPrivada(pool, func(ctx context.Context, tenant, _ pgtype.UUID, q string, limite int) (conhecimento.Resultado, error) {
				return base.Buscar(ctx, tenant, "", q, limite, true)
			})(ctx, tenant, pgtype.UUID{}, q, 3)
			out := make([]minutas.TrechoBase, 0, len(r.Itens))
			for _, t := range r.Itens {
				out = append(out, minutas.TrechoBase{Fonte: t.Fonte, Conteudo: t.Conteudo})
			}
			return out, err
		},
		Teto: minutas.Teto{
			Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
				return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
			},
			Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
				agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "pesquisa_profunda", centavos)
			},
		},
	}
}
