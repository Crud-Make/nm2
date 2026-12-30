package tarefa

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 102, cenário 9: o que é privado no ClickUp, ou não deu para conferir, fica de fora com tudo que tem dentro.

// bloqueiosDe são os bloqueios da importação como "tipo id motivo tarefas", em ordem, sem os de anexo e de Doc.
func (it *importacaoTeste) bloqueiosDe(t *testing.T) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT concat_ws(' ', tipo, id_externo, motivo, tarefas) FROM importacoes_bloqueios
		WHERE tenant_id = $1 AND importacao_id = $2 AND tipo NOT IN ('anexo', 'doc') ORDER BY 1`, it.e.tenant, it.id)
	if err != nil {
		t.Fatal(err)
	}
	bs, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return bs
}

func (it *importacaoTeste) conferirBloqueios(t *testing.T, quero ...string) {
	t.Helper()
	if bs := it.bloqueiosDe(t); !slices.Equal(bs, quero) {
		t.Fatalf("bloqueios = %q, quer %q", bs, quero)
	}
}

// semNome varre toda tabela do escritório atrás dos nomes, em qualquer coluna.
func (it *importacaoTeste) semNome(t *testing.T, nomes ...string) {
	t.Helper()
	for _, nome := range nomes {
		if ts := it.tabelasCom(t, nome); len(ts) > 0 {
			t.Errorf("%q apareceu em %v", nome, ts)
		}
	}
}

// tabelasCom são as tabelas em que alguma linha do escritório tem o texto, em qualquer coluna.
func (it *importacaoTeste) tabelasCom(t *testing.T, texto string) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT c.table_name FROM information_schema.columns c
		JOIN information_schema.tables b ON b.table_schema = c.table_schema AND b.table_name = c.table_name AND b.table_type = 'BASE TABLE'
		WHERE c.table_schema = 'public' AND c.column_name = 'tenant_id'`)
	if err != nil {
		t.Fatal(err)
	}
	tabelas, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil || !slices.Contains(tabelas, "importacoes_bloqueios") {
		t.Fatalf("tabelas = %d, %v", len(tabelas), err)
	}
	var com []string
	for _, tabela := range tabelas {
		var tem bool
		if err := it.pool.QueryRow(t.Context(), fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s x WHERE x.tenant_id = $1 AND x::text LIKE '%%' || $2 || '%%')`,
			pgx.Identifier{tabela}.Sanitize()), it.e.tenant, texto).Scan(&tem); err != nil {
			t.Fatal(err)
		}
		if tem {
			com = append(com, tabela)
		}
	}
	slices.Sort(com)
	return com
}

func (it *importacaoTeste) tarefasNoNM(t *testing.T) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT chave_origem FROM tarefas WHERE tenant_id = $1 AND origem = 'importacao' ORDER BY 1`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	ts, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func capturarLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	logs, anterior := &bytes.Buffer{}, slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return logs
}

const (
	nomeT1, nomeT1a, nomeT3 = "Petição inicial", "Calcular custas", "Contestação — Souza"
	nomeT2                  = "Reunião com o cliente Silva"
)

