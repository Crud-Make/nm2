package tarefa

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Specs 100 e 102 juntas: a fase vinculos no job inteiro, com a escolha de espaços, os bloqueios e o espaço que nasce fechado.

// comPasta liga ao job a porta falsa, com indexar_no_caco, que acha o cliente por "Silva" (t1 e t2).
func (it *importacaoTeste) comPasta(t *testing.T) *pastaFalsa {
	t.Helper()
	it.executar(t, `UPDATE importacoes SET indexar_no_caco = true WHERE tenant_id = $1`)
	p := novaPastaFalsa(t, it.e.tenant)
	it.w.ComPasta(p)
	return p
}

// semDocs tira a fase docs do job, para a porta só receber o que a fase vinculos manda.
func (it *importacaoTeste) semDocs() {
	it.w.fases = slices.DeleteFunc(it.w.fases, func(f faseImportacao) bool { return f.nome == faseDocs })
}

// publico7001 deixa o espaço das fixtures público no ClickUp: nasce fechado no NM e, aberto pelo gestor, continua aberto.
func (it *importacaoTeste) publico7001() {
	it.s.Trocar("spaces_9001.json", `"name":"Jurídico","private":true`, `"name":"Jurídico","private":false`)
}

func (it *importacaoTeste) abrirNoNM(t *testing.T) {
	t.Helper()
	it.executar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1`)
}

// ligadas são as tarefas importadas com cliente, pelo id do ClickUp.
func (it *importacaoTeste) ligadas(t *testing.T) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT chave_origem FROM tarefas WHERE tenant_id = $1 AND cliente_id IS NOT NULL ORDER BY 1`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	ts, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func (it *importacaoTeste) conferirLigadas(t *testing.T, quero ...string) {
	t.Helper()
	if ts := it.ligadas(t); !slices.Equal(ts, quero) {
		t.Fatalf("ligadas = %v, quer %v", ts, quero)
	}
}

// Com espaço escolhido só as tarefas dele são ligadas, e a subtarefa de outro espaço não herda; sem escolha, todas.
func TestVinculosSoDosEspacosEscolhidos(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	it.s.Trocar("tasks_9201_0.json", "Conferir honorários", "Honorários da Silva")
	it.rodarAteOFim(t) // sem a porta: importa e não liga
	it.executar(t, `UPDATE tarefas SET tarefa_pai_id = (SELECT id FROM tarefas WHERE tenant_id = $1 AND chave_origem = 't5')
		WHERE tenant_id = $1 AND chave_origem = 't4'`)
	it.outraImportacao(t, clickupteste.EspacoDois)
	p := it.comPasta(t)
	it.rodarAteOFim(t)
	it.conferirLigadas(t, "t5")
	if !slices.Equal(slices.Compact(p.vistos), []string{"Honorários da Silva"}) {
		t.Fatalf("a porta recebeu %q, quer só a do espaço escolhido", p.vistos)
	}
	it.outraImportacao(t)
	it.rodarAteOFim(t)
	it.conferirLigadas(t, "t1", "t1a", "t2", "t4", "t5")
}

// O que a rodada deixou de fora não chega à porta: não é ligado, não passa o cliente, não leva anexo nem vai à memória.
func TestVinculosNaoTocamNoQueARodadaDeixouDeFora(t *testing.T) {
	privar := func(tipo, id string) func(*testing.T, *importacaoTeste) {
		return func(_ *testing.T, it *importacaoTeste) { it.s.Privar(tipo, id) }
	}
	for _, c := range []struct {
		nome    string
		fechar  func(*testing.T, *importacaoTeste)
		ligadas []string
		anexos  int
		fora    []string
	}{
		{"a tarefa e a de baixo", privar(clickup.TipoTarefa, "t1"), []string{"t2", "t4"}, 0, []string{nomeT1, nomeT1a}},
		{"a de cima, que já tinha cliente", func(t *testing.T, it *importacaoTeste) {
			it.s.Privar(clickup.TipoTarefa, "t1")
			it.executar(t, `UPDATE tarefas SET cliente_id = (SELECT id FROM clientes WHERE tenant_id = $1 AND nome = 'Cliente Teste' LIMIT 1)`+daT1)
		}, []string{"t1", "t2", "t4"}, 0, []string{nomeT1, nomeT1a}},
		{"a subtarefa de tarefa aberta", privar(clickup.TipoTarefa, "t1a"), []string{"t1", "t2", "t4"}, 1, []string{nomeT1a}},
		{"a lista", privar(clickup.TipoLista, clickupteste.ListaID), []string{"t4"}, 0, []string{nomeT1, nomeT1a, nomeT2, nomeT3}},
		{"a pasta", privar(clickup.TipoPasta, clickupteste.PastaID), []string{"t4"}, 0, []string{nomeT1, nomeT1a, nomeT2, nomeT3}},
		{"o espaço", func(t *testing.T, it *importacaoTeste) {
			it.s.Trocar("spaces_9001.json", `"name":"Jurídico","private":false`, `"name":"Jurídico","private":true`)
			it.executar(t, `UPDATE usuarios SET papel = 'gestor' WHERE tenant_id = $1 AND id = $2`, outroUsuario(t, it.pool, it.e.tenant))
		}, nil, 0, []string{nomeT1, nomeT1a, nomeT2, nomeT3, "Triagem"}},
	} {
		t.Run(c.nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			it.semDocs()
			it.publico7001()
			it.s.Trocar("tasks_9102_0.json", "Triagem de novo contato", "Triagem da Silva")
			it.rodarAteOFim(t) // sem a porta: importa e não liga
			it.abrirNoNM(t)
			p := it.comPasta(t)
			c.fechar(t, it)
			// sem nenhuma tarefa lida, a completa varre o tempo lançado desde o começo e para no limite de pedidos
			it.retomarImportacao(t, c.ligadas != nil)
			it.rodarAteOFim(t)
			it.conferirLigadas(t, c.ligadas...)
			if len(p.naPasta) != c.anexos {
				t.Errorf("anexos na pasta = %d, quer %d", len(p.naPasta), c.anexos)
			}
			for _, nome := range c.fora {
				if slices.ContainsFunc(p.vistos, func(v string) bool { return strings.Contains(v, nome) }) {
					t.Errorf("%q chegou à porta: %q", nome, p.vistos)
				}
			}
		})
	}
}

