package tarefa

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102: importar por espaço, só o que mudou, sem perder o que falhou e sem duplicar.

// rodarAteOFim roda a prévia (se ainda não confirmada), a confirma e grava; exige concluida e devolve a linha e o relatório.
func (it *importacaoTeste) rodarAteOFim(t *testing.T) (db.BuscarImportacaoRow, relatorioImportacao) {
	t.Helper()
	if antes, _ := it.estado(t); !antes.Confirmada {
		it.rodarPrevia(t)
		it.confirmar(t)
	}
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	l, r := it.estado(t)
	if l.Estado != "concluida" {
		t.Fatalf("estado = %s, quer concluida", l.Estado)
	}
	return l, r
}

func (it *importacaoTeste) executar(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := it.pool.Exec(t.Context(), sql, append([]any{it.e.tenant}, args...)...); err != nil {
		t.Fatal(err)
	}
}

func (it *importacaoTeste) escolher(t *testing.T, espacos ...string) {
	t.Helper()
	it.executar(t, `UPDATE importacoes SET espaco_ids = $3 WHERE tenant_id = $1 AND id = $2`, it.id, espacos)
}

// outraImportacao troca a do teste por uma nova dos espaços dados.
func (it *importacaoTeste) outraImportacao(t *testing.T, espacos ...string) {
	t.Helper()
	cifrado, err := it.c.Cifrar([]byte(clickupteste.Token), it.e.tenant.Bytes[:])
	if err != nil {
		t.Fatal(err)
	}
	if it.id, err = it.q.CriarImportacao(t.Context(), db.CriarImportacaoParams{TenantID: it.e.tenant, Fonte: FonteClickUp,
		WorkspaceID: clickupteste.WorkspaceID, WorkspaceNome: "Escritório Teste", TokenCifrado: cifrado, EspacoIds: espacos}); err != nil {
		t.Fatal(err)
	}
}

func (it *importacaoTeste) nomeDa(t *testing.T, externo string) string {
	t.Helper()
	var nome string
	if err := it.pool.QueryRow(t.Context(), `SELECT descricao FROM tarefas WHERE tenant_id = $1 AND origem = 'importacao'
		AND chave_origem = $2`, it.e.tenant, externo).Scan(&nome); err != nil {
		t.Fatalf("tarefa %s: %v", externo, err)
	}
	return nome
}

func (it *importacaoTeste) editarNoNM(t *testing.T, externo, nome string) {
	t.Helper()
	it.executar(t, `UPDATE tarefas SET descricao = $3 WHERE tenant_id = $1 AND origem = 'importacao' AND chave_origem = $2`, externo, nome)
}

// agoraMs é a data de uma mudança feita agora no ClickUp.
func agoraMs() string { return strconv.FormatInt(time.Now().UnixMilli(), 10) }

func msDoMarco(l pgtype.Timestamptz) string {
	return strconv.FormatInt(l.Time.Add(-time.Hour).UnixMilli(), 10)
}

// conferirFiltro exige que todo pedido de tarefas da rodada tenha ido com o date_updated_gt dado ("" = sem filtro).
func conferirFiltro(t *testing.T, it *importacaoTeste, quero string) {
	t.Helper()
	vistos := it.s.MudadasDesde()
	if len(vistos) == 0 {
		t.Fatal("nenhum pedido de tarefas na rodada")
	}
	for _, v := range vistos {
		if v != quero {
			t.Fatalf("date_updated_gt = %q em %v, quer %q", v, vistos, quero)
		}
	}
}

// semAnexoGrande faz o vídeo da t1 caber: com ele a lista 9101 é relida inteira em toda rodada (cenário 17).
func semAnexoGrande(it *importacaoTeste) {
	it.s.Trocar("tasks_9101_0.json", `"size":115343360`, `"size":19`)
	it.s.Trocar("tasks_9101_0.json", `/anexos/grande.mp4`, `/anexos/procuracao.pdf`)
}

