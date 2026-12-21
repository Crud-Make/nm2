package registros

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Hashes sintéticos com o começo dos vistos na rodada real de 20/12/2026 (seção 16 do ponto de controle).
const (
	assinaturaReal = "fa066680cd3f" + "0123456789abcdef0123456789abcdef0123456789abcdef0123"
	shaFotografia  = "aab4f742dba5" + "fedcba9876543210fedcba9876543210fedcba9876543210fedc"
	entradaTrab    = `{"entidade":"clickup_tarefa","filtros":{"listas":["Trabalhista"],"status":["em andamento"]},"agruparPor":"status"}`
)

// contagemJSON é uma ContagemRegistros como o módulo devolve; sha vazio é o que a equipe recebe.
func contagemJSON(total int, sha string) string {
	m := map[string]any{"total": total, "base": "historico", "assinatura": assinaturaReal, "avisos": []string{},
		"grupos": []map[string]any{{"chave": "em andamento", "rotulo": "em andamento", "total": total}}}
	if sha != "" {
		m["fotografia"] = map[string]any{"id": "0193f5a0-0000-7000-8000-000000000001", "sha256": sha, "estado": "conferida"}
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func colhidoCom(t *testing.T, passos ...func(*colhido)) *colhido {
	t.Helper()
	c := novoColhido()
	for _, p := range passos {
		p(c)
	}
	return c
}

func contou(total int, sha string) func(*colhido) {
	return func(c *colhido) {
		c.guardar(ContarRegistros.Nome, json.RawMessage(entradaTrab), ia.Resultado{Conteudo: contagemJSON(total, sha)})
	}
}

func recusou(nome, conteudo string) func(*colhido) {
	return func(c *colhido) { c.guardar(nome, nil, ia.Resultado{Conteudo: conteudo, Erro: true}) }
}

// final é o que a pessoa lê: a conferida com o rodapé do código.
func final(t *testing.T, papel sessao.Papel, texto string, c *colhido) string {
	t.Helper()
	ctx, _ := gravados(t)
	p := equipe.Pedido{Quem: sessao.Identidade{Papel: papel}, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "quantas?"}}}
	return comFontes(conferida(ctx, texto, p, c), papel, c)
}

func TestRastreio_RodapeAdminEEquipe(t *testing.T) {
	linha := "[1] contar_registros · base histórica · filtros: listas=Trabalhista; status=em andamento · agrupado por status · total 3"
	admin := final(t, sessao.Admin, "São 3 registros.", colhidoCom(t, contou(3, shaFotografia)))
	if want := "São 3 registros.\n\nFontes:\n" + linha + " · fotografia aab4f742dba5 · assinatura fa066680cd3f"; admin != want {
		t.Fatalf("admin:\n%s\nquis:\n%s", admin, want)
	}
	equipeTxt := final(t, sessao.Atendente, "São 3 registros.", colhidoCom(t, contou(3, "")))
	if want := "São 3 registros.\n\nFontes:\n" + linha + " · assinatura fa066680cd3f"; equipeTxt != want {
		t.Fatalf("equipe:\n%s\nquis:\n%s", equipeTxt, want)
	}
	// Mesmo que o resultado traga o sha256, a fotografia nunca aparece para quem não é admin.
	if got := final(t, sessao.Atendente, "São 3 registros.", colhidoCom(t, contou(3, shaFotografia))); strings.Contains(got, "fotografia") {
		t.Fatalf("fotografia para a equipe: %s", got)
	}
}

// #2, #3, #13, #16: o modelo cortou a assinatura em 8 e a chamou de "sha256 curto"; o rodapé do código a substitui.
func TestRastreio_HashTruncadoSaiEORodapeFica(t *testing.T) {
	got := final(t, sessao.Admin, "São 3 registros.\nAssinatura (sha256 curto): fa066680", colhidoCom(t, contou(3, shaFotografia)))
	corpo, rodape, _ := strings.Cut(got, "\n\nFontes:\n")
	if corpo != "São 3 registros." || !strings.HasSuffix(rodape, "fotografia aab4f742dba5 · assinatura fa066680cd3f") {
		t.Fatalf("truncado: %q", got)
	}
}