// Aberta de novo no ClickUp, a tarefa que tinha ficado de fora é ligada na rodada seguinte, com a de baixo e o anexo.
func TestVinculosLigamOQueVoltouAAbrir(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.semDocs()
	it.publico7001()
	it.rodarAteOFim(t)
	it.abrirNoNM(t)
	p := it.comPasta(t)
	it.s.Privar(clickup.TipoTarefa, "t1")
	it.completa(t)
	it.conferirLigadas(t, "t2")
	it.s.Abrir(clickup.TipoTarefa, "t1")
	it.deNovo(t)
	it.conferirLigadas(t, "t1", "t1a", "t2")
	if len(p.naPasta) != 1 {
		t.Fatalf("anexos na pasta = %d, quer 1", len(p.naPasta))
	}
}

// O anexo de espaço fechado no NM fica só na tarefa e conta uma vez, também o da subtarefa lida antes da mãe; o gestor abre o
// espaço e a rodada seguinte, sem mudança no ClickUp, leva cada um uma vez.
func TestAbrirOEspacoLevaOsAnexosRetidos(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.semDocs()
	it.publico7001()
	it.s.Trocar("tasks_9101_1.json", "Contestação — Souza", "Contestação — Silva")
	it.s.Trocar("tasks_9101_0.json", `"parent":"t1"`, `"parent":"t3"`) // t1a vem antes de t3
	it.s.Trocar("tasks_9101_0.json", `"attachments":[],"team_id":"9001","url":"https://app.clickup.com/t/t1a"`,
		`"attachments":[{"id":"a3","date":1730300000000,"title":"custas.pdf","size":19,"url":"{{BASE}}/anexos/procuracao.pdf"}],"team_id":"9001","url":"https://app.clickup.com/t/t1a"`)
	p := it.comPasta(t)
	for i, quero := range []struct{ retidos, novos, naPasta int }{{2, 0, 0}, {0, 2, 2}, {0, 0, 2}} {
		if i > 0 {
			it.abrirNoNM(t)
			it.retomar(t)
		}
		_, r := it.rodarAteOFim(t)
		it.conferirLigadas(t, "t1", "t1a", "t2", "t3")
		if v := r.Vinculos; v.AnexosRetidos != quero.retidos || v.AnexosNaPasta != quero.novos || len(p.naPasta) != quero.naPasta {
			t.Fatalf("rodada %d: %d retidos, %d novos e %d na pasta; quer %+v", i+1, v.AnexosRetidos, v.AnexosNaPasta, len(p.naPasta), quero)
		}
		if slices.ContainsFunc(r.Falhas, func(f falhaImportacao) bool { return f.Tipo == "anexo" && f.IDExterno != "a2" }) {
			t.Fatalf("rodada %d: anexo retido virou falha: %+v", i+1, r.Falhas)
		}
	}
}

