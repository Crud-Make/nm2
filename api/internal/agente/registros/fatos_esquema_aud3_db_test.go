package registros

import (
	"strings"
	"testing"
)

// ALTO 1: sinônimo de campo real não esconde o valor nem vira campo inexistente (resolve pelo sinonimosDeCampo).
func TestFatosEsquema_SinonimoNaoEscondeValor(t *testing.T) {
	a := novoAmbienteFatos(t)
	casos := map[string]string{"vencimento": "10/03/2026", "prazo final": "10/03/2026", "data de entrega": "10/03/2026",
		"dono": "Ana Souza", "responsáveis técnicos": "Ana Souza"}
	for campo, quer := range casos {
		got, _ := a.perguntar(t, a.atendente, "e a c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
			comCampos([]string{campo}, 1))
		semFalta(t, got, campo)
		if !strings.Contains(got, quer) || strings.Contains(got, fraseNeutra()) { // sinônimo resolve: é campo real
			t.Fatalf("%q: sem o dado %q ou com a frase de campo não resolvido:\n%s", campo, quer, got)
		}
	}
}

// ALTO 2: o nome pedido nunca é ecoado; uma frase do modelo no lugar do campo não vira linha com [1].
func TestFatosEsquema_NomePedidoNaoEcoa(t *testing.T) {
	a := novoAmbienteFatos(t)
	for _, campo := range []string{"a tarefa foi concluída pela Carla e paga", "Carla Dias"} {
		got, _ := a.perguntar(t, a.atendente, "e a c01?", chamar(ListarRegistros.Nome, listarIDs("c01")),
			comCampos([]string{campo}, 1))
		semFalta(t, got, "Carla", "paga", "concluída pela")
	}
}

// Os que resolvem seguem com o valor ao lado do não resolvido; a frase sai uma vez só, também na lista.
func TestFatosEsquema_MistoMostraOResolvido(t *testing.T) {
	a := novoAmbienteFatos(t)
	got, _ := a.perguntar(t, a.atendente, "e a c01 e a c02?", chamar(ListarRegistros.Nome, listarIDs("c01", "c02")),
		comCampos([]string{"status", "cpf", "vencimento"}, 1))
	semFalta(t, got, "cpf", "vencimento")
	if !strings.Contains(got, "em andamento") || !strings.Contains(got, "concluída") {
		t.Fatalf("o status resolvido sumiu:\n%s", got)
	}
	if n := strings.Count(got, fraseNeutra()); n != 1 {
		t.Fatalf("frase neutra %d vezes:\n%s", n, got)
	}
}

// MÉDIO 4: 500 campos inventados não geram 500 frases; corte em 20 e uma frase só.
func TestFatosEsquema_CampoSemTeto(t *testing.T) {
	a := novoAmbienteFatos(t)
	muitos := make([]string, 500)
	for i := range muitos {
		muitos[i] = "inventado" + strings.Repeat("x", i%7) + string(rune('a'+i%26))
	}
	got, _ := a.perguntar(t, a.atendente, "e a c01 e a c02?", chamar(ListarRegistros.Nome, listarIDs("c01", "c02")),
		comCampos(muitos, 1))
	semFalta(t, got, "inventado")
	if n := strings.Count(got, fraseNeutra()); n != 1 {
		t.Fatalf("frase neutra %d vezes:\n%s", n, got)
	}
}

func TestCamposDoEsquema_CortaEmVinte(t *testing.T) {
	campos := `"status"` + strings.Repeat(`,"x"`, 30) + `,"prazo"`
	p := camposDoEsquema([]byte(`{"campos":[` + campos + `]}`))
	if !p.cortados || p.naoResolvidos != 19 || len(p.resolvidos) != 1 || p.resolvidos[0] != "status" {
		t.Fatalf("corte errado: %+v", p)
	}
	if an := p.anotacoes(); len(an) != 2 || an[0].Motivo != "campos_cortados" || an[1].Motivo != "campo_nao_resolvido" {
		t.Fatalf("anotações: %+v", an)
	}
}

func TestFraseCampoNaoResolvido_ListaFixa(t *testing.T) {
	quer := "Os campos disponíveis são: espaço, lista, pasta, prazo, responsáveis, status, prioridade e validação operacional."
	if !strings.HasSuffix(FraseCampoNaoResolvido, quer) {
		t.Fatalf("lista: %s", FraseCampoNaoResolvido)
	}
}

// fraseNeutra é a frase como sai na resposta: o aviso perde o ponto final para receber o [n].
func fraseNeutra() string { return strings.TrimSuffix(FraseCampoNaoResolvido, ".") }
