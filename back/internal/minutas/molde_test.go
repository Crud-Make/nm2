package minutas

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// docMoldeCliente é o docMolde com o nome do cliente no primeiro parágrafo: a tarja tem de tirá-lo antes da IA.
var docMoldeCliente = strings.Replace(docMolde, "Fulano de Tal", nomeCliente, 1)

// modeloArquivo grava o arquivo do modelo no disco e as linhas, como o upload faz.
func (e ambiente) modeloArquivo(t *testing.T, mime string, conteudo []byte) pgtype.UUID {
	t.Helper()
	arq := e.uuid(t, `INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, estado, texto, criado_por)
		VALUES ($1, 'modelo', 'modelo.docx', $2, 1, uuidv7()::text, 'pronto', 'texto', $3) RETURNING id`, e.a.tenant, mime, e.a.usuario)
	dir := filepath.Join(e.dir, e.a.tenant.String(), "minutas")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, arq.String()), conteudo, 0o600); err != nil {
		t.Fatal(err)
	}
	return e.uuid(t, `INSERT INTO modelos_peca (tenant_id, nome, arquivo_id) VALUES ($1, 'Inicial', $2) RETURNING id`, e.a.tenant, arq)
}

// pedirCru faz o POST com as opções e devolve o status e o corpo, sem exigir o 202.
func (e ambiente) pedirCru(t *testing.T, chave string, extra map[string]any) (int, string) {
	t.Helper()
	c := map[string]any{"contatoId": e.a.contato.String(), "titulo": "Petição inicial", "instrucao": "Cobrança",
		"documentoIds": []string{}, "chaveIdempotencia": chave}
	for k, v := range extra {
		c[k] = v
	}
	corpo, _ := json.Marshal(c)
	resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", string(corpo))
	return resp.Code, resp.Body.String()
}

func TestAderenciaNoPedido422(t *testing.T) {
	e := novoAmbiente(t)
	docx := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMolde)).String()
	pdf := e.modeloArquivo(t, mimePDF, []byte("%PDF-1.4")).String()
	casos := []struct {
		nome  string
		extra map[string]any
		title string
	}{
		{"pdf no molde", map[string]any{"modeloId": pdf, "aderencia": AderenciaMolde}, "o Molde precisa do modelo em .docx"},
		{"chat com molde", map[string]any{"modeloId": docx, "aderencia": AderenciaMolde, "modo": ModoChat}, "fora do limite"},
		{"analise flexivel", map[string]any{"modeloId": docx, "aderencia": AderenciaFlexivel, "modo": ModoAnalise}, "fora do limite"},
		{"planejada com molde", map[string]any{"modeloId": docx, "aderencia": AderenciaMolde, "planejamento": PlanejamentoPlanejada}, "fora do limite"},
		{"molde sem modelo", map[string]any{"aderencia": AderenciaMolde}, "fora do limite"},
		{"aderencia desconhecida", map[string]any{"aderencia": "solta"}, "fora do limite"},
	}
	for i, c := range casos {
		code, corpo := e.pedirCru(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d0"+string(rune('0'+i)), c.extra)
		if code != http.StatusUnprocessableEntity || !strings.Contains(corpo, c.title) {
			t.Errorf("%s = %d %s", c.nome, code, corpo)
		}
	}
	if m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d09", map[string]any{"modeloId": docx}); m.Aderencia != AderenciaRigoroso {
		t.Errorf("sem aderência = %+v; quero rigoroso", m)
	}
}

func TestFlexivelUsaOModeloSoComoEstilo(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	mod := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMolde)).String()
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d10", map[string]any{"modeloId": mod, "aderencia": AderenciaFlexivel})
	e.gerar(t, m.ID)
	estrutura := e.falso.Pedidos()[1]
	if !strings.Contains(estrutura.Estavel, "só referência de estilo") || strings.Contains(estrutura.Estavel, "siga a estrutura dele") {
		t.Errorf("estrutura do Flexível = %q", estrutura.Estavel)
	}
	if e.ver(t, m.ID).Aderencia != AderenciaFlexivel {
		t.Error("minuta sem a aderência flexivel")
	}
}