// Cenário 2: dos dois espaços só entra o escolhido, sem metas, e o tempo de fora não vira falha.
func TestImportarSoOEspacoEscolhido(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	anaNaEquipe(t, it)
	it.escolher(t, clickupteste.EspacoID)
	_, r := it.rodarAteOFim(t)
	if n := it.estruturaNoBanco(t); [3]int(n[:3]) != [3]int{1, 1, 2} || n[6] != 5 {
		t.Fatalf("espaços, pastas, listas e tarefas = %v, quer 1, 1, 2 e as 5 tarefas do 7001", n)
	}
	if it.contar(t, `SELECT count(*) FROM importacoes_mapa WHERE tenant_id = $1 AND id_externo IN ('7002', '9201', 't5')`) != 0 {
		t.Fatal("o espaço que não foi escolhido entrou")
	}
	if it.t.pedidos("/goal") != 0 || it.contar(t, `SELECT count(*) FROM metas WHERE tenant_id = $1`) != 0 {
		t.Fatal("com espaço escolhido não há metas")
	}
	if len(it.temposImportados(t)) != 2 {
		t.Fatalf("tempo = %+v, quer te1 e te2", it.temposImportados(t))
	}
	for _, f := range r.Falhas {
		if f.IDExterno == "te5" {
			t.Fatalf("o tempo de tarefa de fora virou falha: %+v", f)
		}
	}
}

// Cenário 5: o espaço escolhido que sumiu do ClickUp vai para o relatório e segura o marco.
func TestImportarEspacoEscolhidoQueSumiu(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.escolher(t, clickupteste.EspacoID, "7999")
	l, r := it.rodarAteOFim(t)
	n := 0
	for _, f := range r.Falhas {
		if f.Tipo == tipoMapaEspaco && f.IDExterno == "7999" {
			n++
		}
	}
	if n != 1 || l.SincronizadaAte.Valid {
		t.Fatalf("falhas do 7999 = %d, marco %v; quer 1 e sem marco", n, l.SincronizadaAte)
	}
}

// Cenários 2 e 8: outra importação do mesmo espaço não duplica, e a de um espaço não mexe no tempo de outro.
func TestOutraImportacaoDoMesmoEspacoNaoDuplica(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	anaNaEquipe(t, it)
	it.rodarAteOFim(t)
	antes, tempos := it.estruturaNoBanco(t), len(it.temposImportados(t))
	it.outraImportacao(t, clickupteste.EspacoDois)
	_, r := it.rodarAteOFim(t)
	if c := r.Contagens[tipoMapaTempo]; c != nil {
		t.Fatalf("tempo do outro espaço contado: %+v", c)
	}
	it.outraImportacao(t, clickupteste.EspacoID)
	it.rodarAteOFim(t)
	if n := it.estruturaNoBanco(t); n != antes || len(it.temposImportados(t)) != tempos {
		t.Fatalf("depois de importar de novo: %v e %d tempos, antes %v e %d", n, len(it.temposImportados(t)), antes, tempos)
	}
}

// Cenários 3 e 4: a segunda rodada só pede o que mudou; a tarefa editada só no NM fica, a mudada nos dois vira conflito
// (cenário 10) e ainda assim traz o comentário novo, a mudada só no ClickUp atualiza, e a completa relê tudo sem regravar.
func TestImportarSoOQueMudou(t *testing.T) {
	it := novaImportacaoTeste(t)
	semAnexoGrande(it)
	anaNaEquipe(t, it)
	primeira, _ := it.rodarAteOFim(t)
	conferirFiltro(t, it, "")
	if !primeira.SincronizadaAte.Valid || primeira.SincronizadaAte != primeira.IniciadaEm {
		t.Fatalf("marco = %v, quer o começo da rodada %v", primeira.SincronizadaAte, primeira.IniciadaEm)
	}
	it.editarNoNM(t, "t1", "Do NM 1")
	it.editarNoNM(t, "t4", "Do NM 4")
	comentarios, lidas, janelas := it.estruturaNoBanco(t)[8], it.t.pedidos("/comment"), it.t.pedidos("/time_entries")
	it.retomar(t)
	segunda, _ := it.rodarAteOFim(t)
	conferirFiltro(t, it, msDoMarco(primeira.SincronizadaAte))
	if it.nomeDa(t, "t1") != "Do NM 1" || it.nomeDa(t, "t4") != "Do NM 4" || it.t.pedidos("/comment") != lidas {
		t.Fatal("a tarefa que não mudou no ClickUp foi relida")
	}
	if n := it.t.pedidos("/time_entries") - janelas; n > 2 {
		t.Fatalf("tempo relido em %d janelas, quer só desde 30 dias antes do marco", n)
	}
	if !segunda.SincronizadaAte.Time.After(primeira.SincronizadaAte.Time) {
		t.Fatal("o marco não avançou para o começo da segunda rodada")
	}

	it.s.Trocar("tasks_9101_0.json", `"name":"Petição inicial — Silva"`, `"name":"Petição revista"`)
	it.s.Trocar("tasks_9101_0.json", `"date_updated":"1730500000000"`, `"date_updated":"`+agoraMs()+`"`)
	it.s.Trocar("comments_t1.json", `{"comments":[`, `{"comments":[{"id":"c9","comment_text":"Chegou o laudo","comment":[],
		"user":{"id":101,"username":"Ana Souza","email":"ana@escritorio.test"},"date":"`+agoraMs()+`"},`)
	it.retomar(t)
	it.rodarAteOFim(t)
	conferirFiltro(t, it, msDoMarco(segunda.SincronizadaAte))
	if it.nomeDa(t, "t1") != "Do NM 1" || it.nomeDa(t, "t4") != "Do NM 4" || len(it.conflitos(t)) != 1 {
		t.Fatalf("t1 = %q e t4 = %q, quer as do NM e o conflito da t1", it.nomeDa(t, "t1"), it.nomeDa(t, "t4"))
	}
	if n := it.estruturaNoBanco(t)[8]; n != comentarios+1 {
		t.Fatalf("comentários = %d, quer %d", n, comentarios+1)
	}
	it.s.Trocar("tasks_9101_1.json", `"name":"Contestação — Souza"`, `"name":"Contestação revista"`)
	it.retomarImportacao(t, true)
	it.rodarAteOFim(t)
	conferirFiltro(t, it, "")
	if it.nomeDa(t, "t4") != "Do NM 4" || it.nomeDa(t, "t3") != "Contestação revista" || len(it.conflitos(t)) != 1 {
		t.Fatalf("depois da completa t4 = %q e t3 = %q, quer a do NM e a do ClickUp", it.nomeDa(t, "t4"), it.nomeDa(t, "t3"))
	}
}

