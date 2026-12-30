package tarefa

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 102, cenário 27: o que está arquivado no ClickUp entra arquivado no NM, e os dois sentidos seguem o ClickUp.

const (
	ativo, arquivado = `"archived":false`, `"archived":true`
	paginaT4         = "tasks_9102_0.json"
	dataDaT4         = `"date_updated":"1730400000000"`
)

// arquivados são os itens importados que estão arquivados no NM, como "tipo id", em ordem.
func (it *importacaoTeste) arquivados(t *testing.T) []string {
	t.Helper()
	linhas, err := it.pool.Query(t.Context(), `SELECT m.tipo || ' ' || m.id_externo FROM importacoes_mapa m
		WHERE m.tenant_id = $1 AND m.id_interno IN (
			SELECT id FROM espacos WHERE tenant_id = $1 AND arquivado_em IS NOT NULL UNION ALL
			SELECT id FROM pastas WHERE tenant_id = $1 AND arquivado_em IS NOT NULL UNION ALL
			SELECT id FROM listas WHERE tenant_id = $1 AND arquivado_em IS NOT NULL UNION ALL
			SELECT id FROM tarefas WHERE tenant_id = $1 AND arquivada_em IS NOT NULL) ORDER BY 1`, it.e.tenant)
	if err != nil {
		t.Fatal(err)
	}
	as, err := pgx.CollectRows(linhas, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return as
}

func (it *importacaoTeste) conferirArquivados(t *testing.T, quero ...string) {
	t.Helper()
	if as := it.arquivados(t); !slices.Equal(as, quero) {
		t.Fatalf("arquivados no NM = %q, quer %q", as, quero)
	}
}

func TestArquivadoNoClickUpEntraArquivado(t *testing.T) {
	daPasta := []string{"tarefa t1", "tarefa t1a", "tarefa t2", "tarefa t3"}
	for _, c := range []struct {
		nome     string
		preparar func(s *clickupteste.Servidor)
		quero    []string
	}{
		{"tarefa, e a subtarefa ativa continua nela", func(s *clickupteste.Servidor) { s.Trocar("tasks_9101_0.json", ativo, arquivado) }, []string{"tarefa t1"}},
		{"lista", func(s *clickupteste.Servidor) { s.Trocar("lists_space_7001.json", ativo, arquivado) }, []string{"lista 9102", "tarefa t4"}},
		{"pasta", func(s *clickupteste.Servidor) {
			s.Trocar("folders_7001.json", `"name":"Clientes"`, `"name":"Clientes",`+arquivado)
		}, append([]string{"pasta 8001"}, daPasta...)},
		{"subpasta de pasta arquivada", func(s *clickupteste.Servidor) {
			s.Trocar("folders_7001.json", `{"folders":[{"id":"8001",`, `{"folders":[{"id":"8000","name":"Antigas",`+arquivado+`},{"id":"8001","parent_folder":"8000",`)
		}, append([]string{"pasta 8000", "pasta 8001"}, daPasta...)},
		{"espaço", func(s *clickupteste.Servidor) { s.Trocar("spaces_9001.json", ativo, arquivado) },
			slices.Concat([]string{"espaco 7001"}, daPasta, []string{"tarefa t4"})},
		{"lista, com o ClickUp repetindo as ativas em archived=true", func(s *clickupteste.Servidor) {
			s.Trocar("lists_space_7001.json", ativo, arquivado)
			s.MudarArquivo(func(arquivado, pedido bool) bool { return pedido || !arquivado })
		}, []string{"lista 9102", "tarefa t4"}},
	} {
		t.Run(c.nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			anaNaEquipe(t, it)
			c.preparar(it.s)
			p := it.rodarPrevia(t)
			conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaTarefa, Novos: 4})
			it.rodarConfirmada(t)
			conferirCriados(t, it, p)
			it.conferirArquivados(t, c.quero...)
			if ts := it.tabelasCom(t, "(arquivado)"); len(ts) > 0 {
				t.Fatalf("a marca da escolha foi gravada em %v", ts)
			}
			antes, hist := it.estruturaNoBanco(t), it.historico(t)
			it.retomarImportacao(t, true)
			for _, i := range it.rodarPrevia(t).Itens {
				if i.Novos != 0 || i.AAtualizar != 0 {
					t.Errorf("segunda prévia, sem mudança: %+v", *i)
				}
			}
			it.rodarConfirmada(t)
			it.conferirArquivados(t, c.quero...)
			if it.estruturaNoBanco(t) != antes || it.historico(t) != hist {
				t.Fatalf("repetir mudou de %v para %v", antes, it.estruturaNoBanco(t))
			}
		})
	}
}

