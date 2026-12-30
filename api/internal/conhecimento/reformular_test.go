package conhecimento

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// reformulada busca nos dois caminhos do Caco (acervo e material institucional) com os textos já entregues.
func (b base) reformulada(ctx context.Context, t *testing.T, tenant pgtype.UUID, pergunta string, textos ...string) map[string][]string {
	t.Helper()
	fontes := map[string][]string{}
	for nome, buscar := range map[string]func(context.Context) (Resultado, error){
		"acervo": func(ctx context.Context) (Resultado, error) {
			return b.s.BuscarComDocumentos(ctx, tenant, pgtype.UUID{}, pergunta, 8)
		},
		"institucional": func(ctx context.Context) (Resultado, error) { return b.s.BuscarInstitucional(ctx, tenant, pergunta, 8) },
	} {
		ctx, r := ComReformulacao(ctx, true)
		r.Entregar("", "", textos)
		res, err := buscar(ctx)
		if err != nil {
			t.Fatalf("%s: %v", nome, err)
		}
		fontes[nome] = []string{}
		for _, i := range res.Itens {
			fontes[nome] = append(fontes[nome], i.Fonte)
		}
	}
	return fontes
}

// Spec 104, itens 1, 2 e 5: continuação e sinônimo acham o que a pergunta crua não acha, uma vez só, com um embedding a mais.
func TestReformulacao_AchaOQueACruaNaoAcha(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "CACO-Tabela.md", tipoDocumento, "Os honorários seguem a tabela interna.")
	ctx, tenant := t.Context(), b.a.TenantID
	for nome, fontes := range b.reformulada(ctx, t, tenant, "e o outro?") {
		if len(fontes) != 0 {
			t.Fatalf("%s: a pergunta crua já acha: %v", nome, fontes)
		}
	}
	antes := b.falso.chamadas.Load()
	for nome, fontes := range b.reformulada(ctx, t, tenant, "e o outro?", "quanto é o honorário?", "valor de honorários") {
		if !slices.Equal(fontes, []string{"CACO-Tabela.md"}) {
			t.Errorf("%s: fontes = %v, quero a tabela uma vez", nome, fontes)
		}
	}
	if n := b.falso.chamadas.Load() - antes; n != 4 {
		t.Errorf("embeddings em duas buscas = %d, quero 4 (a crua e um para os dois textos)", n)
	}
	var consultas, comAcerto int
	if err := b.pool.QueryRow(ctx, "SELECT count(*), count(*) FILTER (WHERE acertos = 1) FROM consultas_conhecimento WHERE tenant_id = $1",
		tenant).Scan(&consultas, &comAcerto); err != nil || consultas != 2 || comAcerto != 1 {
		t.Errorf("consultas = %d, com acerto = %d (%v), quero uma por busca do acervo", consultas, comAcerto, err)
	}
}

// Item 6: a reformulação passa pelos filtros de quem pergunta.
func TestReformulacao_MesmosFiltrosDeQuemPergunta(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	const texto = "Os honorários seguem a tabela "
	b.indexada(t, b.a, "CACO-Livre", tipoDocumento, texto+"livre.")
	b.indexada(t, b.b, "CACO-do-B", tipoDocumento, texto+"do B.")
	if _, err := b.s.MarcarRestrita(ctx, tenant, b.indexada(t, b.a, "CACO-Direção", tipoDocumento, texto+"da direção."), true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.MarcarAreas(ctx, tenant, b.indexada(t, b.a, "CACO-Área", tipoDocumento, texto+"da área."), []string{"financeiro"}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		quem string
		ctx  context.Context
		quer []string
	}{
		{"sem área", ComAreas(ctx, nil), []string{"CACO-Livre"}},
		{"da área", ComAreas(ctx, []string{"financeiro"}), []string{"CACO-Livre", "CACO-Área"}},
		{"direção", ComDirecao(ctx), []string{"CACO-Direção", "CACO-Livre", "CACO-Área"}},
	} {
		for nome, fontes := range b.reformulada(c.ctx, t, tenant, "e o outro?", "honorários da direção, da área e do B") {
			if slices.Sort(fontes); !slices.Equal(fontes, c.quer) {
				t.Errorf("%s, %s: fontes = %v, quero %v", c.quem, nome, fontes, c.quer)
			}
		}
	}
}

// falhaNaSegunda responde a pergunta e falha, ou trava até o prazo, nas reformulações.
type falhaNaSegunda struct {
	embedderFalso
	trava bool
}

func (e *falhaNaSegunda) Embedar(ctx context.Context, textos []string) (embedding.Resultado, error) {
	if !strings.Contains(textos[0], "honor") {
		return e.embedderFalso.Embedar(ctx, textos)
	}
	if e.trava {
		<-ctx.Done()
		return embedding.Resultado{}, ctx.Err()
	}
	return embedding.Resultado{}, embedding.ErrIndisponivel
}

// Item 8: reformulação com erro ou lenta deixa a busca da pergunta, dentro do prazo.
func TestReformulacao_FalhaOuDemoraValeAPergunta(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "CACO-Documentos", tipoDocumento, "Traga os documentos pessoais.")
	b.indexada(t, b.a, "CACO-Tabela", tipoDocumento, "Os honorários seguem a tabela.")
	for _, trava := range []bool{false, true} {
		b.s.embedder = &falhaNaSegunda{trava: trava}
		inicio := time.Now()
		for nome, fontes := range b.reformulada(t.Context(), t, b.a.TenantID, "quais documentos?", "honorários") {
			if !slices.Equal(fontes, []string{"CACO-Documentos"}) {
				t.Errorf("trava=%v, %s: fontes = %v", trava, nome, fontes)
			}
		}
		if d := time.Since(inicio); d > 2*prazoReformulacao+2*time.Second {
			t.Errorf("trava=%v: levou %s", trava, d)
		}
	}
}

