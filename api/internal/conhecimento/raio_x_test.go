package conhecimento

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// O export do ClickUp de controladoria/clickup_ler_test.go:5 com IDs reais, em pedaços: cada tarefa vai do fim do
// marcador dela até o próximo marcador (controladoria/clickup_ler.go:21).
const (
	exportPreambulo = "# Lista: Cliente Exemplo\n\n"
	marcador1       = "<!-- registro-clickup:86adx58y4 -->"
	bloco1          = "\n\n#### Pedir documentos\n\n**Status:** complete\n\n**Prioridade:** urgent\n\n**Prazo:** 2026-01-10\n\n" +
		"**Descrição original**\n\n```text\nVer processo 0000001-23.2025.8.26.0100\n```\n\nComentário · data · autor\n\n" +
		"```text\nCerto\n```\n\n"
	marcador2 = "<!-- registro-clickup:86akgu78y -->"
	bloco2    = "\n\n#### Segunda\n\n**Status:** open\n\n**Descrição original**\n\n```text\n<p><br/></p>\n```\n"
	export    = exportPreambulo + marcador1 + bloco1 + marcador2 + bloco2
)

// trechoDeTeste é um trecho como fica no banco: o conteúdo e o tarefa_id ("" grava nulo).
type trechoDeTeste struct{ conteudo, tarefa string }