// Sem saber com qual archived o ClickUp devolve as tarefas de lista arquivada, a que só vem com true também entra.
func TestTarefaDeListaArquivadaQueSoVemComArchived(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("lists_space_7001.json", ativo, arquivado)
	it.s.MudarArquivo(func(_, pedido bool) bool { return pedido })
	it.rodarAteOFim(t)
	if as := it.arquivados(t); !slices.Contains(as, "tarefa t4") {
		t.Fatalf("arquivados = %q, quer a t4", as)
	}
}

// A aberta e vencida de lista arquivada não é cobrada nem conta como atrasada; a da lista ativa, sim.
func TestTarefaDeListaArquivadaNaoECobrada(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar(paginaT4, `"due_date":null`, `"due_date":"1731000000000"`)
	it.s.Trocar("lists_space_7001.json", ativo, arquivado)
	it.rodarAteOFim(t)
	atrasadas, err := Atrasadas(t.Context(), it.pool, sessao.Identidade{TenantID: it.e.tenant, UsuarioID: it.e.usuario, Papel: sessao.Admin}, 50)
	if err != nil {
		t.Fatal(err)
	}
	fatais, err := it.q.MarcarCobrancaFatal(t.Context(), pgtype.Date{Time: time.Now(), Valid: true})
	if err != nil {
		t.Fatal(err)
	}
	t1, t4 := tarefaDoClickUp(t, it.pool, it.e.tenant, "t1"), tarefaDoClickUp(t, it.pool, it.e.tenant, "t4")
	var vistas, cobradas []pgtype.UUID
	for _, a := range atrasadas {
		vistas = append(vistas, a.ID)
	}
	for _, f := range fatais {
		cobradas = append(cobradas, f.ID)
	}
	for nome, ids := range map[string][]pgtype.UUID{"atrasadas": vistas, "cobradas": cobradas} {
		if !contem(ids, t1.ID) || contem(ids, t4.ID) {
			t.Errorf("%s: a t1, ativa, devia estar e a t4, de lista arquivada, não", nome)
		}
	}
}

