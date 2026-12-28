package tarefa

import (
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenário 11: a prévia conta sem gravar, e só a confirmação começa a gravar.

type linhaImportacao = db.BuscarImportacaoRow

func conferirItem(t *testing.T, p previaImportacao, quero itemDaPrevia) {
	t.Helper()
	for _, i := range p.Itens {
		if i.Tipo == quero.Tipo {
			if *i != quero {
				t.Fatalf("prévia de %s = %+v, quer %+v", quero.Tipo, *i, quero)
			}
			return
		}
	}
	t.Fatalf("prévia sem %s", quero.Tipo)
}

func TestPreviaContaSemGravarEBateComAGravacao(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	it.s.Privar(clickup.TipoTarefa, "t3")
	p := it.rodarPrevia(t)
	for _, tabela := range []string{"espacos", "pastas", "listas", "tarefas", "tarefas_comentarios", "tarefas_anexos", "midias", "campos",
		"tags_tarefa", "status_tarefa", "espacos_membros", "importacoes_mapa", "eventos"} {
		if n := it.contar(t, `SELECT count(*) FROM `+tabela+` WHERE tenant_id = $1`); n != 0 {
			t.Errorf("a prévia gravou %d linhas em %s", n, tabela)
		}
	}
	if len(p.Itens) != 7 || p.FeitaEm.IsZero() || len(p.GestoresSemAcesso) != 1 || p.GestoresSemAcesso[0] != "Dra. Ana" {
		t.Fatalf("prévia = %+v; quer 7 tipos e a dona, que não vê o espaço público 7002 no ClickUp", p)
	}
	conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 4, Bloqueados: 1})
	conferirItem(t, p, itemDaPrevia{Tipo: "anexo", Novos: 1, Bloqueados: 1})
	it.rodarConfirmada(t)
	conferirCriados(t, it, p)
	it.retomar(t)
	for _, i := range it.rodarPrevia(t).Itens {
		if i.Novos != 0 || i.AAtualizar != 0 {
			t.Errorf("segunda prévia, sem mudança: %+v", *i)
		}
	}
}

// conferirCriados compara os novos da prévia com o que a gravação criou em cada tabela.
func conferirCriados(t *testing.T, it *importacaoTeste, p previaImportacao) {
	t.Helper()
	for tipo, tabela := range map[string]string{tipoMapaEspaco: "espacos", tipoMapaPasta: "pastas", tipoMapaLista: "listas",
		"comentario": "tarefas_comentarios", "anexo": "tarefas_anexos", tipoMapaTarefa: "tarefas WHERE tarefa_pai_id IS NULL AND",
		tipoSubtarefa: "tarefas WHERE tarefa_pai_id IS NOT NULL AND"} {
		onde := " WHERE"
		if tipo == tipoMapaTarefa || tipo == tipoSubtarefa {
			onde = ""
		}
		n := it.contar(t, `SELECT count(*) FROM `+tabela+onde+` tenant_id = $1`)
		for _, i := range p.Itens {
			if i.Tipo == tipo && (i.Novos != n || n == 0) {
				t.Errorf("%s: a prévia disse %d novos e a gravação criou %d", tipo, i.Novos, n)
			}
		}
	}
}

// A rodada que a versão anterior deixou no meio (sem confirmação e com o cursor noutra fase) começa pela prévia.
func TestRodadaDaVersaoAnteriorComecaPelaPrevia(t *testing.T) {
	for _, estado := range []string{"na_fila", "rodando"} {
		it := novaImportacaoTeste(t)
		it.executar(t, `UPDATE importacoes SET estado = $2, iniciada_em = now(), progresso = '{"fase":"tarefas"}',
			cursor = '{"fase":"tarefas","lista":"9101","pagina":1,"impede":true}' WHERE tenant_id = $1`, estado)
		conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 4})
		if n := it.estruturaNoBanco(t); n != [9]int{} {
			t.Fatalf("de %s: gravou %v sem confirmação", estado, n)
		}
		it.rodarConfirmada(t)
		if n := len(it.tarefasNoNM(t)); n != 5 {
			t.Fatalf("de %s: tarefas = %d, quer 5", estado, n)
		}
	}
}

// O job que roda sem a confirmação não grava.
func TestSemConfirmarNaoGrava(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarPrevia(t)
	pedidos := it.s.Pedidos()
	if err := it.rodar(t, 1); err != nil {
		t.Fatal(err)
	}
	if l, _ := it.estado(t); l.Estado != "aguardando" || it.s.Pedidos() != pedidos || it.estruturaNoBanco(t) != [9]int{} {
		t.Fatalf("job sem confirmação: estado %s, %d pedidos, %v no banco", l.Estado, it.s.Pedidos()-pedidos, it.estruturaNoBanco(t))
	}
	it.retomar(t) // aguardando também refaz a prévia
	if l, _ := it.estado(t); l.Estado != "na_fila" || l.Previa != nil || l.Confirmada {
		t.Fatalf("retomar a que aguarda = %+v, quer na fila sem prévia", l)
	}
	it.rodarPrevia(t)
}

