package tarefa

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 102, cenário 26: a pasta ou a lista que muda de espaço no ClickUp leva as tarefas para o lugar novo, e nada do lugar
// fechado entra no aberto.

const (
	no7001, no7002 = `"space":{"id":"7001"}`, `"space":{"id":"7002"}`
	nomeDaT1       = "Petição inicial — Silva"
	novoDaT1       = "7002 | Clientes | Processos | em análise | urgente"
)

// importarComUmAberto importa os dois espaços e abre no NM só o 7001: o 7002 segue fechado, como nasceu. antes muda o
// ClickUp da primeira rodada.
func importarComUmAberto(t *testing.T, antes func(*testing.T, *importacaoTeste)) *importacaoTeste {
	t.Helper()
	it := novaImportacaoTeste(t)
	it.s.ComDoisEspacos()
	it.s.Trocar("spaces_9001_dois_espacos.json", `"name":"Jurídico","private":true`, `"name":"Jurídico","private":false`)
	it.s.Trocar("tags_7002.json", `{"tags":[]}`, `{"tags":[{"name":"urgente"},{"name":"cliente vip"}]}`)
	comEquipe(t, it)
	antes(t, it)
	it.rodarAteOFim(t)
	it.executar(t, `UPDATE espacos SET privado = false WHERE tenant_id = $1 AND id = $2`, it.internoDe(t, tipoMapaEspaco, clickupteste.EspacoID))
	return it
}

func nadaAntes(*testing.T, *importacaoTeste) {}

func fixtureDoClickUp(t *testing.T, nome string) string {
	t.Helper()
	b, err := os.ReadFile("clickup/clickupteste/fixtures/" + nome)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// mudarLista passa a 9102, que tem status próprios e a t4, para o espaço 7002.
func mudarLista(t *testing.T, it *importacaoTeste) {
	t.Helper()
	todas := fixtureDoClickUp(t, "lists_space_7001.json")
	it.s.Trocar("lists_space_7001.json", todas, `{"lists":[]}`)
	lista := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(todas), `{"lists":[`), `]}`)
	it.s.Trocar("lists_space_7002.json", `{"lists":[`, `{"lists":[`+lista+`,`)
	it.s.Trocar("tasks_9102_0.json", no7001, no7002)
	it.s.MudarDeEspaco(clickupteste.ListaSemPasta, clickupteste.EspacoDois)
}

// mudarPasta passa a 8001, com a lista 9101 e as quatro tarefas dela, para o espaço 7002.
func mudarPasta(t *testing.T, it *importacaoTeste) {
	t.Helper()
	pasta := fixtureDoClickUp(t, "folders_7001.json")
	it.s.Trocar("folders_7001.json", pasta, `{"folders":[]}`)
	it.s.Trocar("folders_7002.json", `{"folders":[]}`, pasta)
	for _, pagina := range []string{paginaT1, paginaT1, "tasks_9101_1.json", "tasks_9101_1.json"} {
		it.s.Trocar(pagina, no7001, no7002)
	}
	it.s.MudarDeEspaco(clickupteste.PastaID, clickupteste.EspacoDois)
	it.s.MudarDeEspaco(clickupteste.ListaID, clickupteste.EspacoDois)
}

func (it *importacaoTeste) marco(t *testing.T) time.Time {
	t.Helper()
	l, _ := it.estado(t)
	return l.SincronizadaAte.Time
}

// trazer roda o incremental, que tem que andar o marco, e exige que a prévia tenha contado como novo o que a gravação criou.
func (it *importacaoTeste) trazer(t *testing.T) (previaImportacao, relatorioImportacao) {
	t.Helper()
	antes, marco := it.estruturaNoBanco(t), it.marco(t)
	it.retomar(t)
	p := it.rodarPrevia(t)
	_, r := it.rodarConfirmada(t)
	depois := it.estruturaNoBanco(t)
	if !it.marco(t).After(marco) {
		t.Errorf("a rodada segurou o marco: %+v", r.Falhas)
	}
	for i, tipo := range map[int]string{0: tipoMapaEspaco, 1: tipoMapaPasta, 2: tipoMapaLista, 8: tipoPreviaComentario} {
		if n := p.Itens[slices.Index(tiposDaPrevia, tipo)].Novos; n != depois[i]-antes[i] {
			t.Errorf("%s: a prévia disse %d novos e a gravação criou %d", tipo, n, depois[i]-antes[i])
		}
	}
	return p, r
}

