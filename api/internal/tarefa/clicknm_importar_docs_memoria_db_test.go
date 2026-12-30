package tarefa

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Spec 102, cenário 25: o Doc do lugar que tem tarefa de cliente com o processamento travado não vai à memória do Caco.

// outroCliente põe na lista 9101 uma tarefa de um segundo cliente do escritório.
func (it *importacaoTeste) outroCliente(t *testing.T) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	if err := it.pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Fictício') RETURNING id`, it.e.tenant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	r := criar(t, db.New(it.pool), it.e, db.CriarTarefaParams{ClienteID: id})
	it.executar(t, `UPDATE tarefas SET lista_id = (SELECT id_interno FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'lista' AND id_externo = '9101')
		WHERE tenant_id = $1 AND id = $2`, r.ID)
	return id
}

// naMemoria são os Docs que foram à memória, pelo começo do nome da página.
func (p *pastaFalsaDocs) naMemoria() []string {
	var docs []string
	for _, m := range p.memorias {
		doc, _, _ := strings.Cut(m.Nome, " · ")
		if !slices.Contains(docs, doc) {
			docs = append(docs, doc)
		}
	}
	return docs
}

func TestDocDeClienteTravadoNaoVaiAMemoria(t *testing.T) {
	const daLista, doEspaco, arquivado = "Petição inicial", "Manual do escritório", "Acordo antigo"
	aviso := func(n string) string {
		return "entrou no NM e ficou fora da memória do Caco por cliente com o processamento travado: " + n + " Docs"
	}
	for nome, c := range map[string]struct {
		preparar func(t *testing.T, it *importacaoTeste, p *pastaFalsaDocs)
		memoria  []string
		aviso    string
	}{
		// a tarefa da lista também é do espaço: o Doc do espaço cai junto
		"um cliente só, travado": {func(_ *testing.T, it *importacaoTeste, p *pastaFalsaDocs) {
			p.travados = map[pgtype.UUID]bool{it.e.cliente: true}
		}, nil, aviso("3")},
		"dois clientes, um travado": {func(t *testing.T, it *importacaoTeste, p *pastaFalsaDocs) {
			p.travados = map[pgtype.UUID]bool{it.outroCliente(t): true}
		}, nil, aviso("3")},
		"três clientes, só o último travado": {func(t *testing.T, it *importacaoTeste, p *pastaFalsaDocs) {
			it.outroCliente(t)
			p.travados = map[pgtype.UUID]bool{it.outroCliente(t): true}
		}, nil, aviso("3")},
		"dois clientes autorizados": {func(t *testing.T, it *importacaoTeste, _ *pastaFalsaDocs) { it.outroCliente(t) },
			[]string{daLista, doEspaco, arquivado}, ""},
		"um cliente autorizado": {func(*testing.T, *importacaoTeste, *pastaFalsaDocs) {}, []string{daLista, doEspaco, arquivado}, ""},
	} {
		t.Run(nome, func(t *testing.T) {
			it, nova, p := fasesDeDocs(t, clickupteste.Novo(t))
			c.preparar(t, it, p)
			for rodada := range 2 {
				e := nova()
				rodarFase(t, e, faseDocs, importarDocs)
				if docs := p.naMemoria(); !slices.Equal(docs, c.memoria) {
					t.Fatalf("rodada %d: memória = %q, quer %q", rodada, docs, c.memoria)
				}
				var avisos string
				for _, f := range e.relatorio.Falhas {
					avisos += f.Tipo + " " + f.Motivo
				}
				if quero := strings.TrimSpace("doc " + c.aviso); (c.aviso == "") != (avisos == "") || (c.aviso != "" && avisos != quero) {
					t.Errorf("rodada %d: relatório = %q, quer %q", rodada, avisos, quero)
				}
			}
			if n := it.contar(t, `SELECT count(*) FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'pagina_doc'`); n != 4 {
				t.Errorf("páginas guardadas no NM = %d, quer as 4", n)
			}
		})
	}
}

