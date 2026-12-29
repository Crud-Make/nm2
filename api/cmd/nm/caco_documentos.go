package main

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// ligarCacoDocumentos registra a leitura dos documentos novos da pasta pelo Caco (spec 084).
func ligarCacoDocumentos(cfg config.Config, workers *river.Workers, pool *pgxpool.Pool, m modulos, midias *midia.Modulo) *river.PeriodicJob {
	teto := tetoInterno(cfg, pool)
	river.AddWorker(workers, &cacoproativo.Documentos{Modelo: m.modelo, Pendentes: cacoproativo.DocumentosPendentes(pool, textoDaMidia(midias)), Negar: orquestrador.GravarNegada(pool),
		Portas: cacoproativo.Portas{Registrar: agente.CacoRegistrar(pool), Executar: agente.CacoExecutar(pool),
			Avisar: agente.CacoAvisar(pool, usuario.New(pool).Nomes), TetoEstourado: teto.Estourado, SomarGasto: teto.Somar,
			Suspenso: cacoSuspenso(pool), TetoNivel: cacoTetoNivel(pool)}})
	return cacoproativo.DocumentosPeriodico()
}

// textoDaMidia lê o arquivo da mídia e tira o texto pela base de conhecimento.
func textoDaMidia(midias *midia.Modulo) func(context.Context, pgtype.UUID, pgtype.UUID) (string, error) {
	return func(ctx context.Context, tenant, id pgtype.UUID) (string, error) {
		dados, err := midias.Ler(tenant, id, 20<<20)
		if err != nil {
			return "", err
		}
		return conhecimento.TextoDe(ctx, dados)
	}
}