const listaNova = `{"lists":[{"id":"9103","name":"Movida","orderindex":2,"archived":false,"override_statuses":false,"statuses":[]},`

// Cenário 5: a falha de tarefa segura o marco, e a lista que entrou nesse meio é lida inteira até o marco avançar (a
// tarefa movida para ela pode ter a data antiga).
func TestFalhaDeTarefaSeguraOMarco(t *testing.T) {
	it := novaImportacaoTeste(t)
	semAnexoGrande(it)
	anaNaEquipe(t, it)
	primeira, _ := it.rodarAteOFim(t)
	it.s.MudadasDesde()

	const statusDaT4 = `"status":{"id":"p9102_ab","status":"aberta","color":"#d3d3d3","orderindex":0,"type":"open"}`
	const semPar = `"status":{"id":"sem-par","status":"?","type":"outro"}`
	it.s.Trocar("tasks_9102_0.json", statusDaT4, semPar)
	it.s.Trocar("tasks_9102_0.json", `"date_updated":"1730400000000"`, `"date_updated":"`+agoraMs()+`"`)
	it.s.Trocar("lists_space_7001.json", `{"lists":[`, listaNova)
	it.s.Trocar("tasks_9103_0.json", `"tasks":[]`, `"tasks":[{"id":"t9","name":"Movida para cá","date_created":"1730400000000",
		"date_updated":"1730400000000","status":{"id":"p7001_aF","status":"a fazer","type":"open"}}]`)
	it.retomar(t)
	segunda, r := it.rodarAteOFim(t)
	if segunda.SincronizadaAte != primeira.SincronizadaAte || r.FalhasTotal == 0 {
		t.Fatalf("marco = %v com %d falhas, quer parado em %v", segunda.SincronizadaAte, r.FalhasTotal, primeira.SincronizadaAte)
	}
	if strings.Contains(string(segunda.Relatorio), "impede") || it.nomeDa(t, "t9") != "Movida para cá" {
		t.Fatal("o relatório ganhou campo fora do contrato, ou a tarefa antiga da lista nova não entrou")
	}
	it.s.MudadasDesde()

	it.s.Trocar("tasks_9102_0.json", semPar, statusDaT4)
	it.retomar(t)
	terceira, _ := it.rodarAteOFim(t)
	filtros := map[string]int{}
	for _, f := range it.s.MudadasDesde() {
		filtros[f]++
	}
	// a prévia e 3 fases, com as ativas e as arquivadas: a 9103 inteira (1 página), a 9101 (2 páginas) e a 9102 desde o marco parado
	if filtros[""] != 8 || filtros[msDoMarco(primeira.SincronizadaAte)] != 24 || len(filtros) != 2 {
		t.Fatalf("filtros da terceira rodada = %v, quer a lista nova inteira e o resto desde o marco parado", filtros)
	}
	if !terceira.SincronizadaAte.Time.After(primeira.SincronizadaAte.Time) {
		t.Fatal("sem falha, o marco devia avançar")
	}
	it.retomar(t)
	it.rodarAteOFim(t)
	conferirFiltro(t, it, msDoMarco(terceira.SincronizadaAte))
}