// gravada cria a fonte com o original e grava os trechos dados como versão ativa no fragmentador atual, sem passar
// pelo fragmentador: o teste escolhe o jeito certo ou o errado.
func (b base) gravada(t *testing.T, quem sessao.Identidade, nome, original string, ts ...trechoDeTeste) pgtype.UUID {
	t.Helper()
	ctx := t.Context()
	var fonte, versao pgtype.UUID
	if err := b.pool.QueryRow(ctx, `INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, criada_por)
		VALUES ($1, $2, 'documento', $3, md5($3), $4) RETURNING id`, quem.TenantID, nome, original, quem.UsuarioID).Scan(&fonte); err != nil {
		t.Fatal(err)
	}
	if err := b.pool.QueryRow(ctx, `INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo,
		fragmentador) VALUES ($1, $2, 1, 'm', 'h', $3) RETURNING id`, quem.TenantID, fonte, fragmentadorAtual).Scan(&versao); err != nil {
		t.Fatal(err)
	}
	for i, tr := range ts {
		if _, err := b.pool.Exec(ctx, `INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding,
			tarefa_id) VALUES ($1, $2, $3, $4, $5, array_fill(0.1::real, ARRAY[1536])::vector, nullif($6::text, ''))`,
			quem.TenantID, versao, fonte, i, tr.conteudo, tr.tarefa); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.pool.Exec(ctx, `UPDATE fontes_conhecimento SET versao_ativa_id = $3, estado = 'pronta' WHERE tenant_id = $1 AND id = $2`,
		quem.TenantID, fonte, versao); err != nil {
		t.Fatal(err)
	}
	return fonte
}

// exportCerto é o export cortado pelo marcador como o fragmentador 4 grava: cabeçalho, "Lista:" e o bloco sem marcador.
func exportCerto() []trechoDeTeste {
	return []trechoDeTeste{{strings.TrimSpace(exportPreambulo), ""},
		{"[Tarefa 86adx58y4] Pedir documentos\nLista: Cliente Exemplo\n" + strings.TrimSpace(bloco1), "86adx58y4"},
		{"[Tarefa 86akgu78y] Segunda\nLista: Cliente Exemplo\n" + strings.TrimSpace(bloco2), "86akgu78y"}}
}

// exportErrado deixa o marcador da segunda tarefa no fim do trecho da primeira: a mistura que a equipe viu.
func exportErrado() []trechoDeTeste {
	return []trechoDeTeste{{strings.TrimSpace(exportPreambulo), ""},
		{"[Tarefa 86adx58y4] Pedir documentos\n" + strings.TrimSpace(bloco1) + "\n\n" + marcador2, "86adx58y4"},
		{"[Tarefa 86akgu78y] Segunda\n" + strings.TrimSpace(bloco2), "86akgu78y"}}
}

// Spec 091, 2ª rodada: com marcador, o gabarito das tarefas é o marcador e o marcador de outra tarefa dentro do trecho é
// mistura; o export gravado certo não tem problema, o errado acusa id_de_outra_tarefa, e o fragmento único sem tarefa
// (o corte antigo) acusa a mistura e as duas tarefas sem fragmento.
func TestValidarFragmentos_MarcadorDoExport(t *testing.T) {
	casos := []struct {
		nome      string
		trechos   []trechoDeTeste
		problemas map[string]int
		estranhos []string
	}{
		{"certo", exportCerto(), map[string]int{}, nil},
		{"errado", exportErrado(), map[string]int{ProblemaIDDeOutra: 1}, []string{"86akgu78y"}},
		{"sem corte", []trechoDeTeste{{strings.TrimSpace(export), ""}},
			map[string]int{ProblemaIDDeOutra: 1, ProblemaSemFragmento: 2}, []string{"86adx58y4", "86akgu78y"}},
	}
	for _, c := range casos {
		b := novaBase(t)
		b.gravada(t, b.a, "Drive · espacos/12/006.md", export, c.trechos...)
		v, err := b.s.ValidarFragmentos(t.Context(), b.a.TenantID, "006.md")
		if err != nil {
			t.Fatal(err)
		}
		if f := v.Fontes[0]; f.TarefasNoOriginal != 2 || !mapsIguais(v.Problemas, c.problemas) {
			t.Errorf("%s: problemas %v, tarefas no original %d", c.nome, v.Problemas, f.TarefasNoOriginal)
		}
		i := slices.IndexFunc(v.Exemplos, func(p ProblemaFragmento) bool { return p.Tipo == ProblemaIDDeOutra })
		if c.estranhos != nil && (i < 0 || !slices.Equal(v.Exemplos[i].IDsEstranhos, c.estranhos)) {
			t.Errorf("%s: exemplos %+v", c.nome, v.Exemplos)
		}
		if c.estranhos == nil && v.FontesOK != 1 {
			t.Errorf("%s: fontes ok %d", c.nome, v.FontesOK)
		}
	}
}

func mapsIguais(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, n := range a {
		if b[k] != n {
			return false
		}
	}
	return true
}

// Spec 091, 2ª rodada: o raio-X lê só os trechos com aquele tarefa_id (a vizinha que cita o ID vira menção), mascara as
// linhas, acusa o mesmo conteúdo normalizado em outra fonte e não vê o outro escritório.
func TestRaioX_SoATarefaMencoesDuplicadoEMascara(t *testing.T) {
	b := novaBase(t)
	daTarefa := "[Tarefa 86adx58y4] Pedir documentos\nLista: Cliente Exemplo\n#### Pedir documentos\n**Status:** complete\nSenha: Segredo@123"
	copia := "[Tarefa 86adx58y4] Pedir documentos\n####  PEDIR documentos\n\n**Status:**\u00a0complete\nSenha: Segredo@123"
	b.gravada(t, b.a, "Drive · espacos/12/006.md", export, trechoDeTeste{"# Lista: Cliente Exemplo", ""},
		trechoDeTeste{daTarefa, "86adx58y4"}, trechoDeTeste{"[Tarefa 86akgu78y] Segunda\nVer a tarefa 86adx58y4 antes.", "86akgu78y"})
	b.gravada(t, b.a, "ClickUp · Cliente Exemplo/export.md", export, trechoDeTeste{copia, "86adx58y4"})
	b.gravada(t, b.b, "Drive · do outro.md", export, trechoDeTeste{daTarefa, "86adx58y4"})
	r, err := b.s.RaioXDaTarefa(t.Context(), b.a.TenantID, "86adx58y4")
	if err != nil {
		t.Fatal(err)
	}
	conferirTrechosDaCopia(t, r)
	conferirMencaoEDuplicados(t, r)
	outro, err := b.s.RaioXDaTarefa(t.Context(), b.b.TenantID, "86adx58y4")
	if err != nil || outro.Fontes != 1 || len(outro.Problemas) != 0 || len(outro.Mencoes) != 0 {
		t.Fatalf("raio-X do outro escritório = %+v %v", outro, err)
	}
}

// conferirTrechosDaCopia: só os dois trechos da tarefa (a cópia do ClickUp vem antes, pelo nome da fonte), com as
// linhas mascaradas e idsCitados como lista vazia.
func conferirTrechosDaCopia(t *testing.T, r RaioXTarefa) {
	t.Helper()
	j, _ := json.Marshal(r)
	if strings.Contains(string(j), "Segredo@123") || !strings.Contains(string(j), `"idsCitados":[]`) {
		t.Fatalf("raio-X com credencial ou idsCitados nulo: %s", j)
	}
	if r.Fontes != 2 || len(r.Trechos) != 2 || r.Trechos[0].Fonte != "ClickUp · Cliente Exemplo/export.md" || r.Trechos[1].Parte != 2 {
		t.Fatalf("trechos = %+v", r.Trechos)
	}
	if f := r.Trechos[1]; f.Titulo != "Pedir documentos" || f.PrimeiraLinha != "#### Pedir documentos" ||
		f.UltimaLinha != "Senha: "+CredencialRemovida {
		t.Fatalf("fragmento = %+v", f)
	}
}

// conferirMencaoEDuplicados: a vizinha que cita o ID é menção, não trecho; o mesmo corpo nas duas fontes acusa
// duplicado em cada uma, apontando a outra.
func conferirMencaoEDuplicados(t *testing.T, r RaioXTarefa) {
	t.Helper()
	if !slices.Equal(r.Mencoes, []MencaoDaTarefa{{Fonte: "Drive · espacos/12/006.md", Parte: 3, Tarefa: "86akgu78y"}}) {
		t.Fatalf("menções = %+v", r.Mencoes)
	}
	if len(r.Problemas) != 2 || r.Problemas[0].Tipo != ProblemaDuplicado || r.Problemas[1].Tipo != ProblemaDuplicado ||
		!slices.Equal(r.Problemas[0].OutrasFontes, []string{"Drive · espacos/12/006.md"}) ||
		!slices.Equal(r.Problemas[1].OutrasFontes, []string{"ClickUp · Cliente Exemplo/export.md"}) {
		t.Fatalf("problemas = %+v", r.Problemas)
	}
}

// O marcador da tarefa seguinte dentro do trecho aparece em idsCitados e como id_de_outra_tarefa; ID sem nada no
// acervo devolve listas vazias.
func TestRaioX_MarcadorDeOutraTarefaEIDSemTrecho(t *testing.T) {
	b := novaBase(t)
	b.gravada(t, b.a, "Drive · espacos/12/006.md", export, exportErrado()...)
	r, err := b.s.RaioXDaTarefa(t.Context(), b.a.TenantID, "86adx58y4")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Trechos) != 1 || !slices.Equal(r.Trechos[0].IDsCitados, []string{"86akgu78y"}) || len(r.Problemas) != 1 ||
		r.Problemas[0].Tipo != ProblemaIDDeOutra || !slices.Equal(r.Problemas[0].IDsEstranhos, []string{"86akgu78y"}) {
		t.Fatalf("raio-X = %+v", r)
	}
	vazio, err := b.s.RaioXDaTarefa(t.Context(), b.a.TenantID, "zz99zz99z")
	if err != nil {
		t.Fatal(err)
	}
	if j, _ := json.Marshal(vazio); !strings.Contains(string(j), `"trechos":[],"mencoes":[],"problemas":[]`) {
		t.Fatalf("ID sem trecho: %s", j)
	}
}