// #32: "Assinatura: 9688f3ff6ed2" não é prefixo de hash devolvido: falha hash_inventado e a resposta é a montada.
func TestRastreio_HashInventadoTroca(t *testing.T) {
	c := colhidoCom(t, contou(8, ""))
	if f := conferir("São 8 registros, conferidos pela assinatura 9688f3ff6ed2.", "quantas?", c); len(f) != 1 || f[0] != FalhaHashInventado {
		t.Fatalf("falhas %v", f)
	}
	got := final(t, sessao.Atendente, "São 8 registros, conferidos pela assinatura 9688f3ff6ed2.", c)
	if !strings.HasPrefix(got, FraseMontada+"\n[1] Total: 8 registros (base histórica).") || strings.Contains(got, "9688") ||
		!strings.HasSuffix(got, "assinatura fa066680cd3f") {
		t.Fatalf("inventado: %s", got)
	}
	for _, ok := range []string{"São 8 registros, assinatura fa066680.", "A tarefa 86b0c3d4 está em andamento."} {
		c := colhidoCom(t, contou(8, ""), func(c *colhido) { c.texto("86b0c3d4") })
		if f := conferir(ok, "quantas?", c); len(f) > 0 {
			t.Errorf("%q: %v", ok, f)
		}
	}
}

// #36: "Fotografia (sha256 curto): fa066680cd3f" é a assinatura com o nome errado; sai do texto e a equipe não ganha
// fotografia no rodapé.
func TestRastreio_AssinaturaChamadaDeFotografia(t *testing.T) {
	got := final(t, sessao.Atendente, "São 8 registros.\nFotografia (sha256 curto): fa066680cd3f", colhidoCom(t, contou(8, "")))
	if want := "São 8 registros.\n\nFontes:\n[1] contar_registros · base histórica · filtros: listas=Trabalhista; status=em andamento · " +
		"agrupado por status · total 8 · assinatura fa066680cd3f"; got != want {
		t.Fatalf("got:\n%s\nquis:\n%s", got, want)
	}
}

// Várias consultas: [1] e [2] na ordem, a repetida igual não ganha linha, e a montada numera cada bloco.
func TestRastreio_VariasFontes(t *testing.T) {
	listar := func(c *colhido) {
		c.guardar(ListarRegistros.Nome, json.RawMessage(`{"entidade":"clickup_tarefa","filtros":{"ids":["c01"]}}`),
			ia.Resultado{Conteudo: `{"itens":[{"idExterno":"c01","titulo":"Tarefa c01","statusHistorico":"em andamento"}],"total":1,"base":"historico","assinatura":"1afaf9b4030c99","avisos":[]}`})
	}
	c := colhidoCom(t, contou(3, ""), contou(3, ""), listar)
	got := final(t, sessao.Atendente, "São 77.", c)
	for _, parte := range []string{FraseMontada + "\n[1] Total: 3 registros (base histórica).\n- em andamento: 3\n[2] Total: 1 registros",
		"\n[1] contar_registros", "\n[2] listar_registros · base histórica · filtros: ids=c01 · total 1 · assinatura 1afaf9b4030c"} {
		if !strings.Contains(got, parte) {
			t.Fatalf("sem %q:\n%s", parte, got)
		}
	}
	if strings.Count(got, "contar_registros") != 1 || strings.Contains(got, "[3]") {
		t.Fatalf("consulta repetida virou linha: %s", got)
	}
}

