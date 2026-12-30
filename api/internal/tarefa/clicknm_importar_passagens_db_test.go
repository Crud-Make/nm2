package tarefa

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenário 14: por quais status a tarefa passou no ClickUp, com a data original e sem o autor.

// criadaT1 é o date_created da t1 nas fixtures; umDia, em ms, como as datas do ClickUp.
const (
	criadaT1 = int64(1730000000000)
	umDia    = int64(24 * 60 * 60 * 1000)
)

func entrou(status string, dias int64) clickupteste.Entrada {
	return clickupteste.Entrada{Status: status, Ms: criadaT1 + dias*umDia}
}

// passagens são as importadas da tarefa, em ordem, como "antes > depois +dias" contados da criação da t1; o status sai com
// o nome do NM, e entre aspas o que ficou só com o nome do ClickUp.
func (it *importacaoTeste) passagens(t *testing.T, externo string) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT coalesce(a.nome, h.antes::text, '') || ' > ' || coalesce(d.nome, h.depois::text) || ' +' ||
			((extract(epoch FROM h.em) * 1000 - $3) / $4)::float8
		FROM tarefas_historico h
		JOIN importacoes_mapa m ON m.tenant_id = h.tenant_id AND m.tipo = 'tarefa' AND m.id_interno = h.tarefa_id AND m.id_externo = $2
		LEFT JOIN status_tarefa a ON a.tenant_id = h.tenant_id AND a.id::text = h.antes #>> '{}'
		LEFT JOIN status_tarefa d ON d.tenant_id = h.tenant_id AND d.id::text = h.depois #>> '{}'
		WHERE h.tenant_id = $1 AND h.campo = 'statusId' AND h.fonte = 'pessoa' AND h.autor_id IS NULL ORDER BY h.em, h.id`,
		it.e.tenant, externo, criadaT1, umDia)
	if err != nil {
		t.Fatal(err)
	}
	ps, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ps
}

func (it *importacaoTeste) querPassagens(t *testing.T, externo string, quero ...string) {
	t.Helper()
	if ps := it.passagens(t, externo); !slices.Equal(ps, quero) {
		t.Fatalf("passagens da %s = %q, quer %q", externo, ps, quero)
	}
}

func (it *importacaoTeste) totalDePassagens(t *testing.T) int {
	t.Helper()
	return it.contar(t, `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND campo = 'statusId' AND fonte = 'pessoa' AND autor_id IS NULL`)
}

// avisosDoHistorico são os motivos das linhas do histórico de status no relatório.
func avisosDoHistorico(r relatorioImportacao) []string {
	var ms []string
	for _, f := range r.Falhas {
		if f.Nome == nomeDoHistorico {
			ms = append(ms, f.Motivo)
		}
	}
	return ms
}

func TestImportarHistoricoDeStatus(t *testing.T) {
	it := novaImportacaoTeste(t)
	semAnexoGrande(it)
	it.s.PassouPor("t1", entrou("em análise", 5), entrou("novo", 0), entrou("Pronto", 3))
	_, r := it.rodarAteOFim(t)
	tres := []string{" > novo +0", "novo > pronto +3", "pronto > em análise +5"}
	it.querPassagens(t, "t1", tres...)
	if c := r.Contagens["historico"]; c == nil || c.Importados != 7 || len(avisosDoHistorico(r)) != 0 {
		t.Fatalf("histórico = %+v e avisos %v, quer as 3 da t1 e 1 de cada outra", c, avisosDoHistorico(r))
	}
	// um pedido por página: as duas da 9101 no lote, a da 9102, de uma tarefa só, na rota dela
	if lote, uma := it.t.pedidos("/bulk_time_in_status/"), it.t.pedidos("/task/t4/time_in_status"); lote != 2 || uma != 1 {
		t.Fatalf("pedidos = %d no lote e %d sozinha, quer 2 e 1", lote, uma)
	}

	// rodar de novo não duplica: sem mudança nem pede; relendo tudo, nem com a data uns milissegundos para cá ou para lá
	it.retomar(t)
	it.rodarAteOFim(t)
	if n := it.t.pedidos("time_in_status"); n != 3 {
		t.Fatalf("pedidos depois da rodada sem mudança = %d, quer os 3 de antes", n)
	}
	it.s.PassouPor("t1", clickupteste.Entrada{Status: "novo", Ms: criadaT1 + 2}, clickupteste.Entrada{Status: "pronto", Ms: criadaT1 + 3*umDia - 1}, entrou("em análise", 5))
	r = it.completa(t)
	if it.querPassagens(t, "t1", tres...); r.Contagens["historico"] != nil || it.totalDePassagens(t) != 7 {
		t.Fatalf("reler tudo: %+v e %d passagens, quer as mesmas 7", r.Contagens["historico"], it.totalDePassagens(t))
	}

	// voltou a um status: a passagem de antes, que o ClickUp já não conta, fica, e a nova entra
	it.s.PassouPor("t1", entrou("novo", 0), entrou("em análise", 5), entrou("pronto", 9))
	it.s.Trocar(paginaT1, `"id":"p8001_ea","status":"em análise"`, `"id":"p8001_pr","status":"pronto"`)
	it.s.Trocar(paginaT1, `"date_updated":"1730500000000"`, `"date_updated":"`+agoraMs()+`"`)
	it.retomar(t)
	it.rodarAteOFim(t)
	it.querPassagens(t, "t1", append(tres, "em análise > pronto +9")...)
}

// O recurso desligado, seja qual for a resposta, não para nada: um aviso só, que diz como ligar, e o "Reler tudo" traz depois.
func TestHistoricoDeStatusDesligado(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			it := novaImportacaoTeste(t)
			semAnexoGrande(it)
			it.s.SemHistorico(status)
			l, r := it.rodarAteOFim(t)
			as := avisosDoHistorico(r)
			if len(as) != 1 || !strings.Contains(as[0], `"Total time in Status"`) || !strings.Contains(as[0], `"Reler tudo"`) {
				t.Fatalf("avisos = %q, quer um só, com o recurso e o Reler tudo", as)
			}
			if n := it.estruturaNoBanco(t); n[6] != 5 || it.totalDePassagens(t) != 0 || !l.SincronizadaAte.Valid {
				t.Fatalf("tarefas = %d, passagens = %d e marco %v; quer 5, nenhuma e o marco andando", n[6], it.totalDePassagens(t), l.SincronizadaAte)
			}
			it.s.SemHistorico(0)
			it.retomar(t)
			it.rodarAteOFim(t)
			if n := it.totalDePassagens(t); n != 0 {
				t.Fatalf("a rodada do que mudou trouxe %d passagens", n)
			}
			if r := it.completa(t); it.totalDePassagens(t) != 5 || len(avisosDoHistorico(r)) != 0 {
				t.Fatalf("depois de ligar: %d passagens e avisos %q, quer 5 e nenhum", it.totalDePassagens(t), avisosDoHistorico(r))
			}
		})
	}
}

// A queda segue a repetição do job; se só o histórico continua fora, a página entra sem ele e a rodada seguinte o busca.
func TestHistoricoDeStatusForaDoAr(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarPrevia(t)
	it.confirmar(t)
	it.s.SemHistorico(http.StatusTooManyRequests)
	if err := it.rodar(t, 1); !ehSnooze(err) {
		t.Fatalf("429 = %v, quer adiar", err)
	}
	it.s.SemHistorico(http.StatusServiceUnavailable)
	for n := 1; n < tentativasDoHistorico; n++ {
		if err := it.rodar(t, n); !errors.Is(err, clickup.ErrForaDoAr) || it.estruturaNoBanco(t)[6] != 0 {
			t.Fatalf("tentativa %d = %v, quer repetir a página", n, err)
		}
	}
	if err := it.rodar(t, tentativasDoHistorico); err != nil {
		t.Fatal(err)
	}
	l, r := it.estado(t)
	if as := avisosDoHistorico(r); l.Estado != "concluida" || it.estruturaNoBanco(t)[6] != 5 || !slices.Equal(as, []string{motivoPendente}) {
		t.Fatalf("estado %s, %d tarefas e avisos %q; quer concluída, 5 e o de que a próxima rodada pede", l.Estado, it.estruturaNoBanco(t)[6], as)
	}
	it.s.SemHistorico(0)
	it.retomar(t)
	if _, r = it.rodarAteOFim(t); it.totalDePassagens(t) != 5 || len(avisosDoHistorico(r)) != 0 {
		t.Fatalf("na rodada seguinte: %d passagens e avisos %q, quer 5 e nenhum", it.totalDePassagens(t), avisosDoHistorico(r))
	}
}

// O erro de token só para a importação se o token não vale mais.
func TestHistoricoDeStatusComErroDeToken(t *testing.T) {
	c := novoCenarioImportacao(t, testebanco.Pool(t), clickupteste.Novo(t))
	e := c.execucao(testebanco.Pool(t))
	if err := paraAPagina(t.Context(), e, clickup.ErrTokenInvalido); err != nil {
		t.Fatalf("o token vale, a recusa é do histórico: %v", err)
	}
	c.srv.Falhar(http.StatusUnauthorized, 1)
	if err := paraAPagina(t.Context(), e, clickup.ErrTokenInvalido); !errors.Is(err, clickup.ErrTokenInvalido) {
		t.Fatalf("token recusado = %v", err)
	}
}

// temposDaFicha são os segundos em cada status que a ficha mostra, pelo nome.
func (it *importacaoTeste) temposDaFicha(t *testing.T, externo string) map[string]int64 {
	t.Helper()
	f, err := VerTarefaCompleta(t.Context(), it.pool, gestorDe(it.e), mustUUID(it.internoDe(t, "tarefa", externo)))
	if err != nil {
		t.Fatal(err)
	}
	r := map[string]int64{}
	for _, s := range f.TempoEmStatus {
		var nome string
		if err := it.pool.QueryRow(t.Context(), `SELECT nome FROM status_tarefa WHERE tenant_id = $1 AND id = $2`, it.e.tenant, s.StatusID).Scan(&nome); err != nil {
			t.Fatalf("a ficha mostra o status %q, que não existe: %v", s.StatusID, err)
		}
		r[nome] = s.Segundos
	}
	return r
}

// A ficha soma as janelas das passagens desde a criação original. Depois da primeira troca feita no NM quem diz o status é
// ele: a passagem mais nova do ClickUp não muda o status em que o tempo corre.
func TestTempoEmStatusDaFichaComPassagens(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.PassouPor("t1", entrou("novo", 0), entrou("pronto", 3), entrou("em análise", 5))
	it.rodarAteOFim(t)
	const segundosNoDia = 24 * 60 * 60
	desdeACriacao := func() int64 {
		return int64(it.contar(t, fmt.Sprintf(`SELECT (extract(epoch FROM now()) - %d)::int WHERE $1::uuid IS NOT NULL`, criadaT1/1000)))
	}
	perto := func(a, b int64) bool { return max(a-b, b-a) <= 60 }
	f := it.temposDaFicha(t, "t1")
	if len(f) != 3 || f["novo"] != 3*segundosNoDia || f["pronto"] != 2*segundosNoDia || !perto(f["em análise"], desdeACriacao()-5*segundosNoDia) {
		t.Fatalf("tempo em status = %v, quer 3 dias em novo, 2 em pronto e o resto em análise", f)
	}
	it.executar(t, `WITH x AS (INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, autor_id, fonte, em)
			SELECT t.tenant_id, t.id, 'statusId', to_jsonb(t.status_id::text), to_jsonb(s.id::text), $2, 'pessoa', now() - interval '2 hours'
			FROM tarefas t JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.nome = 'novo' WHERE t.tenant_id = $1 AND t.chave_origem = 't1')
		INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, fonte, em)
		SELECT t.tenant_id, t.id, 'statusId', to_jsonb(s.id::text), 'pessoa', now() - interval '1 hour'
		FROM tarefas t JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.nome = 'arquivado' WHERE t.tenant_id = $1 AND t.chave_origem = 't1'`, it.e.usuario)
	if f := it.temposDaFicha(t, "t1"); len(f) != 3 || !perto(f["novo"], 3*segundosNoDia+2*60*60) {
		t.Fatalf("depois da troca no NM = %v, quer mais 2 horas em novo e nada em arquivado", f)
	}
}

// O status que a lista não tem mais fica com o nome, fora do tempo da ficha, e o relatório soma numa linha só; a tarefa sem
// histórico não ganha nada.
func TestHistoricoDeStatusQueSumiu(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.PassouPor("t1", entrou("triagem antiga", 0), entrou("em análise", 2))
	it.s.PassouPor("t1a")
	it.s.PassouPor("t2", entrou("triagem antiga", -1), entrou("pausado", 0), entrou("pronto", 1))
	_, r := it.rodarAteOFim(t)
	it.querPassagens(t, "t1", ` > "triagem antiga" +0`, `"triagem antiga" > em análise +2`)
	it.querPassagens(t, "t1a")
	it.querPassagens(t, "t2", ` > "triagem antiga" +-1`, `"triagem antiga" > "pausado" +0`, `"pausado" > pronto +1`)
	if as := avisosDoHistorico(r); !slices.Equal(as, []string{fmt.Sprintf(motivoRemovido, 3)}) {
		t.Fatalf("avisos = %q, quer um só com as 3 passagens", as)
	}
	if f := it.temposDaFicha(t, "t1"); len(f) != 1 || f["em análise"] == 0 {
		t.Fatalf("tempo em status = %v, quer só o do status que existe", f)
	}
}

// Em conflito, nada da tarefa é gravado (cenário 10); resolvido, a passagem entra.
func TestHistoricoDeStatusEmConflito(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.querPassagens(t, "t1", " > em análise +0")
	it.editarNoNM(t, "t1", "Do NM")
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	it.s.PassouPor("t1", entrou("em análise", 0), entrou("pronto", 4))
	it.completa(t)
	it.querPassagens(t, "t1", " > em análise +0")
	if err := (Importacoes{Banco: it.pool}).resolverConflito(t.Context(), gestorDe(it.e), it.conflitos(t)["t1"].id); err != nil {
		t.Fatal(err)
	}
	it.completa(t)
	it.querPassagens(t, "t1", " > em análise +0", "em análise > pronto +4")
}

// A importada antes da 0245 (sem base) que o NM recusou gravar não ganha passagem: na rodada seguinte ela contaria como
// edição de pessoa no NM e abriria conflito.
func TestHistoricoDeStatusNaoContaComoEdicaoNoNM(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	it.executar(t, `DELETE FROM importacoes_bases WHERE tenant_id = $1`)
	const aberta = `"status":{"id":"p9102_ab","status":"aberta","color":"#d3d3d3","orderindex":0,"type":"open"}`
	const semPar = `"status":{"id":"sem-par","status":"?","type":"outro"}`
	agora := time.Now().UnixMilli()
	it.s.PassouPor("t4", clickupteste.Entrada{Status: "fechada", Ms: agora}, clickupteste.Entrada{Status: "aberta", Ms: agora + 1})
	it.s.Trocar("tasks_9102_0.json", aberta, semPar)
	it.completa(t)
	if n := len(it.passagens(t, "t4")); n != 1 {
		t.Fatalf("passagens da recusada = %d, quer só a de antes", n)
	}
	it.s.Trocar("tasks_9102_0.json", semPar, aberta)
	it.completa(t)
	if n := len(it.passagens(t, "t4")); n != 3 || len(it.conflitos(t)) != 0 {
		t.Fatalf("passagens = %d e conflitos %+v, quer 3 e nenhum", n, it.conflitos(t))
	}
}

// O mesmo workspace em dois escritórios: cada um com as suas passagens.
func TestHistoricoDeStatusIsolaTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	srv := clickupteste.Novo(t)
	a, b := novoCenarioImportacao(t, pool, srv), novoCenarioImportacao(t, pool, srv)
	importadas := func(tenant, tarefa pgtype.UUID) bool {
		tem, err := db.New(pool).TemPassagemImportada(t.Context(), db.TemPassagemImportadaParams{TenantID: tenant, Tarefas: []pgtype.UUID{tarefa}})
		if err != nil {
			t.Fatal(err)
		}
		return tem
	}
	importarTudo(t, a.execucao(pool))
	daA := tarefaDoClickUp(t, pool, a.tenant, "t1").ID
	if contar(t, pool, "tarefas_historico", b.tenant) != 0 || !importadas(a.tenant, daA) || importadas(b.tenant, daA) {
		t.Fatal("a importação de A devia gravar só em A, e B não ver a passagem")
	}
	importarTudo(t, b.execucao(pool))
	const sql = `SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND campo = 'statusId' AND fonte = 'pessoa'`
	if na, nb := contarSQL(t, pool, sql, a.tenant), contarSQL(t, pool, sql, b.tenant); na != 5 || nb != 5 {
		t.Fatalf("passagens = %d em A e %d em B, quer 5 em cada", na, nb)
	}
}
