package conhecimento

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
)

// manualDaEquipe tem uma seção por pessoa, cada uma do tamanho de um trecho.
func manualDaEquipe(pessoas int) string {
	var b strings.Builder
	b.WriteString("# Responsabilidades da equipe\n\n")
	for i := range pessoas {
		fmt.Fprintf(&b, "## Pessoa%02d\n\n%s\n\n", i, strings.Repeat(fmt.Sprintf("Cuida da rotina %02d do setor. ", i), 40))
	}
	return b.String()
}

func citadas(ts []Trecho, pessoas int) (n int) {
	var b strings.Builder
	for _, t := range ts {
		b.WriteString(t.Conteudo)
	}
	for i := range pessoas {
		if strings.Contains(b.String(), fmt.Sprintf("Pessoa%02d", i)) && strings.Contains(b.String(), fmt.Sprintf("rotina %02d", i)) {
			n++
		}
	}
	return n
}

const perguntaAmpla = "quais as responsabilidades de cada um da equipe?"

// Pergunta ampla: a busca simples para nos 8 trechos e perde pessoas; com o documento inteiro vêm todas, na ordem.
func TestBuscarComDocumentos_PerguntaAmplaTrazTodasAsSecoes(t *testing.T) {
	b := novaBase(t)
	const pessoas = 14
	b.indexada(t, b.a, "Equipe.md", tipoDocumento, manualDaEquipe(pessoas))
	b.indexada(t, b.b, "Equipe do B.md", tipoDocumento, "Responsabilidades da equipe do outro escritório.")
	antes, err := b.s.Buscar(t.Context(), b.a.TenantID, "", perguntaAmpla, 8, true)
	if err != nil || citadas(antes.Itens, pessoas) == pessoas {
		t.Fatalf("a busca simples já traz todas: %d (%v)", citadas(antes.Itens, pessoas), err)
	}
	r, err := b.s.BuscarComDocumentos(t.Context(), b.a.TenantID, pgtype.UUID{}, perguntaAmpla, 8)
	if err != nil || citadas(r.Itens, pessoas) != pessoas {
		t.Fatalf("pessoas = %d de %d (%v)", citadas(r.Itens, pessoas), pessoas, err)
	}
	ultima := -1
	for _, it := range r.Itens {
		var i int
		if _, err := fmt.Sscanf(it.Conteudo[max(strings.LastIndex(it.Conteudo, "Pessoa"), 0):], "Pessoa%02d", &i); err == nil && i < ultima {
			t.Fatalf("fora da ordem: Pessoa%02d depois de Pessoa%02d", i, ultima)
		} else if err == nil {
			ultima = i
		}
		if it.Fonte != "Equipe.md" {
			t.Fatalf("trecho de outro escritório: %s", it.Fonte)
		}
	}
}

// Documento acima do teto não entra inteiro: ficam só os acertos.
func TestBuscarComDocumentos_DocumentoGrandeNaoEntraInteiro(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "Enorme.md", tipoDocumento, manualDaEquipe(maxTrechosDeDocumento+10))
	r, err := b.s.BuscarComDocumentos(t.Context(), b.a.TenantID, pgtype.UUID{}, perguntaAmpla, 8)
	if err != nil || len(r.Itens) == 0 || len(r.Itens) > 8 {
		t.Fatalf("itens = %d (%v)", len(r.Itens), err)
	}
}

// A ampliação passa pelo mesmo filtro da busca: mesmo pedindo a fonte pelo id, quem não a vê não recebe nada dela.
func TestDocumentosInteiros_MesmoFiltroDaBusca(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	livre := b.indexada(t, b.a, "Livre", tipoDocumento, "Rotina da equipe.")
	restrita := b.indexada(t, b.a, "Restrita", tipoDocumento, "Plano da direção para a equipe.")
	area := b.indexada(t, b.a, "Do financeiro", tipoDocumento, "Rotina do financeiro para a equipe.")
	interna := b.indexada(t, b.a, "Interna", tipoDocumento, "Ata interna da equipe.")
	doB := b.indexada(t, b.b, "Do B", tipoDocumento, "Rotina da equipe do B.")
	if _, err := b.s.MarcarRestrita(ctx, tenant, restrita, true); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.MarcarAreas(ctx, tenant, area, []string{"financeiro"}); err != nil {
		t.Fatal(err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{livre, interna}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(ctx, "UPDATE fontes_conhecimento SET interno = true WHERE id = $1", interna); err != nil {
		t.Fatal(err)
	}
	atendimento, err := b.s.agenteDoPapel(ctx, tenant, agente.PapelAtendimento)
	if err != nil {
		t.Fatal(err)
	}
	r, err := b.s.embedder.Embedar(ctx, []string{perguntaAmpla})
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]struct {
		b    busca
		quer []string
	}{
		"equipe sem área": {busca{areas: []string{}}, []string{"Livre", "Interna"}},
		"financeiro":      {busca{areas: []string{"financeiro"}}, []string{"Livre", "Interna", "Do financeiro"}},
		"direção":         {busca{direcao: true, areas: []string{}}, []string{"Livre", "Interna", "Do financeiro", "Restrita"}},
		"atendimento":     {busca{agente: atendimento, areas: []string{}}, []string{"Livre"}},
	}
	for nome, c := range casos {
		c.b.tenant, c.b.vetor = tenant, vetorTexto(r.Vetores[0])
		docs, err := b.s.documentosInteiros(ctx, &c.b, []pgtype.UUID{livre, restrita, area, interna, doB})
		if err != nil || len(docs) != len(c.quer) {
			t.Errorf("%s: docs = %v (%v), quer %v", nome, docs, err, c.quer)
		}
		for _, f := range c.quer {
			if len(docs[f]) == 0 {
				t.Errorf("%s: faltou %s", nome, f)
			}
		}
	}
	// ponta a ponta: a pergunta que casa com a restrita não a traz para a equipe
	res, err := b.s.BuscarComDocumentos(ctx, tenant, pgtype.UUID{}, "plano da direção para a equipe", 8)
	if err != nil || len(res.Itens) == 0 {
		t.Fatalf("itens = %+v (%v)", res.Itens, err)
	}
	for _, it := range res.Itens {
		if it.Fonte == "Restrita" || it.Fonte == "Do financeiro" || it.Fonte == "Do B" {
			t.Errorf("vazou %s", it.Fonte)
		}
	}
}