// Sem conseguir ler a trava, nada vai à memória e a fase para, para o job tentar de novo.
func TestErroNaTravaNaoMandaDocAMemoria(t *testing.T) {
	it, nova, p := fasesDeDocs(t, clickupteste.Novo(t))
	it.outroCliente(t) // dois clientes: antes, a trava nem era lida
	p.erroNaTrava = errors.New("banco fora do ar")
	if _, err := importarDocs(t.Context(), nova()); !errors.Is(err, p.erroNaTrava) || len(p.memorias) != 0 {
		t.Fatalf("erro = %v e %d memórias; quer o erro da trava e nada mandado", err, len(p.memorias))
	}
}

// A subtarefa não herda o cliente travado da tarefa de cima: o Doc dela também não vai como interno.
func TestDocDaSubtarefaDeClienteTravadoNaoVaiAMemoria(t *testing.T) {
	srv := clickupteste.Novo(t)
	it, nova, p := fasesDeDocs(t, srv)
	docEm(srv, clickup.PaiTarefa, "t1a")
	it.executar(t, `INSERT INTO importacoes_mapa (tenant_id, importacao_id, fonte, tipo, id_externo, id_interno)
		SELECT $1, $2, 'clickup', 'tarefa', 't1a', $3`, it.id, func() pgtype.UUID {
		sub := criar(t, db.New(it.pool), it.e, db.CriarTarefaParams{})
		it.executar(t, `UPDATE tarefas s SET lista_id = p.lista_id, tarefa_pai_id = p.id FROM tarefas p
			WHERE s.tenant_id = $1 AND s.id = $2 AND p.tenant_id = $1 AND p.cliente_id IS NOT NULL`, sub.ID)
		return sub.ID
	}())
	p.travados = map[pgtype.UUID]bool{it.e.cliente: true}
	rodarFase(t, nova(), faseDocs, importarDocs)
	if len(p.memorias) != 0 {
		t.Fatalf("memória = %q, quer nada", p.naMemoria())
	}
}