// Em aguardando nada foi à pasta nem à memória, na primeira rodada e na seguinte, com as tarefas já no NM; confirmada, vai.
func TestNadaVaiAPastaAntesDeConfirmar(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.publico7001()
	p := it.comPasta(t)
	conferir := func(rodada string) {
		t.Helper()
		it.rodarPrevia(t)
		it.conferirLigadas(t)
		docs := contarMapa(t, it.pool, it.e.tenant, tipoMapaDoc) + contarMapa(t, it.pool, it.e.tenant, tipoMapaPaginaDoc)
		if len(p.vistos)+len(p.criar)+len(p.naPasta)+p.memorias+docs != 0 {
			t.Fatalf("%s aguardando: a porta recebeu %q, pastas %q, %d anexos e %d memórias; %d Docs guardados", rodada, p.vistos, p.criar,
				len(p.naPasta), p.memorias, docs)
		}
	}
	conferir("primeira")
	it.w.ComPasta(nil)
	it.rodarConfirmada(t)
	it.abrirNoNM(t)
	it.executar(t, `DELETE FROM importacoes_mapa WHERE tenant_id = $1 AND tipo IN ('doc', 'pagina_doc')`)
	it.w.ComPasta(p)
	it.retomar(t)
	conferir("segunda")
	it.rodarConfirmada(t)
	it.conferirLigadas(t, "t1", "t1a", "t2")
	if len(p.naPasta) == 0 || p.memorias == 0 || contarMapa(t, it.pool, it.e.tenant, tipoMapaPaginaDoc) == 0 {
		t.Fatalf("confirmada: %d anexos, %d memórias; quer tudo levado", len(p.naPasta), p.memorias)
	}
}

// O cliente gravado pela fase não é mudança do NM: a tarefa que só mudou no ClickUp atualiza, sem conflito e sem perder o
// cliente, e a que não mudou não é regravada. A que está em conflito também é ligada.
func TestLigarAoClienteNaoViraConflito(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.comPasta(t)
	it.rodarAteOFim(t)
	it.conferirLigadas(t, "t1", "t1a", "t2")
	gravadaEm := func(externo string) time.Time {
		return tarefaDoClickUp(t, it.pool, it.e.tenant, externo).AtualizadaEm.Time
	}
	t1a, t2 := gravadaEm("t1a"), gravadaEm("t2")
	it.s.Trocar("tasks_9101_0.json", `"name":"Petição inicial — Silva"`, `"name":"Petição revista"`)
	it.s.Trocar("tasks_9101_0.json", `"date_updated":"1730500000000"`, `"date_updated":"`+agoraMs()+`"`)
	it.retomar(t)
	_, r := it.rodarAteOFim(t)
	if n := r.Contagens["tarefa"]; n == nil || n.Atualizados != 1 || it.nomeDa(t, "t1") != "Petição revista" || len(it.conflitos(t)) != 0 {
		t.Fatalf("contagem %+v, t1 %q e conflitos %+v; quer só a t1 atualizada", n, it.nomeDa(t, "t1"), it.conflitos(t))
	}
	r = it.completa(t)
	if n := r.Contagens["tarefa"]; n != nil || len(it.conflitos(t)) != 0 || gravadaEm("t1a") != t1a || gravadaEm("t2") != t2 {
		t.Fatalf("reler tudo sem mudança: contagem %+v, conflitos %+v; quer nada regravado", n, it.conflitos(t))
	}
	it.conferirLigadas(t, "t1", "t1a", "t2")

	it.editarNoNM(t, "t3", "Contestação da Silva")
	it.s.Trocar("tasks_9101_1.json", `"name":"Contestação — Souza"`, `"name":"Contestação revista"`)
	it.completa(t)
	it.conferirLigadas(t, "t1", "t1a", "t2", "t3")
	if cs := it.conflitos(t); len(cs) != 1 || cs["t3"].campo(campoTitulo) == nil || it.nomeDa(t, "t3") != "Contestação da Silva" {
		t.Fatalf("conflitos = %+v e t3 %q; quer a t3 ligada e ainda em conflito", cs, it.nomeDa(t, "t3"))
	}
}

// As queries da fase não leem outro escritório, nem com o id da importação e os espaços dele.
func TestVinculosNaoLeemOutroEscritorio(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Privar(clickup.TipoTarefa, "t2")
	it.comPasta(t)
	it.rodarAteOFim(t)
	contar := func(e escritorio) (fora, vincular int, retidos int64) {
		f, err := it.q.TarefasForaDaRodada(t.Context(), db.TarefasForaDaRodadaParams{TenantID: e.tenant, ImportacaoID: it.id, EspacoIds: []string{"7999"}})
		if err != nil {
			t.Fatal(err)
		}
		ts, err := it.q.TarefasParaVincular(t.Context(), db.TarefasParaVincularParams{TenantID: e.tenant, Limite: loteVinculos})
		if err != nil {
			t.Fatal(err)
		}
		n, err := it.q.ContarAnexosRetidos(t.Context(), db.ContarAnexosRetidosParams{TenantID: e.tenant})
		if err != nil {
			t.Fatal(err)
		}
		return len(f), len(ts), n
	}
	if f, v, r := contar(it.e); f != 4 || v != 4 || r != 1 {
		t.Fatalf("no próprio escritório: %d, %d e %d; quer 4, 4 e 1", f, v, r)
	}
	if f, v, r := contar(novoEscritorio(t, it.pool)); f != 0 || v != 0 || r != 0 {
		t.Fatalf("no outro escritório: %d, %d e %d; quer 0", f, v, r)
	}
}
