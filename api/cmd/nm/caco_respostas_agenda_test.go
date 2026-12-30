package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func init() { semeadoresDaBateria = append(semeadoresDaBateria, semearAgenda, semearArquivadas) }

// semearAgenda marca para amanhã uma reunião e uma vistoria do Rui e um compromisso da Lia; sem prazo, não entram nas listas do que vence.
func semearAgenda(t *testing.T, pool *pgxpool.Pool, p pessoasDaBateria) {
	t.Helper()
	for _, x := range []struct {
		dono       pgtype.UUID
		oQue, tipo string
		hora       int
	}{{p.Rui.UsuarioID, "Alinhar a perícia com o contador", "reuniao", 10}, {p.Rui.UsuarioID, "Vistoria no galpão da Mooca", "compromisso", 15},
		{p.Lia.UsuarioID, "Visita ao cartório de Itaquera", "compromisso", 9}} {
		gravarTeste(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, tipo, inicio)
			VALUES ($1, $2, 'pessoa', $3, $4, (`+hojeSQL+` + 1 + make_interval(hours => $5)) AT TIME ZONE 'America/Sao_Paulo')`,
			p.Rui.TenantID, x.oQue, x.dono, x.tipo, x.hora)
	}
}

// semearArquivadas grava pastas arquivadas, que não contam na carteira dos casos antigos: a do Ivo e as de duas clientes de mesmo nome, cada uma
// com uma tarefa já concluída.
func semearArquivadas(t *testing.T, pool *pgxpool.Pool, p pessoasDaBateria) {
	t.Helper()
	pasta := func(nome string, advogado pgtype.UUID) pgtype.UUID {
		return novoID(t, pool, `INSERT INTO clientes (tenant_id, nome, area, status, advogado_id, estagiario_id, arquivado_em)
			VALUES ($1, $2, 'civel', 'em_andamento', $3, $4, now()) RETURNING id`, p.Rui.TenantID, nome, advogado, p.Rui.UsuarioID)
	}
	pasta("Ivo Tamarindo Leal", p.Lia.UsuarioID)
	for _, advogado := range []pgtype.UUID{p.Lia.UsuarioID, p.Helena.UsuarioID} {
		gravarTeste(t, pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, cliente_id, status, concluida_em)
			VALUES ($1, 'Encerrar o contrato', 'pessoa', $2, $3, 'concluida', now() - interval '40 days')`, p.Rui.TenantID, advogado, pasta("Filomena Jurubeba Dias", advogado))
	}
}
