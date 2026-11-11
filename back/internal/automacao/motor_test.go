package automacao

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

func TestResultadoDe(t *testing.T) {
	s, p, f := AcaoExecutada{Status: acao.Sucesso}, AcaoExecutada{Status: acao.Pulada}, AcaoExecutada{Status: acao.Falhou}
	casos := []struct {
		acoes []AcaoExecutada
		quero string
	}{
		{[]AcaoExecutada{s, s}, acao.Sucesso}, {[]AcaoExecutada{s, p}, resultadoParcial}, {[]AcaoExecutada{s, f}, resultadoParcial},
		{[]AcaoExecutada{p, f}, acao.Falhou}, {[]AcaoExecutada{p, p}, acao.Pulada},
	}
	for _, c := range casos {
		if got := resultadoDe(c.acoes); got != c.quero {
			t.Errorf("%v = %s, quero %s", c.acoes, got, c.quero)
		}
	}
}

func TestCondicoes(t *testing.T) {
	al := alvo{Canal: "whatsapp", Origem: "Site", Etiquetas: []string{"VIP"}, Texto: "Quero um ORÇAMENTO"}
	casos := map[Condicao]bool{
		{"canal", "e", "WhatsApp"}: true, {"canal", "nao_e", "instagram"}: true, {"origem", "contem", "sit"}: true,
		{"texto_mensagem", "contem", "orçamento"}: true, {"etiquetas", "e", "VIP"}: true, {"etiquetas", "e", "vip"}: false,
		{"etiquetas", "nao_e", "Novo"}: true, {"etiquetas", "contem", "vi"}: true,
	}
	for c, quero := range casos {
		if got := casa(c, al); got != quero {
			t.Errorf("%+v = %v, quero %v", c, got, quero)
		}
	}
}

func TestHorarioDeEnvio(t *testing.T) {
	m, err := novo(nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	noite := mustParse(t, "2026-10-25T23:30:00-03:00")
	if m.dentroDoHorario(noite) || !m.proximaAbertura(noite).Equal(mustParse(t, "2026-10-26T08:00:00-03:00")) {
		t.Errorf("23h30: próxima abertura = %v", m.proximaAbertura(noite))
	}
	cedo := mustParse(t, "2026-10-25T07:59:00-03:00")
	if m.dentroDoHorario(cedo) || !m.proximaAbertura(cedo).Equal(mustParse(t, "2026-10-25T08:00:00-03:00")) {
		t.Errorf("7h59: próxima abertura = %v", m.proximaAbertura(cedo))
	}
	if !m.dentroDoHorario(mustParse(t, "2026-10-25T19:59:00-03:00")) || m.dentroDoHorario(mustParse(t, "2026-10-25T20:00:00-03:00")) {
		t.Error("janela é das 8h às 20h")
	}
}

// TestGatilhosDoContratoTemMotor reprova gatilho oferecido sem quem o emita (item 3): o enum do contrato é a lista
// do pacote gatilho, e cada gatilho de evento é emitido por algum módulo; sem_resposta é a varredura deste.
func TestGatilhosDoContratoTemMotor(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Enum []string `yaml:"enum"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	corpo, err := os.ReadFile("../../../contrato/openapi.yaml")
	if err == nil {
		err = yaml.Unmarshal(corpo, &doc)
	}
	if err != nil {
		t.Fatal(err)
	}
	contrato := doc.Components.Schemas["GatilhoAutomacao"].Enum
	if len(contrato) != len(gatilho.Todos) {
		t.Fatalf("contrato %v, motor %v", contrato, gatilho.Todos)
	}
	nomes := map[gatilho.Gatilho]string{
		gatilho.LeadRecebido: "LeadRecebido", gatilho.MensagemRecebida: "MensagemRecebida",
		gatilho.ReuniaoMarcada: "ReuniaoMarcada", gatilho.ReuniaoDesmarcada: "ReuniaoDesmarcada",
		gatilho.TarefaCriada: "TarefaCriada", gatilho.TarefaStatusMudou: "TarefaStatusMudou",
		gatilho.TarefaAtualizada: "TarefaAtualizada", gatilho.TarefaAtribuida: "TarefaAtribuida",
		gatilho.TarefaComentada: "TarefaComentada", gatilho.TarefaDesbloqueada: "TarefaDesbloqueada",
		gatilho.TarefaMovida: "TarefaMovida", gatilho.TarefaConcluida: "TarefaConcluida",
	}
	codigo := codigoDosEmissores(t)
	for _, g := range contrato {
		if !gatilho.Valido(g) {
			t.Errorf("gatilho %s do contrato sem motor", g)
		}
		if nome, ok := nomes[gatilho.Gatilho(g)]; ok && !strings.Contains(codigo, "gatilho."+nome) {
			t.Errorf("gatilho %s sem emissor fora do módulo automacao", g)
		}
	}
	if !slices.Contains(contrato, string(gatilho.SemResposta)) {
		t.Error("sem_resposta saiu do contrato")
	}
}

func codigoDosEmissores(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	raiz := os.DirFS("..")
	err := fs.WalkDir(raiz, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.HasPrefix(p, "automacao/") {
			return err
		}
		c, err := fs.ReadFile(raiz, p)
		b.Write(c)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func mustParse(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