func TestPrivadoFicaDeForaSemVazarONome(t *testing.T) {
	for _, c := range []struct {
		nome     string
		preparar func(s *clickupteste.Servidor)
		bloqueio string
		tarefas  []string
		escondem []string
		semLer   string
	}{
		{"pasta", func(s *clickupteste.Servidor) { s.Privar(clickup.TipoPasta, "8001") }, "pasta 8001 privado 4", []string{"t4"},
			[]string{"Clientes", "Lista sigilosa", nomeT1, nomeT1a, nomeT2, nomeT3}, "/api/v2/list/9101/"},
		{"subpasta de pasta privada", func(s *clickupteste.Servidor) {
			s.Trocar("folders_7001.json", `"id":"8001",`, `"id":"8001","parent_folder":"8000",`)
			s.Privar(clickup.TipoPasta, "8000")
			s.SoODeCimaPrivado(clickup.TipoPasta, "8001")
		}, "pasta 8001 privado 4", []string{"t4"}, []string{"Clientes", "Lista sigilosa", nomeT1}, "/api/v2/list/9101/"},
		{"lista", func(s *clickupteste.Servidor) { s.Privar(clickup.TipoLista, "9101") }, "lista 9101 privado 4", []string{"t4"},
			[]string{"Lista sigilosa", nomeT1, nomeT1a, nomeT2, nomeT3}, "/list/9101/task"},
		{"tarefa com a subtarefa depois", func(s *clickupteste.Servidor) { s.Privar(clickup.TipoTarefa, "t1") }, "tarefa t1 privado 1",
			[]string{"t2", "t3", "t4"}, []string{nomeT1, nomeT1a, "Cliente mandou a procuração"}, "/task/t1/comment"},
		{"subtarefa em página anterior à da tarefa", func(s *clickupteste.Servidor) {
			s.Trocar("tasks_9101_0.json", `"parent":"t1"`, `"parent":"t3"`)
			s.SoODeCimaPrivado(clickup.TipoTarefa, "t1a")
			s.Privar(clickup.TipoTarefa, "t3")
		}, "tarefa t3 privado 1", []string{"t1", "t2", "t4"}, []string{nomeT1a, nomeT3}, "/task/t1a/comment"},
	} {
		t.Run(c.nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			anaNaEquipe(t, it)
			logs := capturarLogs(t)
			it.s.Trocar("lists_folder_8001.json", "Processos", "Lista sigilosa") // há meta com "Processos" no nome
			c.preparar(it.s)
			it.rodarPrevia(t)
			it.conferirBloqueios(t, c.bloqueio)
			it.semNome(t, c.escondem...)
			l, r := it.rodarConfirmada(t)
			it.conferirBloqueios(t, c.bloqueio)
			it.semNome(t, c.escondem...)
			if ts := it.tarefasNoNM(t); !slices.Equal(ts, c.tarefas) {
				t.Fatalf("tarefas = %v, quer %v", ts, c.tarefas)
			}
			if it.t.pedidos(c.semLer) != 0 {
				t.Fatalf("pediu %s ao ClickUp", c.semLer)
			}
			if !l.SincronizadaAte.Valid {
				t.Fatalf("o privado segurou o marco; falhas %+v", r.Falhas)
			}
			for _, nome := range c.escondem {
				if strings.Contains(logs.String(), nome) {
					t.Fatalf("%q apareceu no log", nome)
				}
			}
		})
	}
}

// rodarConfirmada confirma a prévia que está aguardando e grava até o fim.
func (it *importacaoTeste) rodarConfirmada(t *testing.T) (l linhaImportacao, r relatorioImportacao) {
	t.Helper()
	it.confirmar(t)
	return it.rodarAteOFim(t)
}

// Sem resposta clara não entra, fica pendente na prévia e segura o marco.
func TestNaoVerificadoFicaDeFora(t *testing.T) {
	for nome, negar := range map[string]func(s *clickupteste.Servidor, tipo, id string){
		"403":                   func(s *clickupteste.Servidor, tipo, id string) { s.RecusarAcesso(tipo, id, http.StatusForbidden) },
		"404":                   func(s *clickupteste.Servidor, tipo, id string) { s.RecusarAcesso(tipo, id, http.StatusNotFound) },
		"sem campo":             func(s *clickupteste.Servidor, tipo, id string) { s.SemCampoPrivado(tipo, id) },
		"só o efetivo, privado": func(s *clickupteste.Servidor, tipo, id string) { s.SoEfetivo(tipo, id, true) },
	} {
		t.Run(nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			negar(it.s, clickup.TipoTarefa, "t2")
			negar(it.s, clickup.TipoLista, clickupteste.ListaSemPasta)
			p := it.rodarPrevia(t)
			conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaLista, Novos: 1, Pendentes: 1})
			conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 2, Pendentes: 2})
			l, _ := it.rodarConfirmada(t)
			it.conferirBloqueios(t, "lista 9102 nao_verificado 1", "tarefa t2 nao_verificado 0")
			if ts := it.tarefasNoNM(t); !slices.Equal(ts, []string{"t1", "t1a", "t3"}) || l.SincronizadaAte.Valid {
				t.Fatalf("tarefas = %v e marco %v; quer sem t2 e t4, e sem marco", ts, l.SincronizadaAte)
			}
			it.semNome(t, nomeT2, "Triagem de novo contato")
		})
	}
}

