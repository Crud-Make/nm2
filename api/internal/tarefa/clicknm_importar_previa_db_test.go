package tarefa

import (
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
