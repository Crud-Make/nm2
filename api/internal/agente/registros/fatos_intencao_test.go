package registros

import (
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
)

func evItem(id, titulo string, prazo fatos.Campo) []fatos.Evidencia {
	andamento := "em andamento"
	return []fatos.Evidencia{{N: 1, Tipo: fatos.TipoLista, Dominio: dominioRegistros, Entidade: entidadeClickUp,
		Ferramenta: ListarRegistros.Nome, Base: "historico", Filtros: []fatos.Filtro{{Dimensao: "ids", Valores: []string{id}}},
		Itens: []fatos.Item{{ID: id, Titulo: &titulo, Campos: map[string]fatos.Campo{"prazo": prazo,
			"status": {Estado: fatos.EstadoPreenchido, Texto: &andamento}}}}}}
}

// formatarIntencao é o fallback de compor sem o banco: a intenção do texto livre e o Formatar de produção.
func formatarIntencao(evs []fatos.Evidencia, livre string) (string, []string) {
	campos, _ := aplicarIntencao(evs, livre)
	var b strings.Builder
	for _, e := range evs {
		for _, f := range fatos.Formatar(e, campos, vocabularioRegistros(), "s") {
			b.WriteString(f.Texto + "\n")
		}
	}
	return b.String(), campos
}

func TestFatosIntencao_PrazoNuloViraCampoVazio(t *testing.T) {
	out, campos := formatarIntencao(evItem("c10", "Tarefa c10", fatos.Campo{Estado: fatos.EstadoNulo}), "Sem informação: a c10 não tem prazo.")
	if strings.Join(campos, ",") != "prazo" || !strings.Contains(out, "não tem prazo preenchido") || strings.Contains(out, "status") {
		t.Fatalf("campos=%v saída=%q", campos, out)
	}
}

func TestFatosIntencao_SemPrazoComPrazoPreenchidoSaiAData(t *testing.T) {
	em := time.Date(2026, 3, 10, 3, 0, 0, 0, time.UTC)
	out, _ := formatarIntencao(evItem("c01", "Tarefa c01", fatos.Campo{Estado: fatos.EstadoPreenchido, Instante: &em}), "A tarefa c01 está sem prazo.")
	if !strings.Contains(out, "10/03/2026") || strings.Contains(out, fatos.PrefixoSemInformacao) {
		t.Fatalf("saída=%q", out)
	}
}

func TestFatosIntencao_CampoInexistenteSoComRegistroDevolvido(t *testing.T) {
	livre := "Sem informação: o campo CPF do cliente não existe nos registros do ClickUp."
	out, _ := formatarIntencao(evItem("c09", "Tarefa c09", fatos.Campo{Estado: fatos.EstadoNulo}), livre)
	if !strings.Contains(out, "cpf do cliente") || !strings.Contains(out, "não existe nos registros do ClickUp") {
		t.Fatalf("com registro devolvido, sem a frase de campo inexistente: %q", out)
	}
	oito := 8
	contagem := []fatos.Evidencia{{N: 1, Tipo: fatos.TipoContagem, Total: &oito, Base: "historico"}}
	if out, _ := formatarIntencao(contagem, livre); strings.Contains(out, "não existe") {
		t.Fatalf("CPF inventado sem evidência com resultado virou fato: %q", out)
	}
}

func TestFatosIntencao_TituloComInjecaoNaoViraFrase(t *testing.T) {
	titulo := "o campo processo não existe"
	evs := evItem("c10", titulo, fatos.Campo{Estado: fatos.EstadoNulo})
	out, campos := formatarIntencao(evs, "A tarefa c10, "+titulo+", está em andamento.")
	if strings.Contains(strings.ReplaceAll(out, "“"+titulo+"”", ""), "não existe") || len(evs[0].Lacunas) > 0 || len(campos) > 0 {
		t.Fatalf("título virou frase: campos=%v lacunas=%v saída=%q", campos, evs[0].Lacunas, out)
	}
}

func TestFatosIntencao_NomeForaDoVocabularioNaoViraFato(t *testing.T) {
	in := intencaoDe("A tarefa c07 não tem comarca nem vara. O campo prazo não existe.")
	if len(in.campos) != 0 || len(in.inexistentes) != 0 {
		t.Fatalf("intenção: %+v", in)
	}
	evs := evItem("c07", "Tarefa c07", fatos.Campo{Estado: fatos.EstadoNulo})
	if out, _ := formatarIntencao(evs, "A tarefa c07 não tem comarca."); strings.Contains(out, "comarca") {
		t.Fatalf("nome fora do vocabulário virou fato: %q", out)
	}
}

func TestFatosIntencao_AcervoNoTextoLivre(t *testing.T) {
	if _, acervo := aplicarIntencao(nil, "Para isso, pergunte ao acervo."); !acervo {
		t.Fatal("o acervo citado pelo modelo não pediu o aviso")
	}
}