// A queda do ClickUp na conferência não decide nada: o job tenta de novo.
func TestPrivacidadeForaDoArTentaDeNovo(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.RecusarAcesso(clickup.TipoTarefa, "t2", http.StatusServiceUnavailable)
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("503 na privacidade devia devolver erro para o River tentar de novo")
	}
	if l, _ := it.estado(t); l.Estado != "rodando" || len(it.bloqueiosDe(t)) != 0 {
		t.Fatalf("estado %s, bloqueios %v; quer rodando e nenhum", l.Estado, it.bloqueiosDe(t))
	}
	it.s.Abrir(clickup.TipoTarefa, "t2")
	it.rodarAteOFim(t)
	if n := len(it.tarefasNoNM(t)); n != 5 {
		t.Fatalf("tarefas = %d, quer 5", n)
	}
}

// O que já estava no NM e ficou privado não é atualizado, nem os filhos; aberto de novo, volta na incremental seguinte.
func TestFicouPrivadoNaoAtualizaEVoltaQuandoAbre(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.rodarAteOFim(t)
	mudar := func(fixture, nome, novo, data string) {
		it.s.Trocar(fixture, `"name":"`+nome+`"`, `"name":"`+novo+`"`)
		it.s.Trocar(fixture, `"date_updated":"`+data+`"`, `"date_updated":"`+agoraMs()+`"`)
	}
	mudar("tasks_9101_0.json", "Calcular custas", "Segredo filho", "1730000100000")
	mudar("tasks_9102_0.json", "Triagem de novo contato", "Segredo lista", "1730400000000")
	it.s.Trocar("lists_space_7001.json", `"name":"Entrada"`, `"name":"Segredo Entrada"`)
	it.s.Privar(clickup.TipoTarefa, "t1") // só a subtarefa mudou: a de cima não vem no filtro
	it.s.Privar(clickup.TipoLista, clickupteste.ListaSemPasta)
	lidas, campos := it.t.pedidos("/list/9102/task"), it.t.pedidos("/list/9102/field")
	it.retomar(t)
	p := it.rodarPrevia(t)
	conferirItem(t, p, itemDaPrevia{Tipo: tipoSubtarefa, Pendentes: 1})
	conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaLista, SemMudanca: 1, Pendentes: 1})
	l, _ := it.rodarConfirmada(t)
	it.conferirBloqueios(t, "lista 9102 ficou_privado 1", "tarefa t1 ficou_privado 1")
	it.semNome(t, "Segredo")
	if it.nomeDa(t, "t1a") != "Calcular custas" || it.nomeDa(t, "t4") != "Triagem de novo contato" || !l.SincronizadaAte.Valid {
		t.Fatal("o que ficou privado foi atualizado, ou segurou o marco")
	}
	if it.t.pedidos("/list/9102/task") != lidas || it.t.pedidos("/list/9102/field") != campos {
		t.Fatal("a lista que ficou privada foi lida")
	}
	it.s.Abrir(clickup.TipoTarefa, "t1")
	it.s.Abrir(clickup.TipoLista, clickupteste.ListaSemPasta)
	it.s.Trocar("tasks_9101_0.json", `"date_updated":"17305`, `"date_updated":"16305`) // abrir não muda a data
	it.deNovo(t)
	it.conferirBloqueios(t)
	if it.nomeDa(t, "t1a") != "Segredo filho" || it.nomeDa(t, "t4") != "Segredo lista" {
		t.Fatal("aberto de novo, devia atualizar na incremental seguinte")
	}
}

// O privado desde o começo que é aberto entra na próxima incremental, mesmo com a data velha e o marco avançado.
func TestPrivadoQueAbreEntraNaIncremental(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Privar(clickup.TipoTarefa, "t2")
	it.s.Privar(clickup.TipoLista, clickupteste.ListaSemPasta)
	if l, _ := it.rodarAteOFim(t); !l.SincronizadaAte.Valid {
		t.Fatal("o marco devia avançar")
	}
	it.s.Abrir(clickup.TipoTarefa, "t2")
	it.s.Abrir(clickup.TipoLista, clickupteste.ListaSemPasta)
	it.retomar(t)
	p := it.rodarPrevia(t)
	conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 2, SemMudanca: 2})
	it.rodarConfirmada(t)
	if n := len(it.tarefasNoNM(t)); n != 5 {
		t.Fatalf("tarefas = %d, quer as 5", n)
	}
}