// Item 4 do desenho: a pergunta com ID segue só pelo filtro exato; a continuação que cita o ID acha a tarefa por ele.
func TestReformulacao_PerguntaComID(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "Tarefas.md", tipoDocumento, "# Revisão\n\n**ID:** 86adx58y4\n\nTexto da tarefa.")
	b.indexada(t, b.a, "Tabela", tipoDocumento, "Os honorários seguem a tabela.")
	antes := b.falso.chamadas.Load()
	f := b.reformulada(t.Context(), t, b.a.TenantID, "o que diz a 86adx58y4?", "honorários")["acervo"]
	if !slices.Equal(f, []string{"Tarefas.md"}) || b.falso.chamadas.Load() != antes {
		t.Errorf("pergunta com ID: fontes = %v, embeddings = %d", f, b.falso.chamadas.Load()-antes)
	}
	if f = b.reformulada(t.Context(), t, b.a.TenantID, "e quem fez?", "quem fez a 86adx58y4?")["acervo"]; !slices.Equal(f, []string{"Tarefas.md"}) {
		t.Errorf("continuação com ID: fontes = %v", f)
	}
}

func TestJuntar_APerguntaNaoPerdeOTopo(t *testing.T) {
	lista := func(nomes string) []Trecho {
		var ts []Trecho
		for n := range strings.FieldsSeq(nomes) {
			ts = append(ts, Trecho{Conteudo: n, Nota: 0.5})
		}
		return ts
	}
	for _, c := range []struct{ pergunta, r1, r2, quer string }{
		{"a b c d", "", "", "a b c d"},
		{"", "x y", "y", "y x"},
		{"a b c d", "x y z w", "", "a x b y"},        // empate: a pergunta antes
		{"a b c d", "x y z w", "x y z w", "x y a b"}, // o que as duas acham sobe, mas a metade da pergunta fica
		{"a b c d", "d x", "", "d a b x"},            // repetido soma e entra uma vez
		{"a b c d", "p q r s", "t u v w", "a p t b"}, // cada texto sozinho não tira a metade
	} {
		var got []string
		for _, i := range juntar(lista(c.pergunta), [][]Trecho{lista(c.r1), lista(c.r2)}, 4) {
			got = append(got, i.Conteudo)
		}
		if strings.Join(got, " ") != c.quer {
			t.Errorf("%q + %q + %q = %v, quero %q", c.pergunta, c.r1, c.r2, got, c.quer)
		}
	}
	if j := juntar([]Trecho{{Conteudo: "a", Nota: 0.1}}, [][]Trecho{{{Conteudo: "a", Nota: 0.9}}}, 4); len(j) != 1 || j[0].Nota != 0.9 {
		t.Errorf("repetido = %+v, quero a maior nota", j)
	}
}

// Lei e jurisprudência são chamadas uma vez: com conversa antes, esperam saber se a pergunta depende dela.
func TestPerguntaCompleta(t *testing.T) {
	if p := PerguntaCompleta(t.Context(), "crua"); p != "crua" {
		t.Errorf("sem reformulação = %q", p)
	}
	semConversa, _ := ComReformulacao(t.Context(), false)
	if p := PerguntaCompleta(semConversa, "crua"); p != "crua" {
		t.Errorf("sem conversa antes = %q", p)
	}
	for completa, quer := range map[string]string{"": "crua", "inteira": "inteira"} {
		ctx, r := ComReformulacao(t.Context(), true)
		go r.Entregar(completa, "", []string{"outra"})
		if p := PerguntaCompleta(ctx, "crua"); p != quer {
			t.Errorf("completa %q = %q", completa, p)
		}
	}
}
