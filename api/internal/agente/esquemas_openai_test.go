package agente_test

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/atendimento"
	"github.com/Crud-Make/nm2/api/internal/agente/comercial"
	"github.com/Crud-Make/nm2/api/internal/agente/controladoria"
	"github.com/Crud-Make/nm2/api/internal/agente/coordenador"
	"github.com/Crud-Make/nm2/api/internal/agente/email"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/agente/financas"
	"github.com/Crud-Make/nm2/api/internal/agente/jurisprudencia"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	"github.com/Crud-Make/nm2/api/internal/agente/registros"
	"github.com/Crud-Make/nm2/api/internal/agente/reunioes"
	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	"github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// asDoModelo são as ferramentas de todos os agentes que falam pelo pacote ia: atendimento, equipe (o Caco) e rodada.
var asDoModelo = slices.Concat(agente.FerramentasConhecidas, caco.Ferramentas,
	analise.Ferramentas, atendimento.Ferramentas, comercial.Ferramentas, financas.Ferramentas, reunioes.Ferramentas,
	jurisprudencia.Ferramentas, leis.Ferramentas, tarefas.FerramentasDaConversa, tarefas.FerramentasDeProposta, registros.Ferramentas(sessao.Admin),
	processos.FerramentasDaEquipe, processos.FerramentasDeCalculo,
	[]ia.Ferramenta{analise.VerOperacao, processos.RedigirDocumento, processos.VerDadosDoRelatorio, processos.ProporRelatorio, ensino.ProporAjuste, ensino.ProporConhecimento, equipe.Lembrar, email.ListarEmails, email.LerEmail,
		fatos.FerramentaResponder, coordenador.Ferramenta([]coordenador.Area{{Nome: "leis"}}),
		coordenador.FerramentaDeAcao([]coordenador.Area{{Nome: "tarefas"}}),
		acervo.ConsultarAcervo, acervo.EstadoDrive, acervo.BuscarArquivosDrive, acervo.ImportarPastaDrive,
		acervo.ListarPastaDrive, acervo.LerDocumento, acervo.AuditarPastaDrive, acervo.AuditarAcervo,
		acervo.ValidarFragmentos, acervo.VerTarefaClickUp, acervo.VerHistoricoDoCliente,
		controladoria.BuscarPasta, controladoria.CriarPasta, controladoria.GuardarDocumentoNaPasta,
		controladoria.RegistrarPendencia, controladoria.ConsultarProcessoDatajud, controladoria.AtualizarCadastroCliente,
		controladoria.AtualizarProcesso, controladoria.BuscarAcervoParaPasta, controladoria.VincularAcervoAPasta})

// Spec 101, cenário 12: um esquema recusado derruba o pedido inteiro, então o agente todo para.
func TestFerramentas_EsquemaAceitoPelaOpenAI(t *testing.T) {
	for _, f := range asDoModelo {
		conferirEsquema(t, f.Nome, f.Esquema)
	}
	if n := ferramentasNoCodigo(t); n != len(asDoModelo) {
		t.Errorf("api/internal declara %d ferramentas e este teste confere %d: ponha a que falta em asDoModelo", n, len(asDoModelo))
	}
	for _, f := range daVoz(t) {
		esquema, err := json.Marshal(f.Parametros)
		if err != nil {
			t.Fatal(err)
		}
		conferirEsquema(t, "voz/"+f.Nome, esquema)
	}
}

// daVoz abre a sessão de voz como gestor, com as leituras e as ações ligadas, e devolve o que ela declara à OpenAI.
func daVoz(t *testing.T) (declaradas []fala.FerramentaAoVivo) {
	t.Helper()
	v := caco.VozAoVivo{
		Estourado: func(context.Context, pgtype.UUID) bool { return false },
		Nomes:     func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil },
		Conversa:  func(context.Context, sessao.Identidade) (string, error) { return "c", nil },
		Memorias:  func(context.Context, caco.Alvo, string) ([]string, error) { return nil, nil },
		Leituras: []caco.Leitura{{Papel: sessao.Atendente, Ferramentas: processos.FerramentasDeLeitura},
			{Papel: sessao.Gestor, Ferramentas: acervo.FerramentasDeLeitura}},
		Acoes: map[string]caco.AcaoDeVoz{"criar_prazo": {Papel: sessao.Atendente}},
		Chave: func(_ context.Context, _ string, fs []fala.FerramentaAoVivo) (fala.ChaveAoVivo, error) {
			declaradas = fs
			return fala.ChaveAoVivo{}, nil
		},
	}
	if _, err := v.AbrirSessao(t.Context(), sessao.Identidade{Papel: sessao.Gestor}); err != nil {
		t.Fatal(err)
	}
	if quero := len(caco.FerramentasAoVivo) + len(processos.FerramentasDeLeitura) + len(acervo.FerramentasDeLeitura) + 2; len(declaradas) != quero {
		t.Fatalf("a voz declarou %d ferramentas, quero %d com propor_acao e confirmar_acao", len(declaradas), quero)
	}
	return declaradas
}

var nomeAceito = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func conferirEsquema(t *testing.T, nome string, esquema json.RawMessage) {
	t.Helper()
	if !nomeAceito.MatchString(strings.TrimPrefix(nome, "voz/")) {
		t.Errorf("%s: nome fora de %s", nome, nomeAceito)
	}
	var raiz map[string]any
	if err := json.Unmarshal(esquema, &raiz); err != nil {
		t.Errorf("%s: esquema não é um objeto JSON: %v", nome, err)
		return
	}
	if _, tem := raiz["properties"].(map[string]any); raiz["type"] != "object" || !tem {
		t.Errorf("%s: a raiz precisa ser type object com properties", nome)
	}
	for _, proibida := range []string{"oneOf", "anyOf", "allOf", "enum", "not"} {
		if _, tem := raiz[proibida]; tem {
			t.Errorf("%s: %s na raiz", nome, proibida)
		}
	}
	conferirListas(t, nome, raiz)
}

// conferirListas desce em todo nível: type array (sozinho ou numa lista de tipos) sem items é recusado.
func conferirListas(t *testing.T, onde string, no any) {
	t.Helper()
	switch v := no.(type) {
	case map[string]any:
		tipos, _ := v["type"].([]any)
		if _, tem := v["items"]; !tem && (v["type"] == "array" || slices.Contains(tipos, any("array"))) {
			t.Errorf("%s: lista sem items", onde)
		}
		for chave, filho := range v {
			conferirListas(t, onde+"."+chave, filho)
		}
	case []any:
		for _, filho := range v {
			conferirListas(t, onde, filho)
		}
	}
}

// ferramentasNoCodigo conta os esquemas escritos em api/internal fora dos testes, para uma ferramenta nova não ficar de
// fora daqui: cada ia.Ferramenta tem um "Esquema:", e novaFerramenta (controladoria) escreve um só para as que cria.
func ferramentasNoCodigo(t *testing.T) (n int) {
	t.Helper()
	err := filepath.WalkDir("..", func(caminho string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(caminho, ".go") || strings.HasSuffix(caminho, "_test.go") ||
			strings.Contains(caminho, "plataforma/ia/") {
			return err
		}
		codigo, err := os.ReadFile(caminho) //nolint:gosec // caminho do próprio repositório
		n += strings.Count(string(codigo), "Esquema:") + strings.Count(string(codigo), "= novaFerramenta(") -
			strings.Count(string(codigo), "func novaFerramenta(")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return n
}