// lugarNoNM é o espaço do ClickUp, a pasta, a lista, o status e as etiquetas da tarefa; status e etiqueta têm que ser do lugar.
func (it *importacaoTeste) lugarNoNM(t *testing.T, externo string) string {
	t.Helper()
	return it.texto(t, `SELECT coalesce((SELECT concat_ws(' | ', e.id_externo, p.nome, l.nome, s.nome,
			(SELECT string_agg(g.nome, ',') FROM tarefas_tags tt JOIN tags_tarefa g ON g.tenant_id = tt.tenant_id AND g.id = tt.tag_id
				AND g.espaco_id = l.espaco_id WHERE tt.tenant_id = t.tenant_id AND tt.tarefa_id = t.id))
		FROM tarefas t JOIN listas l ON l.tenant_id = t.tenant_id AND l.id = t.lista_id
		LEFT JOIN pastas p ON p.tenant_id = l.tenant_id AND p.id = l.pasta_id
		JOIN status_tarefa s ON s.tenant_id = t.tenant_id AND s.id = t.status_id
			AND (s.lista_id = l.id OR s.pasta_id = l.pasta_id OR s.espaco_id = l.espaco_id)
		JOIN importacoes_mapa e ON e.tenant_id = l.tenant_id AND e.tipo = 'espaco' AND e.id_interno = l.espaco_id
		WHERE t.tenant_id = $1 AND t.chave_origem = '`+externo+`'), 'sem lugar')`)
}

func TestMudouDeEspacoLevaAsTarefas(t *testing.T) {
	for nome, c := range map[string]struct {
		mudar   func(*testing.T, *importacaoTeste)
		nasce   [9]int
		lugares map[string]string
		linhas  map[string]string // tipo e id no relatório → o link
	}{
		"lista com status próprios": {mudarLista, [9]int{2: 1, 3: 2}, map[string]string{"t4": "7002 | Entrada | aberta"},
			map[string]string{"lista 9102": "https://app.clickup.com/9001/v/l/li/9102"}},
		"pasta com lista": {mudarPasta, [9]int{1: 1, 2: 1, 3: 4}, map[string]string{"t1": novoDaT1,
			"t1a": "7002 | Clientes | Processos | novo", "t2": "7002 | Clientes | Processos | pronto | cliente vip",
			"t3": "7002 | Clientes | Processos | arquivado"},
			map[string]string{"pasta 8001": "https://app.clickup.com/9001/v/f/8001", "lista 9101": "https://app.clickup.com/9001/v/l/li/9101"}},
	} {
		t.Run(nome, func(t *testing.T) {
			it := importarComUmAberto(t, nadaAntes)
			const valores = `SELECT count(*) FROM tarefas_campos_valores WHERE tenant_id = $1`
			fora, quero, tinha := atendenteNovo(t, it.pool, it.e), it.estruturaNoBanco(t), it.contar(t, valores)
			for i, n := range c.nasce {
				quero[i] += n
			}
			c.mudar(t, it)
			p, r := it.trazer(t)
			conferirItem(t, p, itemDaPrevia{Tipo: tipoMapaLista, Novos: 1, SemMudanca: 2})
			if n := p.Itens[slices.Index(tiposDaPrevia, tipoMapaTarefa)].AAtualizar + p.Itens[slices.Index(tiposDaPrevia, tipoSubtarefa)].AAtualizar; n != len(c.lugares) {
				t.Errorf("a prévia disse %d tarefas a atualizar, quer %d", n, len(c.lugares))
			}
			for range 2 {
				for externo, lugar := range c.lugares {
					if l := it.lugarNoNM(t, externo); l != lugar {
						t.Errorf("%s em %q, quer %q", externo, l, lugar)
					}
					if ConferirVisivel(t.Context(), it.pool, fora, mustUUID(it.internoDe(t, tipoMapaTarefa, externo))) == nil {
						t.Errorf("%s: quem não é do espaço fechado ainda a vê", externo)
					}
				}
				if n := it.estruturaNoBanco(t); n != quero || it.contar(t, valores) != tinha || len(it.conflitos(t)) != 0 {
					t.Fatalf("no NM %v, quer %v; %d valores, quer %d; conflitos %+v", n, quero, it.contar(t, valores), tinha, it.conflitos(t))
				}
				it.deNovo(t) // repetir não muda nada
			}
			for item, link := range c.linhas {
				if n := len(slices.DeleteFunc(slices.Clone(r.Falhas), func(f falhaImportacao) bool {
					return f.Tipo+" "+f.IDExterno != item || !strings.HasPrefix(f.Motivo, "entrou ") || !strings.Contains(f.Motivo, link)
				})); n != 1 {
					t.Errorf("%d linhas de %s com o link, quer 1: %+v", n, item, r.Falhas)
				}
			}
			if _, r := it.estado(t); slices.ContainsFunc(r.Falhas, func(f falhaImportacao) bool { return strings.Contains(f.Motivo, "mudou de espaço") }) {
				t.Errorf("a rodada seguinte repetiu o aviso: %+v", r.Falhas)
			}
		})
	}
}