// Arquivou ou desarquivou o lugar depois: as tarefas dele não mudam de data, então a rodada lê aquela lista inteira, e só ela.
func TestArquivouEDesarquivouOLugarDepois(t *testing.T) {
	for _, c := range []struct {
		nome, fixture, de, para string
		arquiva                 []string
		// inteiras são os pedidos sem filtro: por página das listas do lugar, 2 passadas na prévia e em 3 fases
		inteiras int
		item     itemDaPrevia
	}{
		{"lista", "lists_space_7001.json", ativo, arquivado, []string{"lista 9102", "tarefa t4"}, 8,
			itemDaPrevia{Tipo: tipoMapaLista, AAtualizar: 1, SemMudanca: 1}},
		{"espaço", "spaces_9001.json", ativo, arquivado, []string{"espaco 7001", "tarefa t1", "tarefa t1a", "tarefa t2", "tarefa t3", "tarefa t4"}, 24,
			itemDaPrevia{Tipo: tipoMapaEspaco, AAtualizar: 1}},
	} {
		t.Run(c.nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			semAnexoGrande(it)
			anaNaEquipe(t, it)
			it.rodarAteOFim(t)
			antes := it.estruturaNoBanco(t)
			for _, passo := range []struct {
				de, para string
				quero    []string
			}{{c.de, c.para, c.arquiva}, {c.para, c.de, nil}} {
				it.s.Trocar(c.fixture, passo.de, passo.para)
				it.s.MudadasDesde()
				it.retomar(t)
				p := it.rodarPrevia(t)
				conferirItem(t, p, c.item)
				_, r := it.rodarConfirmada(t)
				it.conferirArquivados(t, passo.quero...)
				semFiltro := 0
				for _, desde := range it.s.MudadasDesde() {
					if desde == "" {
						semFiltro++
					}
				}
				if semFiltro != c.inteiras || it.estruturaNoBanco(t) != antes {
					t.Fatalf("%d páginas sem filtro, quer %d; estrutura %v, antes %v", semFiltro, c.inteiras, it.estruturaNoBanco(t), antes)
				}
				mudam := 0
				for _, i := range p.Itens {
					if i.Tipo == tipoMapaTarefa || i.Tipo == tipoSubtarefa {
						mudam += i.AAtualizar
					}
				}
				if n := r.Contagens["tarefa"]; n == nil || n.Atualizados != mudam || n.Importados != 0 {
					t.Fatalf("a prévia disse %d a atualizar e a gravação fez %+v", mudam, n)
				}
			}
			it.s.MudadasDesde()
			marco, _ := it.estado(t)
			it.retomar(t)
			it.rodarAteOFim(t)
			conferirFiltro(t, it, msDoMarco(marco.SincronizadaAte))
		})
	}
}

func TestArquivouEDesarquivouATarefaDepois(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.rodarAteOFim(t)
	data := dataDaT4
	for _, passo := range []struct {
		de, para string
		quero    []string
	}{{ativo, arquivado, []string{"tarefa t4"}}, {arquivado, ativo, nil}} {
		nova := `"date_updated":"` + agoraMs() + `"`
		it.s.Trocar(paginaT4, passo.de, passo.para)
		it.s.Trocar(paginaT4, data, nova)
		data = nova
		it.retomar(t)
		it.rodarAteOFim(t)
		it.conferirArquivados(t, passo.quero...)
	}
}

// Cenário 10: a arquivada só no NM continua; com mudança dos dois lados, vira conflito e nada é gravado.
func TestArquivadaNosDoisLados(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.executar(t, `UPDATE tarefas SET arquivada_em = now() WHERE tenant_id = $1 AND chave_origem = 't4'`)
	it.completa(t)
	it.conferirArquivados(t, "tarefa t4")
	if len(it.conflitos(t)) != 0 {
		t.Fatalf("arquivada só no NM virou conflito: %+v", it.conflitos(t))
	}
	it.s.Trocar(paginaT4, `"name":"Triagem de novo contato"`, `"name":"Triagem revista"`)
	it.editarNoNM(t, "t1", "Do NM")
	it.s.Trocar("tasks_9101_0.json", ativo, arquivado)
	it.completa(t)
	it.conferirArquivados(t, "tarefa t4")
	cs := it.conflitos(t)
	if c := cs["t4"].campo(campoArquivada); c == nil || c.NoNM != "sim" || c.NoClickUp != "" || it.nomeDa(t, "t4") != "Triagem de novo contato" {
		t.Fatalf("conflito da t4 = %+v, quer arquivada só no NM", cs["t4"])
	}
	if c := cs["t1"].campo(campoArquivada); c == nil || c.NoNM != "" || c.NoClickUp != "sim" || it.nomeDa(t, "t1") != "Do NM" {
		t.Fatalf("conflito da t1 = %+v, quer arquivada só no ClickUp", cs["t1"])
	}
}

