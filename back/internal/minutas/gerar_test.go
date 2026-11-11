package minutas

import (
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

const respostaComMarcadores = "# Petição inicial\n\n**[NOME_0001]**, CPF [CPF_0001], vem propor ação de cobrança.\n\n" +
	"- pagamento dos aluguéis\n- [CONFERIR: multa contratual]"

// etapasAte é o roteiro das três chamadas da geração: fatos, estrutura e a redação dada.
func etapasAte(redacao ia.Resposta) []iateste.Passo {
	fatos, estrutura := iateste.Texto("- [NOME_0001] deve aluguéis"), iateste.Texto("# DOS FATOS\n# DOS PEDIDOS")
	fatos.Resposta.Uso = ia.Uso{Entrada: 1000, Saida: 100, CustoCentavos: 0.25}
	estrutura.Resposta.Uso = ia.Uso{Entrada: 500, Saida: 50, CustoCentavos: 0.25}
	return []iateste.Passo{fatos, estrutura, {Resposta: redacao}}
}

func redacao(texto string) []iateste.Passo { return etapasAte(ia.Resposta{Texto: texto}) }

func TestGerarEmTresEtapasAnonimizaEDevolve(t *testing.T) {
	e := novoAmbiente(t, etapasAte(ia.Resposta{Texto: respostaComMarcadores, Uso: ia.Uso{Entrada: 1200, Saida: 300, CustoCentavos: 0.5}})...)
	doc := e.documento(t, e.a, "pronto", "Contrato assinado por "+nomeCliente+", CPF "+cpfCliente+", tel (11) 98765-4321.")
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01", doc)
	if m.Estado != EstadoGerando || m.ContatoNome != nomeCliente {
		t.Fatalf("pedido = %+v", m)
	}
	e.gerar(t, m.ID)

	conferirEtapas(t, e.falso.Pedidos())
	pronta := e.ver(t, m.ID)
	if pronta.Estado != EstadoPronta || pronta.VersaoAtual != 1 || pronta.TokensEntrada != 2700 || pronta.TokensSaida != 450 || pronta.CustoCentavos != 1 {
		t.Fatalf("pronta = %+v; quero tokens e custo das três somados", pronta)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = $1 AND etapa IS NULL AND estilo = 'neutro'", pronta.ID); n != 1 {
		t.Error("pronta com etapa ou sem estilo neutro")
	}
	conferirConteudo(t, string(pronta.Conteudo))

	e.gerar(t, m.ID) // job repetido: não chama a IA nem regrava
	if len(e.falso.Pedidos()) != 3 || e.contar(t, "SELECT count(*) FROM versoes_minuta WHERE minuta_id = $1", pronta.ID) != 1 {
		t.Error("job repetido regravou")
	}
}

// conferirEtapas: três chamadas, cada uma recebe o resultado da anterior, e a redação leva a regra da citação.
func conferirEtapas(t *testing.T, pedidos []ia.Pedido) {
	t.Helper()
	if len(pedidos) != 3 {
		t.Fatalf("chamadas à IA = %d, quero 3 (fatos, estrutura, redação)", len(pedidos))
	}
	for i, p := range pedidos {
		conferirSemDadoPessoal(t, i, p)
	}
	if !strings.Contains(pedidos[0].Mensagens[0].Texto, "aluguel atrasado") || !strings.Contains(pedidos[0].Mensagens[0].Texto, "Contrato assinado") {
		t.Errorf("fatos sem resumo ou documento: %s", pedidos[0].Mensagens[0].Texto)
	}
	if !strings.Contains(pedidos[1].Mensagens[0].Texto, "deve aluguéis") || !strings.Contains(pedidos[2].Mensagens[0].Texto, "# DOS PEDIDOS") {
		t.Error("a etapa seguinte não recebeu o resultado da anterior")
	}
	if !strings.Contains(pedidos[2].Estavel, "[CONFERIR: tema]") || !strings.Contains(pedidos[2].Estavel, "SOMENTE se o texto exato vier do contexto") {
		t.Errorf("redação sem a regra da citação: %s", pedidos[2].Estavel)
	}
}

// conferirConteudo: os marcadores voltaram ao dado real e o Markdown virou TipTap.
func conferirConteudo(t *testing.T, conteudo string) {
	t.Helper()
	if !strings.Contains(conteudo, nomeCliente) || !strings.Contains(conteudo, cpfCliente) || strings.Contains(conteudo, "[NOME_") {
		t.Errorf("marcadores não voltaram: %s", conteudo)
	}
	if !strings.Contains(conteudo, `"heading"`) || !strings.Contains(conteudo, `"bulletList"`) || !strings.Contains(conteudo, `"bold"`) {
		t.Errorf("documento sem título, lista ou negrito: %s", conteudo)
	}

}

// conferirSemDadoPessoal: nenhum dado pessoal real do cliente chega ao provedor, em nenhuma etapa.
func conferirSemDadoPessoal(t *testing.T, i int, p ia.Pedido) {
	t.Helper()
	enviado := p.Estavel + p.Volatil + p.Mensagens[0].Texto
	for _, real := range []string{nomeCliente, cpfCliente, emailCli, foneCliente, "98765-4321"} {
		if strings.Contains(enviado, real) {
			t.Errorf("etapa %d: %q chegou ao provedor de IA", i+1, real)
		}
	}
}

func TestFalhasDaIA(t *testing.T) {
	chaves := []string{"0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c11", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c12"}
	for i, err := range []error{ia.ErrChaveRecusada, ia.ErrIndisponivel, ia.ErrRecusado} {
		t.Run(err.Error(), func(t *testing.T) {
			e := novoAmbiente(t, iateste.Falha(err))
			m := e.pedir(t, chaves[i])
			e.gerar(t, m.ID)
			f := e.ver(t, m.ID)
			if f.Estado != EstadoFalhou || !strings.Contains(f.MotivoFalha, "etapa: extração dos fatos") {
				t.Fatalf("falhou = %+v", f)
			}
			if n := e.contar(t, "SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'minuta_falhou' AND ref_id = $2", e.a.tenant, e.a.contato); n != 1 {
				t.Errorf("avisos = %d, quero 1", n)
			}
			resp := e.chamar(t, "POST", "/v1/minutas/"+m.ID+"/tentar-de-novo", "sessao-a", "")
			if resp.Code != 202 || e.ver(t, m.ID).Estado != EstadoGerando {
				t.Fatalf("tentar de novo = %d %s", resp.Code, resp.Body)
			}
			if resp := e.chamar(t, "POST", "/v1/minutas/"+m.ID+"/tentar-de-novo", "sessao-a", ""); resp.Code != 409 {
				t.Errorf("tentar de novo fora de falhou = %d", resp.Code)
			}
		})
	}
}

// Falhou na redação: o motivo diz a etapa e os tokens das etapas que rodaram ficam na minuta.
func TestFalhaNaRedacaoGuardaEtapaETokens(t *testing.T) {
	roteiro := etapasAte(ia.Resposta{})
	roteiro[2] = iateste.Falha(ia.ErrIndisponivel)
	e := novoAmbiente(t, roteiro...)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c13")
	e.gerar(t, m.ID)
	f := e.ver(t, m.ID)
	if f.Estado != EstadoFalhou || !strings.Contains(f.MotivoFalha, "etapa: redação") || f.TokensEntrada != 1500 {
		t.Fatalf("falhou = %+v", f)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE id = $1 AND etapa IS NULL", f.ID); n != 1 {
		t.Error("falhou com etapa gravada")
	}
}

func TestDocumentoQueSumiuFalhaSemChamarIA(t *testing.T) {
	e := novoAmbiente(t)
	doc := e.documento(t, e.a, "pronto", "texto")
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c20", doc)
	if _, err := e.pool.Exec(t.Context(), "UPDATE arquivos_minuta SET estado = 'ilegivel' WHERE id = $1", doc); err != nil {
		t.Fatal(err)
	}
	e.gerar(t, m.ID)
	f := e.ver(t, m.ID)
	if f.Estado != EstadoFalhou || !strings.Contains(f.MotivoFalha, "processo.pdf") || len(e.falso.Pedidos()) != 0 {
		t.Errorf("falhou = %+v, chamadas = %d", f, len(e.falso.Pedidos()))
	}
}

func TestJobNaUltimaTentativaFalha(t *testing.T) {
	e := novoAmbiente(t) // roteiro vazio: erro que não é da IA, o River tentaria de novo
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c21")
	w := NewGerador(e.m)
	job := func(tentativa int) *river.Job[GerarArgs] {
		return &river.Job[GerarArgs]{JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativasGerar},
			Args: GerarArgs{TenantID: e.a.tenant.String(), MinutaID: m.ID}}
	}
	if err := w.Work(t.Context(), job(1)); err == nil || e.ver(t, m.ID).Estado != EstadoGerando {
		t.Fatalf("1ª tentativa: erro %v, estado %s", err, e.ver(t, m.ID).Estado)
	}
	if err := w.Work(t.Context(), job(tentativasGerar)); err != nil || e.ver(t, m.ID).Estado != EstadoFalhou {
		t.Fatalf("última tentativa: erro %v, estado %s", err, e.ver(t, m.ID).Estado)
	}
}