// O mesmo corpo da mesma tarefa em duas fontes é duplicado (com espaço e caixa diferentes); duas tarefas com o mesmo
// corpo não são; o texto sem tarefa repetido entre fontes é; o outro escritório não entra na conta.
func TestDuplicidades_PorChaveNormalizada(t *testing.T) {
	b := novaBase(t)
	b.gravada(t, b.a, "A", "a", trechoDeTeste{"[Tarefa 86adx58y4] T\nCorpo igual da tarefa", "86adx58y4"},
		trechoDeTeste{"[Tarefa x1y2z3w45] Y\nMesmo corpo", "x1y2z3w45"}, trechoDeTeste{"Parágrafo repetido", ""})
	b.gravada(t, b.a, "B", "b", trechoDeTeste{"[Tarefa 86adx58y4] T\nCORPO\u00a0 igual\n\nda tarefa", "86adx58y4"},
		trechoDeTeste{"[Tarefa z9y8x7w65] Z\nMesmo corpo", "z9y8x7w65"})
	b.gravada(t, b.a, "C", "c", trechoDeTeste{"parágrafo  REPETIDO", ""})
	b.gravada(t, b.b, "D", "d", trechoDeTeste{"[Tarefa 86adx58y4] T\nCorpo igual da tarefa", "86adx58y4"})
	d, err := b.s.Duplicidades(t.Context(), b.a.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	quero := []ExemploDuplicidade{{Tarefa: "86adx58y4", Fontes: []string{"A", "B"}, Trechos: 2},
		{Fontes: []string{"A", "C"}, Trechos: 2}}
	if d.TarefasEmVariasFontes != 1 || d.TrechosRepetidos != 4 || len(d.Exemplos) != 2 ||
		d.Exemplos[0].Tarefa != quero[0].Tarefa || !slices.Equal(d.Exemplos[0].Fontes, quero[0].Fontes) ||
		d.Exemplos[1].Tarefa != "" || !slices.Equal(d.Exemplos[1].Fontes, quero[1].Fontes) || d.Exemplos[1].Trechos != 2 {
		t.Fatalf("duplicidades = %+v", d)
	}
	outro, err := b.s.Duplicidades(t.Context(), b.b.TenantID)
	if err != nil || outro.TrechosRepetidos != 0 || outro.TarefasEmVariasFontes != 0 || outro.Exemplos == nil || len(outro.Exemplos) != 0 {
		t.Fatalf("duplicidades do outro escritório = %+v %v", outro, err)
	}
}