// Mudou de espaço e foi arquivada entre uma rodada e outra (cenários 26 e 27): nasce arquivada no lugar novo, com a tarefa.
func TestMudouDeEspacoEFoiArquivada(t *testing.T) {
	it := importarComUmAberto(t, nadaAntes)
	mudarLista(t, it)
	it.s.Trocar("lists_space_7002.json", ativo, arquivado)
	for range 2 { // repetir não muda nada
		it.trazer(t)
		it.conferirArquivados(t, "lista 9102", "tarefa t4")
		if l := it.lugarNoNM(t, "t4"); !strings.HasPrefix(l, "7002 | Entrada") {
			t.Fatalf("a t4 está em %q, quer a lista nova do 7002", l)
		}
	}
}

// Arquivada pela equipe e também no ClickUp: os dois lados dizem o mesmo, então não há conflito para ninguém resolver.
func TestArquivadaIgualNosDoisLados(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.executar(t, `UPDATE tarefas SET arquivada_em = now() WHERE tenant_id = $1 AND chave_origem = 't4'`)
	it.s.Trocar(paginaT4, ativo, arquivado)
	it.completa(t)
	it.conferirArquivados(t, "tarefa t4")
	if cs := it.conflitos(t); len(cs) != 0 {
		t.Fatalf("conflitos = %+v, quer nenhum", cs)
	}
}

// Importada antes da 0245 e arquivada por alguém no NM: não se sabe o que mudou lá, então não é desarquivada.
func TestArquivadaNoNMSemBaseNaoEDesarquivada(t *testing.T) {
	it := mudancaTeste{}.importar(t)
	it.executar(t, `DELETE FROM importacoes_bases WHERE tenant_id = $1`)
	it.executar(t, `UPDATE tarefas SET arquivada_em = now()`+daT1)
	it.executar(t, `INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte)
		SELECT tenant_id, id, 'arquivadaEm', 'null', to_jsonb(now()), 'pessoa' FROM tarefas`+daT1)
	it.completa(t)
	it.conferirArquivados(t, "tarefa t1")
	if c := it.conflitos(t)["t1"].campo(campoArquivada); c == nil || c.NoNM != "sim" {
		t.Fatalf("conflitos = %+v, quer a arquivada no NM", it.conflitos(t))
	}
}

// Cenário 9 vale para o arquivado: o privado não entra nem mostra o nome.
func TestArquivadoPrivadoFicaDeFora(t *testing.T) {
	for _, c := range []struct {
		nome, fixture, de, para string
		tipo, id, bloqueio      string
		escondem                []string
	}{
		{"pasta", "folders_7001.json", `"name":"Clientes"`, `"name":"Pasta sigilosa",` + arquivado, clickup.TipoPasta, "8001", "pasta 8001 privado 4",
			[]string{"Pasta sigilosa", nomeT1, nomeT3}},
		{"lista", "lists_space_7001.json", ativo, arquivado, clickup.TipoLista, "9102", "lista 9102 privado 1", []string{"Triagem de novo contato"}},
		{"tarefa", paginaT4, ativo, arquivado, clickup.TipoTarefa, "t4", "tarefa t4 privado 0", []string{"Triagem de novo contato"}},
	} {
		t.Run(c.nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			it.s.Trocar(c.fixture, c.de, c.para)
			it.s.Privar(c.tipo, c.id)
			it.rodarAteOFim(t)
			it.conferirBloqueios(t, c.bloqueio)
			it.semNome(t, c.escondem...)
			it.conferirArquivados(t)
		})
	}
}

func TestEscolhaMarcaOEspacoArquivado(t *testing.T) {
	es := espacosParaEscolher([]clickup.Espaco{{ID: "1", Nome: "Jurídico"}, {ID: "2", Nome: "Encerrados", Arquivado: true},
		{ID: "3", Nome: "Diretoria", Privado: true, Arquivado: true}}, nil, pgtype.UUID{})
	var nomes []string
	for _, e := range es {
		nomes = append(nomes, e.Nome)
	}
	if quero := "Jurídico, Encerrados (arquivado), Espaço privado (arquivado)"; strings.Join(nomes, ", ") != quero {
		t.Fatalf("espaços = %q, quer %q", nomes, quero)
	}
}
