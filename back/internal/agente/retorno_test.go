package agente

import (
	"errors"
	"testing"
	"time"
)

// Spec 028, cenário 4: promessa de retorno sem retorno agendado é vetada; com retorno, passa.
func TestPromessaSemRetorno(t *testing.T) {
	casos := map[string]struct {
		texto      string
		temRetorno bool
		vetado     bool
	}{
		"promete sem agendar":    {"Combinado! Te chamo na segunda para ver isso.", false, true},
		"entro em contato":       {"Assim que tiver novidade, entro em contato.", false, true},
		"promete com retorno":    {"Combinado! Te chamo na segunda para ver isso.", true, false},
		"sem promessa":           {"O escritório abre às 9h.", false, false},
		"retorno sem prometer":   {"O retorno do processo depende do juiz.", false, false},
		"chamo outra pessoa":     {"Vou chamar a doutora para ver seu caso.", false, false},
		"acento e maiúscula":     {"VOLTO A FALAR com você amanhã.", false, true},
		"te chamo sem pontuação": {"te chamo", false, true},
		"te aviso é informar":    {"Te aviso que o escritório fecha às 18h.", false, false},
	}
	for nome, c := range casos {
		v := promessaSemRetorno(Rascunho{Texto: c.texto, TemRetorno: c.temRetorno})
		if (v != nil) != c.vetado {
			t.Errorf("%s: veto = %v, quero vetado=%v", nome, v, c.vetado)
		}
		if v != nil && v.Codigo != VetoRetorno {
			t.Errorf("%s: código = %s", nome, v.Codigo)
		}
	}
}

// Cenário 6: das 8 h às 20 h de São Paulo; fora, espera a próxima abertura.
func TestEsperaDaAbertura(t *testing.T) {
	sp := fusoDoMes
	casos := map[string]struct {
		agora time.Time
		quero time.Duration
	}{
		"dentro":        {time.Date(2026, 11, 2, 10, 0, 0, 0, sp), 0},
		"às 8 em ponto": {time.Date(2026, 11, 2, 8, 0, 0, 0, sp), 0},
		"de madrugada":  {time.Date(2026, 11, 2, 6, 30, 0, 0, sp), 90 * time.Minute},
		"às 20":         {time.Date(2026, 11, 2, 20, 0, 0, 0, sp), 12 * time.Hour},
		"de noite":      {time.Date(2026, 11, 2, 23, 0, 0, 0, sp), 9 * time.Hour},
	}
	for nome, c := range casos {
		if got := esperaDaAbertura(c.agora); got != c.quero {
			t.Errorf("%s: espera = %s, quero %s", nome, got, c.quero)
		}
	}
}

// Cenário 2: passado, menos de 5 min e mais de 180 dias são recusados ensinando a faixa.
func TestNovoRetorno_Faixa(t *testing.T) {
	agora := time.Date(2026, 10, 29, 13, 0, 0, 0, time.UTC)
	casos := map[string]struct {
		quando time.Time
		fora   bool
	}{
		"passado":   {agora.Add(-time.Minute), true},
		"em 4 min":  {agora.Add(4 * time.Minute), true},
		"em 5 min":  {agora.Add(5 * time.Minute), false},
		"180 dias":  {agora.Add(180 * 24 * time.Hour), false},
		"181 dias":  {agora.Add(181 * 24 * time.Hour), true},
		"amanhã 9h": {agora.Add(23 * time.Hour), false},
	}
	for nome, c := range casos {
		err := NovoRetorno{Motivo: "m", Prometido: "p", ParaQuando: c.quando}.validar(agora)
		var fora *ForaDaFaixaError
		if errors.As(err, &fora) != c.fora || (!c.fora && err != nil) {
			t.Errorf("%s: erro = %v", nome, err)
		}
	}
	err := NovoRetorno{Prometido: "p", ParaQuando: agora.Add(time.Hour)}.validar(agora)
	var campo *ErroCampo
	if !errors.As(err, &campo) || campo.Campo != "motivo" {
		t.Errorf("sem motivo: %v", err)
	}
}

func TestHa(t *testing.T) {
	casos := map[time.Duration]string{
		5 * 24 * time.Hour: "5 dias", 30 * time.Hour: "1 dia", 3 * time.Hour: "3 horas",
		90 * time.Minute: "1 hora", 20 * time.Minute: "20 minutos",
	}
	for d, quero := range casos {
		if got := ha(d); got != quero {
			t.Errorf("ha(%s) = %q, quero %q", d, got, quero)
		}
	}
}

func TestPromessaSemRetorno_ConsultaAbertaLibera(t *testing.T) {
	r := Rascunho{Texto: "Vou confirmar com a equipe e te retorno.", TemConsulta: true, ConsultaEsperandoEquipe: true}
	if v := promessaSemRetorno(r); v != nil {
		t.Errorf("com consulta aberta, voltar com a resposta é a promessa da 021: veto = %v", v)
	}
}
