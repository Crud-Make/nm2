package funil

import (
	"strings"
	"testing"
)

// As etapas do pedido são as ativas do escritório, não uma lista fixa (itens 24 e 25).
func TestPedidoParecerUsaEtapasDoEscritorio(t *testing.T) {
	etapas := []Etapa{
		{ID: "1", Chave: "aguardando_documento", Rotulo: "Aguardando documento", Ativa: true},
		{ID: "2", Chave: "diagnostico_proposta", Rotulo: "Diagnóstico e proposta", Ativa: true},
		{ID: "3", Chave: "desligada", Rotulo: "Desligada", Ativa: false},
	}
	texto := pedidoParecer(nil, nil, "", etapas).Mensagens[0].Texto
	for _, quero := range []string{"- aguardando_documento: Aguardando documento", "- diagnostico_proposta: Diagnóstico e proposta"} {
		if !strings.Contains(texto, quero) {
			t.Errorf("pedido sem %q:\n%s", quero, texto)
		}
	}
	if strings.Contains(texto, "desligada") || strings.Contains(instrucaoParecer, "lead_novo") {
		t.Errorf("pedido com etapa desligada ou lista fixa:\n%s", texto)
	}
}

// Sugestão fora das etapas ativas é descartada; dentro, vem com id e rótulo (item 25).
func TestSaidaDescartaEtapaForaDoEscritorio(t *testing.T) {
	etapas := []Etapa{
		{ID: "1", Chave: "aguardando_documento", Rotulo: "Aguardando documento", Ativa: true},
		{ID: "2", Chave: "desligada", Rotulo: "Desligada", Ativa: false},
	}
	casos := map[string]string{"aguardando_documento": "1", "proposta": "", "desligada": ""}
	for chave, id := range casos {
		s := conteudoParecer{EtapaSugerida: &etapaParecer{Chave: chave, Porque: "x"}}.saida(etapas)
		got := ""
		if s.EtapaSugerida != nil {
			got = s.EtapaSugerida.EtapaID
		}
		if got != id {
			t.Errorf("chave %q: etapa %q, quero %q", chave, got, id)
		}
	}
}