const trocasDaIA = `{"trocas":[{"paragrafo":4,"trecho":"01/01/2020","novo":"05/11/2026"},` +
	`{"paragrafo":1,"trecho":"[NOME_0001]","novo":"[NOME_0001] e outro"},{"paragrafo":3,"trecho":"Célula","novo":"Outra"}]}`

func TestMoldeGeraTrocasEExportaODocxDoModelo(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("- [NOME_0001] deve aluguéis"), iateste.Passo{Resposta: ia.Resposta{Texto: trocasDaIA}})
	mod := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMoldeCliente)).String()
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d20", map[string]any{"modeloId": mod, "aderencia": AderenciaMolde})
	e.gerar(t, m.ID)
	pedidos := e.falso.Pedidos()
	if len(pedidos) != 2 || !strings.Contains(pedidos[1].Mensagens[0].Texto, "[3] (não alterar) Célula") {
		t.Fatalf("pedidos = %+v", pedidos)
	}
	for i, p := range pedidos {
		conferirSemDadoPessoal(t, i, p)
	}
	pronta := e.ver(t, m.ID)
	quero := []AlteracaoMolde{{4, "01/01/2020", "05/11/2026", false}, {1, nomeCliente, nomeCliente + " e outro", false}, {3, "Célula", "Outra", true}}
	if pronta.Estado != EstadoPronta || pronta.VersaoAtual != 1 || len(pronta.AlteracoesMolde) != 3 {
		t.Fatalf("pronta = %+v", pronta)
	}
	for i, a := range quero {
		if pronta.AlteracoesMolde[i] != a {
			t.Errorf("alteração %d = %+v, quero %+v", i, pronta.AlteracoesMolde[i], a)
		}
	}
	if c := string(pronta.Conteudo); !strings.Contains(c, "Data: 05/11/2026") || !strings.Contains(c, "[CONFERIR: Célula]") {
		t.Errorf("versão 1 = %s", c)
	}
	esperado := strings.NewReplacer("01/01/2020", "05/11/2026", "<w:t>"+nomeCliente+"</w:t>", "<w:t>"+nomeCliente+" e outro</w:t>").Replace(docMoldeCliente)
	if got := e.baixarDocx(t, m.ID)[parteDocumento]; got != esperado {
		t.Errorf("docx do Molde =\n%s\nquero\n%s", got, esperado)
	}
	corpo := `{"conteudo":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Editado"}]}]},"versaoBase":1}`
	if resp := e.chamar(t, http.MethodPut, "/v1/minutas/"+m.ID+"/conteudo", "sessao-a", corpo); resp.Code != http.StatusOK {
		t.Fatalf("salvar = %d %s", resp.Code, resp.Body)
	}
	if got := e.baixarDocx(t, m.ID)[parteDocumento]; !strings.Contains(got, "Editado") || strings.Contains(got, "fldSimple") {
		t.Errorf("docx depois do editor não saiu pelo caminho de hoje: %s", got)
	}
}

func (e ambiente) baixarDocx(t *testing.T, id string) map[string]string {
	t.Helper()
	resp := e.chamar(t, http.MethodGet, "/v1/minutas/"+id+"/docx", "sessao-a", "")
	if resp.Code != http.StatusOK {
		t.Fatalf("docx = %d %s", resp.Code, resp.Body)
	}
	return partesZip(t, resp.Body.Bytes())
}

func TestMoldeComDocxCorrompidoFalha(t *testing.T) {
	e := novoAmbiente(t)
	mod := e.modeloArquivo(t, mimeDOCX, []byte("PK corrompido")).String()
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8d30", map[string]any{"modeloId": mod, "aderencia": AderenciaMolde})
	e.gerar(t, m.ID)
	falhou := e.ver(t, m.ID)
	if falhou.Estado != EstadoFalhou || !strings.Contains(falhou.MotivoFalha, "O modelo .docx não abre") {
		t.Errorf("minuta = %+v", falhou)
	}
	if len(e.falso.Pedidos()) != 0 {
		t.Error("chamou a IA com o .docx que não abre")
	}
}