// A gravação confere de novo: o que ficou privado depois da prévia não entra.
func TestPrivatizadoEntreAPreviaEAConfirmacaoNaoEntra(t *testing.T) {
	it := novaImportacaoTeste(t)
	conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 4})
	it.s.Privar(clickup.TipoTarefa, "t3")
	it.s.Privar(clickup.TipoLista, clickupteste.ListaSemPasta)
	it.rodarConfirmada(t)
	it.conferirBloqueios(t, "lista 9102 privado 1", "tarefa t3 privado 0")
	it.semNome(t, nomeT3, "Entrada", "Triagem de novo contato")
	if n := len(it.tarefasNoNM(t)); n != 3 {
		t.Fatalf("tarefas = %d, quer 3", n)
	}
}

// A prévia que cai no meio retoma do cursor, sem contar duas vezes.
func TestPreviaRetomaSemContarDeNovo(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.RecusarAcesso(clickup.TipoTarefa, "t2", 503) // a segunda página da 9101
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("quer erro para tentar de novo")
	}
	espacos := it.t.pedidos("/space/7001/list")
	it.s.Abrir(clickup.TipoTarefa, "t2")
	p := it.rodarPrevia(t)
	conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 4})
	conferirItem(t, p, itemDaPrevia{Tipo: tipoSubtarefa, Novos: 1})
	conferirItem(t, p, itemDaPrevia{Tipo: "comentario", Novos: 2})
	if it.t.pedidos("/space/7001/list") != espacos {
		t.Fatal("releu a estrutura: não retomou do cursor")
	}
}