// tudoDaT1 conta o que a t1 tem no NM.
const tudoDaT1 = `SELECT concat_ws(' ',
	(SELECT count(*) FROM tarefas_comentarios WHERE tenant_id = $1 AND tarefa_id = t.id), (SELECT count(*) FROM tarefas_anexos WHERE tenant_id = $1 AND tarefa_id = t.id),
	(SELECT count(*) FROM tempo_lancamentos WHERE tenant_id = $1 AND tarefa_id = t.id), (SELECT count(*) FROM tarefas_historico WHERE tenant_id = $1 AND tarefa_id = t.id),
	(SELECT count(*) FROM tarefas_dependencias WHERE tenant_id = $1 AND tarefa_id = t.id),
	(SELECT count(*) FROM importacoes_mapa WHERE tenant_id = $1 AND tipo = 'doc' AND id_externo = 'd1-100')) FROM tarefas t WHERE t.tenant_id = $1 AND t.chave_origem = 't1'`

// novidadesDaT1 põe na t1, no ClickUp, um comentário, um anexo, um tempo, uma passagem de status, uma dependência e um Doc.
func novidadesDaT1(it *importacaoTeste, pagina string) {
	it.s.Trocar(pagina, `"date_updated":"1730500000000"`, `"date_updated":"`+agoraMs()+`"`)
	it.s.Trocar("comments_t1.json", `{"comments":[`, comentarioNovo)
	it.s.Trocar(pagina, `"attachments":[`, `"attachments":[{"id":"a9","title":"laudo.pdf","extension":"pdf","mimetype":"application/pdf","size":19,"url":"{{BASE}}/anexos/procuracao.pdf"},`)
	de := time.Now().Add(-2 * time.Hour).UnixMilli()
	it.s.Trocar("time_entries_9001.json", `{"data":[`, fmt.Sprintf(`{"data":[{"id":"te9","task":{"id":"t1","name":"Laudo"},"wid":"9001",
		"user":{"id":101,"username":"Ana Souza","email":"ana@escritorio.test"},"start":"%d","end":"%d","duration":"3600000","tags":[],"at":"%[2]d"},`, de, de+3600000))
	it.s.Trocar(pagina, `"dependencies":[`, `"dependencies":[{"task_id":"t1","depends_on":"t3","type":0},`)
	it.s.PassouPor("t1", entrou("novo", 0), entrou("em análise", 2))
	docEm(it.s, int(clickup.PaiTarefa), "t1")
}

// A t1 mudada nos dois lados fica no espaço aberto do NM, com o lugar dela no ClickUp fechado: nada novo entra nela, e quando o
// conflito acaba ela vai para o lugar novo com o que faltou.
func TestLugarFechadoNaoVazaPelaTarefaEmConflito(t *testing.T) {
	for nome, c := range map[string]struct {
		antes, mudar         func(*testing.T, *importacaoTeste)
		pagina, lugar, lista string
	}{
		"mudou a pasta": {nadaAntes, mudarPasta, paginaT1, novoDaT1, "Processos (Administrativo)"},
		"mudou só a tarefa": {mudarLista, func(t *testing.T, it *importacaoTeste) {
			moverT1(t, it)
			it.s.Trocar("tasks_9102_0.json", no7001, no7002)
		}, "tasks_9102_0.json", "7002 | Entrada | aberta | urgente", "Entrada"},
	} {
		t.Run(nome, func(t *testing.T) {
			it := importarComUmAberto(t, c.antes)
			it.editarNoNM(t, "t1", "Do NM")
			c.mudar(t, it)
			novidadesDaT1(it, c.pagina)
			antes := it.texto(t, tudoDaT1)
			for range 2 {
				_, r := it.trazer(t)
				if depois := it.texto(t, tudoDaT1); depois != antes || len(it.conflitos(t)) != 1 {
					t.Fatalf("entrou na t1 do espaço aberto: %s → %s (comentários, anexos, tempo, histórico, dependências, Doc); conflitos %+v",
						antes, depois, it.conflitos(t))
				}
				if n := len(slices.DeleteFunc(slices.Clone(r.Falhas), func(f falhaImportacao) bool {
					return f.TarefaIDExterno != "t1" || !strings.HasPrefix(f.Motivo, "entrou ")
				})); n != 1 {
					t.Fatalf("%d linhas da t1 no relatório, quer uma: %+v", n, r.Falhas)
				}
				if l := it.conflitos(t)["t1"].campo(campoLista); l == nil || l.NoNM != "Processos" || l.NoClickUp != c.lista {
					t.Fatalf("lista no conflito = %+v, quer Processos e %s", l, c.lista)
				}
			}
			it.editarNoNM(t, "t1", nomeDaT1) // o NM voltou ao que era: o conflito fecha sozinho
			it.trazer(t)
			if l := it.lugarNoNM(t, "t1"); l != c.lugar || len(it.conflitos(t)) != 0 {
				t.Fatalf("t1 em %q com conflitos %+v, quer %q", l, it.conflitos(t), c.lugar)
			}
			tinha, tem := strings.Fields(antes), strings.Fields(it.texto(t, tudoDaT1))
			for i, o := range []string{"comentários", "anexos", "tempo"} {
				a, _ := strconv.Atoi(tinha[i])
				if b, _ := strconv.Atoi(tem[i]); b != a+1 {
					t.Errorf("%s da t1: %d, quer %d depois do conflito", o, b, a+1)
				}
			}
			if tem[5] != "0" {
				t.Error("o Doc do lugar fechado entrou")
			}
		})
	}
}

