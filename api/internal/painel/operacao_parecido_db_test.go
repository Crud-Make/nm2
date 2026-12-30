package painel

import (
	"strings"
	"testing"
)

// Spec 115, item 13b: o nome escrito de ouvido ou com uma letra errada acha o cliente só quando nada bate exatamente, e a visão
// diz qual nome foi usado; dois parecidos viram pergunta; número errado e outro escritório não casam. O nome exato numa pasta
// arquivada também é exato: o parecido seria outra pessoa.
func TestOperacao_NomeParecido(t *testing.T) {
	m := novaMesaOperacao(t)
	beto := m.sessoes["beto"].UsuarioID
	for _, n := range []string{"Maria Umbuzeiro Fictícia", "Luiz Quixaba", "Luiz Facheiro", "Bras Fictício", "Braz Fictício", "Mário Jurema"} {
		m.pasta(t, m.a, n, beto, nil, false)
	}
	m.pasta(t, m.a, "Jerson Baraúna", beto, nil, false)
	m.pasta(t, m.a, "Gerson Baraúna", beto, nil, true)
	m.pasta(t, m.sessoes["outro"].TenantID, "Gonçalves Alheio", nil, nil, false)
	m.tarefaAberta(t, m.a, "Ligar para a Queiroz", beto, nil, nil, "pendente")
	banco := m.processo(t, m.a, "50012341720264047100", nil, 1, nil)
	if _, err := m.pool.Exec(t.Context(), `UPDATE processos SET parte_contraria = 'Banco Mandacaru' WHERE id = $1`, banco); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		termo                      string
		pastas, processos, tarefas int
		visao                      string
	}{
		{"Umbuseiro", 1, 0, 0, `Não achei "Umbuseiro"; o nome mais parecido é Maria Umbuzeiro Fictícia.`},
		{"a Umbuseiro", 1, 0, 0, `Não achei "a Umbuseiro"; o nome mais parecido é Maria Umbuzeiro Fictícia.`},
		{"Zé Umbuseiro", 0, 0, 0, ""}, // o nome curto também é nome: Zé não é a Maria
		{"Luis", 2, 0, 0, `os nomes mais parecidos são Luiz Facheiro e Luiz Quixaba. Qual deles é o certo?`},
		{"Mandakaru", 0, 1, 0, `Não achei "Mandakaru"; o nome mais parecido é Banco Mandacaru.`},
		{"Queirós", 0, 0, 1, `Não achei "Queirós"; o nome mais parecido é Queiroz.`},
		{"Bras", 1, 0, 0, ""},
		{"umbuzeiro", 1, 0, 0, ""},
		{"Maria Jurema", 0, 0, 0, ""},
		{"Gerson Barauna", 0, 0, 0, "arquivada a pasta de Gerson Baraúna"},
		{"dona Umbuzeiro", 1, 0, 0, ""},
		{"Gonsalves", 0, 0, 0, ""},
		{"5001235-17.2026.4.04.7100", 0, 0, 0, ""},
	} {
		v := m.ver(t, "beto", OperacaoResponsavel, "", c.termo)
		tem := [3]int{v.parte(t, "pastas").Total, v.parte(t, "processos").Total, v.parte(t, "tarefas abertas").Total}
		if tem != [3]int{c.pastas, c.processos, c.tarefas} || len(v.Partes) != 4 {
			t.Errorf("%q = pastas, processos e tarefas %v em %d partes, quer %d, %d e %d", c.termo, tem, len(v.Partes), c.pastas, c.processos, c.tarefas)
		}
		if c.visao == "" && strings.Contains(v.Visao, "Não achei") || !strings.Contains(v.Visao+v.PastaArquivada, c.visao) {
			t.Errorf("%q: visão = %q, quer %q", c.termo, v.Visao, c.visao)
		}
		if (tem == [3]int{}) != (v.Vazio != "") {
			t.Errorf("%q: vazio = %q com %v", c.termo, v.Vazio, tem)
		}
	}
}

// Com uma leitura fora do ar não dá para dizer que o nome exato não existe: a segunda tentativa não acontece.
func TestOperacao_ParecidoSoComTudoLido(t *testing.T) {
	m := novaMesaOperacao(t)
	m.pasta(t, m.a, "Maria Umbuzeiro", nil, nil, false)
	for _, fora := range [][]string{nil, {"tarefas abertas"}} {
		l := &leituraDaOperacao{Operador: m.op, quem: m.sessoes["beto"], agora: m.agora, hoje: m.agora, out: Operacao{NaoResponderam: fora}}
		if err := l.verResponsavel(t.Context(), "Umbuseiro"); err != nil {
			t.Fatal(err)
		}
		if tentou := l.out.parte(t, "pastas").Total == 1; tentou != (fora == nil) || tentou != strings.Contains(l.out.Visao, "Não achei") {
			t.Errorf("fora do ar %v: pastas = %+v, visão = %q", fora, l.out.Partes, l.out.Visao)
		}
	}
}

// A parte contrária que o item não mostra também casa: sem o nome à mão, a visão diz ao menos que é parecido.
func TestNomesAchados_SemONome(t *testing.T) {
	if ns := nomesAchados([]string{"Mandakaru"}, []ItemOperacao{{Nome: "5001234", Cliente: "Maria"}}); len(ns) != 0 {
		t.Errorf("nomes = %v", ns)
	}
}

// Spec 116, item 31: a pasta arquivada com o nome procurado é dita, com quem respondia por ela e o link, também quando há tarefa dele; a
// ativa de mesmo nome não puxa o aviso, e a de outro escritório não aparece.
func TestOperacao_PastaArquivada(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	ivo := m.pasta(t, m.a, "Ivo Prates", ana, beto, true)
	m.pasta(t, m.a, "Jurema Sem Ninguém", nil, nil, true)
	m.pasta(t, m.a, "Teodoro Ativo", ana, nil, false) // "ativo" tem "ivo" dentro e não é o Ivo
	m.pasta(t, m.a, "Teodoro Arquivado", ana, nil, true)
	m.pasta(t, m.sessoes["outro"].TenantID, "Zacarias Alheio", nil, nil, true)
	doIvo := "Está arquivada a pasta de Ivo Prates (advogado Ana, estagiário Beto, /controladoria/" + ivo.String() + ")"
	for termo, quer := range map[string]string{"Ivo": doIvo, "Seu Ivo": doIvo, "Dr. Ivo Prates": doIvo, "senhora Jurema": "Jurema Sem Ninguém (sem responsável, ",
		"Teodoro": "", "Zacarias": ""} {
		v := m.ver(t, "beto", OperacaoResponsavel, "", termo)
		if tem := v.PastaArquivada != ""; tem != (quer != "") || !strings.Contains(v.PastaArquivada, quer) || tem && v.Vazio == nadaComOTermo {
			t.Errorf("%q: arquivada = %q, vazio = %q", termo, v.PastaArquivada, v.Vazio)
		}
	}
	if v := m.ver(t, "beto", OperacaoDocumentos, "", "dona Ivo"); !strings.Contains(v.PastaArquivada, doIvo) || v.Vazio != soArquivada {
		t.Errorf("documentos do arquivado = %q, %q", v.PastaArquivada, v.Vazio)
	}
	m.tarefaAberta(t, m.a, "Devolver os originais", beto, ivo, nil, "pendente")
	if v := m.ver(t, "beto", OperacaoResponsavel, "", "Ivo"); v.parte(t, "tarefas abertas").Total != 1 || !strings.Contains(v.PastaArquivada, doIvo) || v.Vazio != "" {
		t.Errorf("com tarefa dele = %+v", v)
	}
}
