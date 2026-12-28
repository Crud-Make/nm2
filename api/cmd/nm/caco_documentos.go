package main

import (
	"context"
	"fmt"
	"log/slog"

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
	river.AddWorker(workers, &cacoproativo.Documentos{Modelo: m.modelo, Pendentes: documentosPendentes(pool, midias), Negar: orquestrador.GravarNegada(pool),
		Portas: cacoproativo.Portas{Registrar: agente.CacoRegistrar(pool), Executar: agente.CacoExecutar(pool),
			Avisar: agente.CacoAvisar(pool, usuario.New(pool).Nomes), TetoEstourado: teto.Estourado, SomarGasto: teto.Somar,
			Suspenso: cacoSuspenso(pool), TetoNivel: cacoTetoNivel(pool)}})
	return cacoproativo.DocumentosPeriodico()
}

// documentosPendentes: anexos do último dia ainda sem a marca doc:<hash>; responsável é o advogado ativo do cliente,
// senão o admin ativo mais antigo. Cliente travado fica aguardando; ao autorizar, a janela conta da autorização.
// Arquivo sem texto fica de fora e sai da janela de um dia. O importado que não veio de conversa (tarefa ou Doc do
// ClickUp) só vai ao modelo se já está na memória do cliente, que é a autorização do indexarNoCaco (spec 100, item 7).
func documentosPendentes(pool *pgxpool.Pool, midias *midia.Modulo) func(context.Context) ([]cacoproativo.Documento, error) {
	return func(ctx context.Context) ([]cacoproativo.Documento, error) {
		rows, err := pool.Query(ctx, `SELECT a.tenant_id, a.cliente_id, a.processo_id, a.midia_id, a.hash_arquivo, a.nome,
			coalesce((SELECT u.id FROM clientes c JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.advogado_id AND u.ativo
			          WHERE c.tenant_id = a.tenant_id AND c.id = a.cliente_id),
			         (SELECT u.id FROM usuarios u WHERE u.tenant_id = a.tenant_id AND u.papel = 'admin' AND u.ativo ORDER BY u.criado_em LIMIT 1))
			FROM anexos_cliente a
			JOIN clientes cl ON cl.tenant_id = a.tenant_id AND cl.id = a.cliente_id AND cl.processamento_autorizado
			JOIN midias m ON m.tenant_id = a.tenant_id AND m.id = a.midia_id
			WHERE greatest(a.criado_em, cl.processamento_alterado_em) > now() - interval '1 day' AND a.hash_arquivo IS NOT NULL
			  AND (a.origem = 'agente' OR a.origem = 'importacao' AND (m.mensagem_id IS NOT NULL OR EXISTS (
			    SELECT 1 FROM fontes_conhecimento f WHERE f.tenant_id = a.tenant_id AND f.cliente_id = a.cliente_id AND f.hash_conteudo = a.hash_arquivo)))
			  AND NOT EXISTS (SELECT 1 FROM caco_config s WHERE s.tenant_id = a.tenant_id AND s.suspenso_em IS NOT NULL)
			  AND NOT EXISTS (SELECT 1 FROM caco_acoes k WHERE k.tenant_id = a.tenant_id AND k.chave = 'doc:' || a.hash_arquivo)
			ORDER BY a.criado_em LIMIT 20`)
		if err != nil {
			return nil, fmt.Errorf("documentos do caco: %w", err)
		}
		var ds []cacoproativo.Documento
		for rows.Next() {
			var d cacoproativo.Documento
			var mid = d.Cliente
			if err := rows.Scan(&d.Tenant, &d.Cliente, &d.Processo, &mid, &d.Hash, &d.Nome, &d.Responsavel); err != nil {
				return nil, fmt.Errorf("documento do caco: %w", err)
			}
			if !d.Responsavel.Valid {
				// sem advogado nem admin ativo não há a quem avisar no chat; fica no log
				slog.WarnContext(ctx, "caco: documento sem responsável", "tenant_id", d.Tenant.String())
				continue
			}
			dados, err := midias.Ler(d.Tenant, mid, 20<<20)
			if err == nil {
				d.Texto, err = conhecimento.TextoDe(ctx, dados)
			}
			if err != nil {
				// sem texto: o worker marca como lido e avisa o responsável no chat
				slog.WarnContext(ctx, "caco: texto do documento", "tenant_id", d.Tenant.String(), "erro", err)
				d.Texto = ""
			}
			ds = append(ds, d)
		}
		return ds, rows.Err()
	}
}
