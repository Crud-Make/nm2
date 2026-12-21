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

// Auditoria, Alto 1: a frase do modelo de que um campo não existe não cria lacuna nem estado; só liga o acervo.
func TestFatosIntencao_TextoDoModeloNaoCriaLacuna(t *testing.T) {
	for _, livre := range []string{"O campo honorários não existe nesta tarefa.", "Sem informação: o campo CPF do cliente não existe nos registros do ClickUp."} {
		evs := evItem("c09", "Tarefa c09", fatos.Campo{Estado: fatos.EstadoNulo})
		campos, acervo := aplicarIntencao(evs, livre)
		out, _ := formatarIntencao(evs, livre)
		if len(evs[0].Lacunas) > 0 || len(evs[0].Itens[0].Campos) != 2 || len(campos) > 0 || !acervo || strings.Contains(out, "não existe") {
			t.Fatalf("%q: lacunas=%v campos=%v pedidos=%v acervo=%v saída=%q", livre, evs[0].Lacunas, evs[0].Itens[0].Campos, campos, acervo, out)
		}
	}
}

// Positivo: o campo que o próprio módulo declarou inexistente na evidência sai com a frase de campo inexistente.
func TestFatosIntencao_LacunaDoModuloSaiComAFrase(t *testing.T) {
	evs := evItem("c09", "Tarefa c09", fatos.Campo{Estado: fatos.EstadoNulo})
	evs[0].Itens[0].Campos["etiquetas"] = fatos.Campo{Estado: fatos.EstadoInexistente}
	evs[0].Lacunas = []fatos.Lacuna{{Classe: fatos.LacunaCampoInexistente, Campo: "etiquetas", ID: "c09"}}
	if out, _ := formatarIntencao(evs, "A c09 não tem etiquetas."); !strings.Contains(out, "não existe") {
		t.Fatalf("lacuna do módulo sem a frase: %q", out)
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