// Quem liga a memória depois usa o "Reler tudo", que manda também a página que não mudou; a rodada comum só manda a mudada, e
// nenhuma das duas guarda a página de novo.
func TestRelerTudoLevaAMemoriaODocQueJaVeio(t *testing.T) {
	it, nova, p := fasesDeDocs(t, clickupteste.Novo(t))
	e := nova()
	e.indexar = false
	rodarFase(t, e, faseDocs, importarDocs)
	midias := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`)
	for _, c := range []struct {
		marco    time.Time
		memorias int
	}{{time.Now(), 0}, {time.Time{}, 4}} {
		e = nova()
		e.marco = c.marco
		rodarFase(t, e, faseDocs, importarDocs)
		if len(p.memorias) != c.memorias {
			t.Errorf("marco %v: %d memórias, quer %d", c.marco, len(p.memorias), c.memorias)
		}
	}
	if n := it.contar(t, `SELECT count(*) FROM midias WHERE tenant_id = $1`); n != midias {
		t.Errorf("mídias = %d, quer as mesmas %d", n, midias)
	}
}

// comClientes cadastra os clientes ("nome" autorizado, "nome|cpf|travado"), importa com o espaço aberto no NM e só então liga a
// memória e a controladoria de verdade, para a rodada seguinte.
func (it *importacaoTeste) comClientes(t *testing.T, clientes ...string) *pastaFalsaDocs {
	t.Helper()
	for _, c := range clientes {
		partes := strings.Split(c+"||", "|")
		it.executar(t, `INSERT INTO clientes (tenant_id, nome, cpf_cnpj, processamento_autorizado) VALUES ($1, $2, nullif($3, ''), $4)`,
			partes[0], partes[1], partes[2] != "travado")
	}
	it.publico7001()
	it.rodarAteOFim(t)
	it.abrirNoNM(t)
	it.executar(t, `UPDATE importacoes SET indexar_no_caco = true WHERE tenant_id = $1`)
	p := &pastaFalsaDocs{anexos: map[pgtype.UUID][]AnexoDaPasta{}}
	it.w.ComPasta(pastaDaControladoria{pastaFalsaDocs: p, pool: it.pool})
	it.retomar(t)
	return p
}

// travadas são as tarefas que o relatório deixou sem cliente por causa da trava.
func travadas(r relatorioImportacao) []string {
	var ts []string
	for _, t := range r.Vinculos.SemCliente {
		if t.Motivo == "cliente com o processamento travado" {
			ts = append(ts, t.IDExterno)
		}
	}
	return ts
}

// A tarefa que aponta cliente travado nunca é ligada (spec 100, item 19), sai com o motivo, e o Doc do lugar dela não vai à
// memória nem como interno. O job e a identificação são os de verdade.
func TestDocAoLadoDeTarefaDeClienteTravado(t *testing.T) {
	const daLista, doEspaco, arquivado, travada = "Petição inicial", "Manual do escritório", "Acordo antigo", "Carla Nunes|111.444.777-35|travado"
	t3 := func(nome string) [][3]string {
		return [][3]string{{"tasks_9101_1.json", "Contestação — Souza", nome}}
	}
	for nome, c := range map[string]struct {
		clientes []string
		trocas   [][3]string // fixture, de, para
		travadas []string
		ligadas  []string
		memoria  []string
	}{
		"pelo nome": {[]string{travada}, t3("Carla Nunes"), []string{"t3"}, nil, nil},
		"pelo CPF":  {[]string{travada}, t3("Contestação 111.444.777-35"), []string{"t3"}, nil, nil},
		"pelo nome da lista": {[]string{travada}, [][3]string{{"folders_7001.json", "Processos", "Carla Nunes"}, {"lists_folder_8001.json", "Processos", "Carla Nunes"}},
			[]string{"t1", "t1a", "t2", "t3"}, nil, nil},
		"homônimo de um autorizado": {[]string{travada, "Carla Nunes"}, t3("Carla Nunes"), []string{"t3"}, nil, nil},
		"ao lado de um cliente autorizado": {[]string{travada, "Ana Maria Souza"},
			append(t3("Carla Nunes"), [3]string{"tasks_9101_1.json", "Reunião com o cliente Silva", "Ana Maria Souza"}), []string{"t3"}, []string{"t2"}, []string{"ClickUp"}},
		"em outra lista, só o Doc do espaço fica de fora": {[]string{travada}, [][3]string{{"tasks_9102_0.json", "Triagem de novo contato", "Carla Nunes"}},
			[]string{"t4"}, nil, []string{daLista, arquivado}},
		"só o título do Doc cita":         {[]string{travada}, [][3]string{{"docs_9001.json", daLista, "Carla Nunes"}}, nil, nil, []string{doEspaco, arquivado}},
		"só o título da página cita":      {[]string{travada}, [][3]string{{"doc_pages_d1-100.json", "Provas", "Carla Nunes"}}, nil, nil, []string{doEspaco, arquivado}},
		"só o texto do Doc cita":          {[]string{travada}, [][3]string{{"doc_pages_d1-100.json", "- Contrato", "- CPF 111.444.777-35"}}, nil, nil, []string{doEspaco, arquivado}},
		"só a pasta da lista do Doc cita": {[]string{travada}, [][3]string{{"folders_7001.json", `"name":"Clientes"`, `"name":"Carla Nunes"`}}, nil, nil, []string{doEspaco}},
		"só a pasta do Doc cita": {[]string{travada}, [][3]string{{"folders_7001.json", `"name":"Clientes"`, `"name":"Carla Nunes"`},
			{"docs_9001.json", `{"id": "9101", "type": 6}`, `{"id": "8001", "type": 5}`}}, nil, nil, []string{doEspaco}},
		"sem cliente travado, nada muda": {[]string{"Carla Nunes|111.444.777-35"}, t3("Carla Nunes"),
			nil, []string{"t3"}, []string{"ClickUp", daLista, doEspaco, arquivado}},
	} {
		t.Run(nome, func(t *testing.T) {
			it := novaImportacaoTeste(t)
			for _, x := range c.trocas {
				it.s.Trocar(x[0], x[1], x[2])
			}
			p := it.comClientes(t, c.clientes...)
			for rodada := range 2 {
				_, r := it.rodarAteOFim(t)
				if ts := travadas(r); !slices.Equal(ts, c.travadas) {
					t.Errorf("rodada %d: sem cliente pela trava = %q, quer %q (%+v)", rodada, ts, c.travadas, r.Vinculos.SemCliente)
				}
				if ts := it.ligadas(t); !slices.Equal(ts, c.ligadas) {
					t.Errorf("rodada %d: ligadas = %q, quer %q", rodada, ts, c.ligadas)
				}
				if docs := p.naMemoria(); !slices.Equal(docs, c.memoria) {
					t.Errorf("rodada %d: memória = %q, quer %q", rodada, docs, c.memoria)
				}
				it.retomarImportacao(t, true)
			}
		})
	}
}

// O job que cai na fase de Docs retoma do cursor sem passar de novo pela vinculos: a trava vem dele.
func TestTravaDoClienteSobreviveARetomada(t *testing.T) {
	it := novaImportacaoTeste(t)
	it.s.Trocar("tasks_9101_1.json", "Contestação — Souza", "Carla Nunes")
	it.s.Trocar("tasks_9101_1.json", "Reunião com o cliente Silva", "Ana Maria Souza")
	p := it.comClientes(t, "Carla Nunes||travado", "Ana Maria Souza")
	it.rodarPrevia(t)
	it.confirmar(t)
	p.falhas = 1
	if err := it.rodar(t, 1); err == nil {
		t.Fatal("a pasta fora do ar devia devolver erro para o River tentar de novo")
	}
	if it.contar(t, `SELECT count(*) FROM importacoes WHERE tenant_id = $1 AND cursor->>'fase' = 'docs'`) != 1 {
		t.Fatal("o cursor devia parar na fase docs")
	}
	if _, r := it.rodarAteOFim(t); !slices.Equal(travadas(r), []string{"t3"}) || !slices.Equal(p.naMemoria(), []string{"ClickUp"}) {
		t.Fatalf("sem cliente pela trava = %q e memória = %q; quer t3 e só a tarefa ligada", travadas(r), p.naMemoria())
	}
}

// A subtarefa que aponta cliente travado não herda o da tarefa de cima (spec 100, item 19): sai no relatório, e nada dela nem o
// Doc ao lado vai à memória do cliente de cima, na primeira rodada nem na seguinte.
func TestSubtarefaDeClienteTravadoNaoHerdaODaDeCima(t *testing.T) {
	for _, memoria := range []bool{true, false} {
		it := novaImportacaoTeste(t)
		it.s.Trocar(paginaT1, "Petição inicial — Silva", "Ana Maria Souza")
		it.s.Trocar(paginaT1, "Calcular custas", "Carla Nunes")
		it.s.Trocar(paginaT1, `"linked_tasks":[],"attachments":[]`, `"linked_tasks":[],"attachments":[{"id":"a3","date":1730300000000,"title":"rg.pdf",
			"extension":"pdf","mimetype":"application/pdf","parent_id":"t1a","size":19,"deleted":false,"url":"{{BASE}}/anexos/procuracao.pdf"}]`)
		p := it.comClientes(t, "Carla Nunes||travado", "Ana Maria Souza")
		var quer []string
		if memoria {
			quer = []string{"ClickUp · Processos / Ana Maria Souza", "procuracao.pdf"}
		}
		it.executar(t, `UPDATE importacoes SET indexar_no_caco = $2 WHERE tenant_id = $1`, memoria)
		for rodada := range 2 {
			_, r := it.rodarAteOFim(t)
			it.conferirLigadas(t, "t1")
			var nomes []string
			for _, m := range p.memorias {
				nomes = append(nomes, m.Nome)
			}
			slices.Sort(nomes)
			if nomes = slices.Compact(nomes); !slices.Equal(nomes, quer) || !slices.Equal(travadas(r), []string{"t1a"}) {
				t.Errorf("memória ligada = %v, rodada %d: memória = %q, quer %q; sem cliente pela trava = %q, quer t1a", memoria, rodada, nomes, quer, travadas(r))
			}
			it.retomarImportacao(t, true)
		}
		if n := it.contar(t, `SELECT count(*) FROM tarefas_anexos WHERE tenant_id = $1 AND nome = 'rg.pdf'`); n != 1 {
			t.Errorf("anexos da subtarefa no NM = %d, quer 1", n)
		}
	}
}