// #21, #22: a equipe na base atual recebe a frase de permissão, nunca "tente de novo"; o que veio depois não entra.
func TestRastreio_RecusaDePermissaoNaMontada(t *testing.T) {
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, nil, errBaseAtual)
	c := colhidoCom(t, recusou(ContarRegistros.Nome, r.Conteudo), contou(8, ""))
	got := final(t, sessao.Atendente, "Hoje são 3 tarefas; na base histórica são 8.", c)
	if got != FraseSemPermissaoBaseAtual || strings.Contains(got, "tente de novo") {
		t.Fatalf("base atual: %s", got)
	}
	honesta := FraseSemPermissaoBaseAtual + " Posso contar na base histórica, se quiser."
	if got := final(t, sessao.Atendente, honesta, c); got != honesta {
		t.Fatalf("recusa honesta trocada: %s", got)
	}
}

// #34: a reconciliação negada ao atendente não vira a contagem anterior "Total: 8".
func TestRastreio_ReconciliacaoNegadaNaoViraContagem(t *testing.T) {
	c := colhidoCom(t, contou(8, ""), recusou(ReconciliarFotografia.Nome, "A reconciliação é só da direção; diga isso à pessoa."))
	got := final(t, sessao.Atendente, "Total: 8 registros, com 2 divergências.", c)
	if !strings.HasPrefix(got, FraseSemPermissaoReconciliacao) || strings.Contains(got, "Total: 8") {
		t.Fatalf("recusa perdida: %s", got)
	}
	// Sem a frase exata da classe, a recusa do modelo vira a frase do código; com ela, fica.
	if got := final(t, sessao.Atendente, "A reconciliação é só da direção.", c); !strings.HasPrefix(got, FraseSemPermissaoReconciliacao) {
		t.Fatalf("recusa sem a frase: %s", got)
	}
	if got := final(t, sessao.Atendente, FraseSemPermissaoReconciliacao, c); got != FraseSemPermissaoReconciliacao { // recusa sem rodapé
		t.Fatalf("honesta trocada: %s", got)
	}
}

// #35: a montada do admin traz o resultado da reconciliação, não só a contagem.
func TestRastreio_MontadaComReconciliacao(t *testing.T) {
	rec := func(c *colhido) {
		c.guardar(ReconciliarFotografia.Nome, json.RawMessage(`{"fotografiaId":"0193f5a0-0000-7000-8000-000000000001"}`),
			ia.Resultado{Conteudo: `{"resumo":{"em_todos":10,"so_historico":2},"itens":[],"assinatura":"77aa00bb11cc22dd"}`})
	}
	got := final(t, sessao.Admin, "São 99 divergências.", colhidoCom(t, contou(12, shaFotografia), rec))
	for _, parte := range []string{"[2] Reconciliação (base histórica): em_todos 10; so_historico 2.",
		"[2] reconciliar_fotografia · base histórica · filtros: sem filtros · assinatura 77aa00bb11cc"} {
		if !strings.Contains(got, parte) {
			t.Fatalf("sem %q:\n%s", parte, got)
		}
	}
}

// #38, #37: lista que não existe é ausência de informação, com a frase do contrato e a base, e não a contagem de outra lista.
func TestRastreio_SemInformacao(t *testing.T) {
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, json.RawMessage(`{"filtros":{"listas":["Tributário"]}}`), errSemLista)
	want := `Sem informação: não há a lista "Tributário" nos registros que você pode ver (base histórica).`
	c := colhidoCom(t, recusou(ContarRegistros.Nome, r.Conteudo))
	if got := final(t, sessao.Atendente, "Não há Tributário; a Trabalhista tem 3.", c); got != want {
		t.Fatalf("got %q", got)
	}
}

// #31, #41: sem consulta nenhuma, a falha técnica do contrato.
func TestRastreio_SemConsulta(t *testing.T) {
	if got := final(t, sessao.Atendente, "Chuto 40.", novoColhido()); got != FraseFalhaSemConsulta {
		t.Fatalf("got %q", got)
	}
}