// Resolver o conflito deixando a t1 onde está não solta o que é do lugar fechado; posta na lista nova, ela recebe.
func TestTarefaPresaSoRecebeNaListaNova(t *testing.T) {
	it := importarComUmAberto(t, nadaAntes)
	it.editarNoNM(t, "t1", "Do NM")
	mudarPasta(t, it)
	novidadesDaT1(it, paginaT1)
	antes := it.texto(t, tudoDaT1)
	it.trazer(t)
	if err := (Importacoes{Banco: it.pool}).resolverConflito(t.Context(), gestorDe(it.e), it.conflitos(t)["t1"].id); err != nil {
		t.Fatal(err)
	}
	it.trazer(t)
	if depois := it.texto(t, tudoDaT1); depois != antes || len(it.conflitos(t)) != 0 {
		t.Fatalf("entrou na t1 do espaço aberto depois de resolver: %s → %s, conflitos %+v", antes, depois, it.conflitos(t))
	}
	it.executar(t, `UPDATE tarefas SET lista_id = $2 WHERE tenant_id = $1 AND chave_origem = 't1'`, it.internoDe(t, tipoMapaLista, clickupteste.ListaID))
	it.trazer(t)
	if depois := it.texto(t, tudoDaT1); depois == antes || it.nomeDa(t, "t1") != "Do NM" {
		t.Fatalf("na lista nova a t1 %q ficou com %s", it.nomeDa(t, "t1"), depois)
	}
}

// O lugar novo que o NM recusa (o nome da pasta passa do limite) não deixa nada dele entrar na lista de antes, que é aberta;
// com o nome certo, a rodada seguinte leva tudo.
func TestLugarNovoRecusadoNaoVazaNaListaDeAntes(t *testing.T) {
	it := importarComUmAberto(t, nadaAntes)
	mudarPasta(t, it)
	longo := strings.Repeat("n", 101)
	it.s.Trocar("folders_7002.json", `"name":"Clientes"`, `"name":"`+longo+`"`)
	it.s.Trocar(paginaT1, tituloT1, tituloT1B)
	novidadesDaT1(it, paginaT1)
	antes, lugar, marco := it.texto(t, tudoDaT1), it.lugarNoNM(t, "t1"), it.marco(t)
	it.deNovo(t)
	if depois := it.texto(t, tudoDaT1); depois != antes || it.lugarNoNM(t, "t1") != lugar || it.nomeDa(t, "t1") != nomeDaT1 || it.marco(t).After(marco) {
		t.Fatalf("t1 %q em %q com %s; quer a de antes, em %q com %s, e o marco parado", it.nomeDa(t, "t1"), it.lugarNoNM(t, "t1"), depois, lugar, antes)
	}
	it.s.Trocar("folders_7002.json", longo, "Clientes")
	it.trazer(t)
	if it.lugarNoNM(t, "t1") != novoDaT1 || it.nomeDa(t, "t1") != "Petição revista" || it.texto(t, tudoDaT1) == antes {
		t.Fatalf("t1 %q em %q", it.nomeDa(t, "t1"), it.lugarNoNM(t, "t1"))
	}
}
