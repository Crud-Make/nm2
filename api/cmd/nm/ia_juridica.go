package main

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/config"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// montarIAJuridica liga a IA Jurídica (spec 034-C) ao provedor (decisão 010), ao teto (spec 023) e à
// anonimização das minutas (spec 019, itens 7 e 14); banco e nomes servem o Caco da Produção (spec 090).
func montarIAJuridica(cfg config.Config, pool *pgxpool.Pool, nomes producao.Nomes, m modulos) *producao.IAJuridica {
	return &producao.IAJuridica{
		Modelo:   m.modelo,
		TemChave: m.chaves.Fonte().De(chaves.OpenAI).Tem,
		Teto: producao.Teto{
			Estourado: func(ctx context.Context, tenant pgtype.UUID) bool {
				return agente.TetoEstourado(ctx, pool, tenant, cfg.IATetoMensalDolares)
			},
			Somar: func(ctx context.Context, tenant pgtype.UUID, centavos float64) {
				agente.SomarGastoIA(ctx, pool, tenant, cfg.IATetoMensalDolares, "ia_juridica", centavos)
			},
		},
		Tarja:         func() producao.Tarjador { return minutas.NovaTarja() },
		TarjaPergunta: tarjaDaPergunta(pool),
		Banco:         pool,
		Nomes:         nomes,
	}
}

// Produção Jurídica (decisão 020).
func init() {
	registrar(func(d dependencias) []rota.Rota { return rotasDaProducao(d.cfg, d.pool, d.fila, d.usuarios, d.m) })
}

// rotasDaProducao junta a Produção Jurídica (034-A), a fundamentação (034-B), a IA Jurídica (034-C) e o Caco da
// Produção (090: redigir e reescrever trecho, nas rotas da IA Jurídica).
func rotasDaProducao(cfg config.Config, pool *pgxpool.Pool, fila *river.Client[pgx.Tx], usuarios *usuario.Modulo, m modulos) []rota.Rota {
	v := usuarios.Validador()
	r := producao.Rotas(v, pool, usuarios.Nomes)
	r = append(r, producao.RotasLegislacao(v, pool, montarFundamentador(cfg, pool, m.modelo).Embedando(embedderDaPlataforma(m.chaves.Fonte())), producao.FilaDoRiver(fila))...)
	return append(r, montarIAJuridica(cfg, pool, usuarios.Nomes, m).Rotas(v)...)
}