// A lista sem acesso (403) segura o marco; a apagada no ClickUp (404) não, senão ele nunca mais avançaria.
func TestListaRecusadaEOMarco(t *testing.T) {
	for status, avanca := range map[int]bool{http.StatusForbidden: false, http.StatusNotFound: true} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			it := novaImportacaoTeste(t)
			it.t.falharEm, it.t.statusEm = "/list/9102/task", status
			l, r := it.rodarAteOFim(t)
			if l.SincronizadaAte.Valid != avanca || r.FalhasTotal == 0 {
				t.Fatalf("marco avançou = %v com %d falhas, quer %v", l.SincronizadaAte.Valid, r.FalhasTotal, avanca)
			}
		})
	}
}

// A lista apagada no ClickUp depois de importada não derruba a rodada seguinte.
func TestListaApagadaNoClickUpNaoDerrubaARodada(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	it.t.falharEm, it.t.statusEm = "/list/9102/field", http.StatusNotFound
	it.retomar(t)
	it.rodarAteOFim(t)
}

// Cenário 5: quem falhou e retomou segue na mesma rodada, com o começo e o marco dela.
func TestRetomarAQueFalhouMantemOComecoEOMarco(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	it.retomar(t)
	it.rodarPrevia(t)
	it.confirmar(t)
	it.s.Falhar(http.StatusServiceUnavailable, 1)
	if err := it.rodar(t, tentativasImportacao); err != nil {
		t.Fatal(err)
	}
	falhou, _ := it.estado(t)
	it.retomarImportacao(t, true) // completa só vale para a concluída
	fila, _ := it.estado(t)
	if falhou.Estado != "falhou" || !falhou.IniciadaEm.Valid || fila.IniciadaEm != falhou.IniciadaEm || !fila.SincronizadaAte.Valid ||
		fila.SincronizadaAte != falhou.SincronizadaAte {
		t.Fatalf("falhou %+v, retomada %+v; quer o mesmo começo e o mesmo marco", falhou, fila)
	}
	if l, _ := it.rodarAteOFim(t); l.SincronizadaAte != falhou.IniciadaEm {
		t.Fatalf("marco = %v, quer o começo da rodada que falhou %v", l.SincronizadaAte, falhou.IniciadaEm)
	}
}

// A decisão do marco não depende da lista de falhas, que é cortada em 1000.
func TestFalhaDepoisDoCorteSeguraOMarco(t *testing.T) {
	r := novoRelatorio()
	for range maxFalhasRelatorio {
		r.falhou(falhaImportacao{Tipo: "valor"})
	}
	if r.impede {
		t.Fatal("falha de valor não segura o marco")
	}
	r.falhou(falhaImportacao{Tipo: "tarefa"})
	bruto, err := json.Marshal(r)
	if err != nil || !r.impede || len(r.Falhas) != maxFalhasRelatorio || strings.Contains(string(bruto), "impede") {
		t.Fatalf("impede = %v, %d falhas (%v)", r.impede, len(r.Falhas), err)
	}
}

// Cenário 7: a data de criação é a do ClickUp, também na importada antes disto; sem data, fica a que tinha.
func TestImportarGravaACriacaoOriginal(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	conferir := func(externo string, quero time.Time) {
		t.Helper()
		var em time.Time
		if err := it.pool.QueryRow(t.Context(), `SELECT criada_em FROM tarefas WHERE tenant_id = $1 AND chave_origem = $2`,
			it.e.tenant, externo).Scan(&em); err != nil || !em.Equal(quero) {
			t.Fatalf("criada_em de %s = %v (%v), quer %v", externo, em, err, quero)
		}
	}
	t1, t4 := clickup.Numero(1730000000000).Hora(), clickup.Numero(1730400000000).Hora()
	conferir("t1", t1)
	conferir("t4", t4)
	it.executar(t, `UPDATE tarefas SET criada_em = now() WHERE tenant_id = $1 AND chave_origem = 't1'`)
	it.executar(t, `DELETE FROM importacoes_bases WHERE tenant_id = $1`) // importada antes da 0245
	it.s.Trocar("tasks_9102_0.json", `"date_created":"1730400000000"`, `"date_created":null`)
	it.retomarImportacao(t, true)
	it.rodarAteOFim(t)
	conferir("t1", t1)
	conferir("t4", t4)
}