// O espaço já importado e aberto pelo gestor que vira privado, sem os gestores, fecha no NM e o conteúdo fica parado.
func TestEspacoQueFicouPrivadoFechaNoNM(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	it.rodarAteOFim(t)
	it.executar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1`)
	it.s.Trocar("spaces_9001_dois_espacos.json", `"name":"Administrativo","private":false`, `"name":"Segredo","private":true`)
	it.retomar(t)
	it.rodarPrevia(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, false) // a prévia não mexe
	it.rodarConfirmada(t)
	conferirEspaco(t, it, clickupteste.EspacoDois, true)
	it.conferirBloqueios(t, "espaco 7002 gestor_sem_acesso 1")
	it.semNome(t, "Segredo")
}

// "Reler tudo" continua assim quando a pessoa pede para contar de novo ou confirma, que não repetem o completa.
func TestCompletaValeNaRecontagemENaGravacao(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	it.retomar(t)
	conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaLista, SemMudanca: 2})
	it.retomarImportacao(t, true)
	conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaTarefa, SemMudanca: 4})
	it.retomar(t) // contar de novo, sem completa
	it.s.MudadasDesde()
	conferirItem(t, it.rodarPrevia(t), itemDaPrevia{Tipo: tipoMapaTarefa, SemMudanca: 4})
	it.rodarConfirmada(t)
	pedidos := it.s.MudadasDesde()
	for _, desde := range pedidos {
		if desde != "" {
			t.Fatalf("filtros = %q, quer tudo lido sem filtro", pedidos)
		}
	}
	if len(pedidos) == 0 {
		t.Fatal("nenhuma lista lida")
	}
}

// Enquanto conta, a API mostra rodando e a fase previa.
func TestContagemApareceComoPrevia(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.RecusarAcesso(clickup.TipoTarefa, "t2", 503)
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("quer erro no meio da contagem")
	}
	im, err := buscarImportacao(t.Context(), it.pool, it.e.tenant, it.id)
	if err != nil || im.Estado != "rodando" || im.Progresso.Fase != fasePrevia {
		t.Fatalf("no meio da contagem = %s/%s, %v; quer rodando/previa", im.Estado, im.Progresso.Fase, err)
	}
}

// Com a equipe editando no NM a prévia diz o que a gravação faz: a mudada nos dois lados é pendente e fica como está, a
// mudada só no NM ou apagada nele não muda, e só a mudada só no ClickUp é atualizada.
func TestPreviaBateComAGravacaoComMudancaNosDoisLados(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.s.Trocar("tasks_9101_0.json", `"name":"Petição inicial — Silva"`, `"name":"Petição revista"`)
	it.editarNoNM(t, "t1", "Do NM")
	it.editarNoNM(t, "t2", "Só do NM")
	it.s.Trocar("tasks_9101_0.json", `"name":"Calcular custas"`, `"name":"Custas pagas"`)
	it.s.Trocar("tasks_9102_0.json", `"name":"Triagem de novo contato"`, `"name":"Triagem feita"`)
	it.executar(t, `DELETE FROM tarefas WHERE tenant_id = $1 AND chave_origem IN ('t3', 't4')`)
	it.s.Trocar("comments_t1.json", `{"comments":[`, comentarioNovo)
	it.retomarImportacao(t, true)
	antes, hist := it.estruturaNoBanco(t), it.historico(t)
	p := it.rodarPrevia(t)
	conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, SemMudanca: 2, Pendentes: 2})
	conferirItem(t, p, itemDaPrevia{Tipo: tipoSubtarefa, AAtualizar: 1})
	conferirItem(t, p, itemDaPrevia{Tipo: "comentario", Novos: 1, SemMudanca: 2})
	if cs := it.conflitos(t); len(cs) != 2 || cs["t1"].campo(campoTitulo) == nil || cs["t4"].campo(campoTitulo) == nil {
		t.Fatalf("conflitos da prévia = %+v, quer t1 e t4", cs)
	}
	if it.estruturaNoBanco(t) != antes || it.historico(t) != hist || it.nomeDa(t, "t1a") != "Calcular custas" {
		t.Fatal("a prévia gravou em tarefa")
	}
	_, r := it.rodarConfirmada(t)
	depois := antes
	depois[8]++ // o comentário novo
	if n := r.Contagens["tarefa"]; n == nil || n.Atualizados != 1 || n.Importados != 0 || it.estruturaNoBanco(t) != depois || len(it.conflitos(t)) != 2 {
		t.Fatalf("gravação: tarefas %+v, estrutura %v (antes %v), conflitos %+v; quer uma atualizada", n, it.estruturaNoBanco(t), antes, it.conflitos(t))
	}
	if it.nomeDa(t, "t1") != "Do NM" || it.nomeDa(t, "t2") != "Só do NM" || it.nomeDa(t, "t1a") != "Custas pagas" {
		t.Fatal("a gravação não fez o que a prévia disse")
	}
}

// O conflito que cita tarefa privada não diz o nome dela nem a guarda como pendência.
func TestConflitoNaoDizONomeDaBloqueada(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.executar(t, `UPDATE tarefas_campos_valores SET valor = '"111"' WHERE tenant_id = $1 AND valor = '"0001234-56.2026.8.26.0100"'`)
	it.executar(t, `DELETE FROM tarefas_campos_valores v USING campos c WHERE v.tenant_id = $1 AND c.tenant_id = v.tenant_id AND c.id = v.campo_id AND c.tipo = 'relacao'`)
	it.s.Trocar("tasks_9101_0.json", `"value":"0001234-56.2026.8.26.0100"`, `"value":"999"`)
	it.s.Privar(clickup.TipoTarefa, "t3")
	it.completa(t)
	c := it.conflitos(t)["t1"].campo(campoPersonaliz)
	if c == nil || !strings.Contains(c.NoClickUp, "1 "+foraDoNM) || strings.Contains(c.NoClickUp+c.NoNM, nomeT3) {
		t.Fatalf("conflito = %+v; quer a tarefa privada como fora do NM", c)
	}
}

// Quem entrou na equipe depois da importação conta como a atualizar já na prévia, e a gravação faz o mesmo.
func TestPreviaContaQuemEntrouNaEquipe(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.executar(t, `UPDATE usuarios SET email = 'x' || uuidv7() || '@teste.br' WHERE email IN ('ana@escritorio.test', 'bruno@escritorio.test')
		AND $1::uuid IS NOT NULL`)
	it.rodarAteOFim(t)
	comEquipe(t, it)
	it.s.Trocar("spaces_9001.json", `"members":[`, `"members":[{"user":{"id":190,"username":"Dona","email":"ana@escritorio.test"}},`)
	it.retomarImportacao(t, true)
	mudam := 0
	for _, i := range it.rodarPrevia(t).Itens {
		if i.Tipo == tipoMapaTarefa || i.Tipo == tipoSubtarefa {
			mudam += i.AAtualizar
		}
	}
	_, r := it.rodarConfirmada(t)
	if n := r.Contagens["tarefa"]; mudam == 0 || n == nil || n.Atualizados != mudam {
		t.Fatalf("a prévia disse %d a atualizar e a gravação fez %+v", mudam, n)
	}
}