// Vínculo, relação, tempo e meta com tarefa bloqueada ficam de fora sem falha e sem segurar o marco.
func TestVinculoComBloqueadaEOmitido(t *testing.T) {
	it := novaImportacaoTeste(t)
	anaNaEquipe(t, it)
	it.s.Privar(clickup.TipoTarefa, "t2") // t1 espera t2; te2 é tempo dela
	it.s.Privar(clickup.TipoTarefa, "t3") // ligada à t1 e citada num campo
	l, r := it.rodarAteOFim(t)
	for _, f := range r.Falhas {
		if f.Tipo == "ligacao" || f.Tipo == "valor" || f.IDExterno == "te2" {
			t.Fatalf("falha pelo item bloqueado: %+v", f)
		}
	}
	if !l.SincronizadaAte.Valid || it.contar(t, `SELECT count(*) FROM tarefas_dependencias WHERE tenant_id = $1`) != 0 ||
		it.contar(t, `SELECT count(*) FROM tarefas_relacoes WHERE tenant_id = $1`) != 0 {
		t.Fatal("o vínculo com a bloqueada foi gravado, ou segurou o marco")
	}
	if ts := it.temposImportados(t); len(ts) != 1 || ts[0].externo != "te1" {
		t.Fatalf("tempo = %+v, quer só o te1", ts)
	}
	it.semNome(t, nomeT2, nomeT3)
}

// A tarefa citada que só está no mapa de antes, em lista que ficou privada, também não é ligada.
func TestVinculoComTarefaDeListaQueFicouPrivada(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	it.s.Privar(clickup.TipoLista, clickupteste.ListaSemPasta)
	it.s.SoODeCimaPrivado(clickup.TipoTarefa, "t4")
	it.s.Trocar("tasks_9101_0.json", `"link_id":"t3"`, `"link_id":"t4"`)
	it.s.Trocar("tasks_9101_0.json", `"date_updated":"1730500000000"`, `"date_updated":"`+agoraMs()+`"`)
	antes := it.contar(t, `SELECT count(*) FROM tarefas_relacoes WHERE tenant_id = $1`)
	it.deNovo(t)
	if n := it.contar(t, `SELECT count(*) FROM tarefas_relacoes WHERE tenant_id = $1`); n != antes || antes != 1 {
		t.Fatalf("relações = %d, antes %d; quer 1 nas duas", n, antes)
	}
}

// Dentro de espaço privado o ClickUp diz parent_private: só o private do próprio item bloqueia.
func TestParentPrivateNaoBloqueia(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.SoODeCimaPrivado(clickup.TipoPasta, clickupteste.PastaID)
	it.s.SoODeCimaPrivado(clickup.TipoLista, clickupteste.ListaID)
	it.s.SoODeCimaPrivado(clickup.TipoTarefa, "t1")
	it.s.SoEfetivo(clickup.TipoTarefa, "t2", false) // sem o private, mas o efetivo diz que ninguém acima é
	it.rodarAteOFim(t)
	it.conferirBloqueios(t)
	if n := len(it.tarefasNoNM(t)); n != 5 {
		t.Fatalf("tarefas = %d, quer 5", n)
	}
}

// Espaço privado com gestor que não é membro fica inteiro de fora; quando todos são membros, entra.
func TestEspacoPrivadoSemOGestorFicaDeFora(t *testing.T) {
	it := novaImportacaoTeste(t)
	gestor := outroUsuario(t, it.pool, it.e.tenant)
	it.executar(t, `UPDATE usuarios SET papel = 'gestor', nome = 'Gestor de fora' WHERE tenant_id = $1 AND id = $2`, gestor)
	p := it.rodarPrevia(t)
	for tipo, n := range map[string]int{tipoMapaEspaco: 1, tipoMapaPasta: 1, tipoMapaLista: 2, tipoMapaTarefa: 5} {
		conferirItem(t, p, itemDaPrevia{Tipo: tipo, Bloqueados: n})
	}
	it.rodarConfirmada(t)
	it.conferirBloqueios(t, "espaco 7001 gestor_sem_acesso 5")
	it.semNome(t, "Jurídico", "Clientes", "Entrada", nomeT1)
	if n := it.estruturaNoBanco(t); n != [9]int{} || it.t.pedidos("/list/9101/task") != 0 {
		t.Fatalf("no banco %v e %d pedidos de tarefa; quer nada", n, it.t.pedidos("/list/9101/task"))
	}
	it.executar(t, `UPDATE usuarios SET ativo = false WHERE tenant_id = $1 AND id = $2`, gestor)
	it.deNovo(t)
	if n := len(it.tarefasNoNM(t)); n != 5 {
		t.Fatalf("sem o gestor de fora, tarefas = %d, quer 5", n)
	}
}
