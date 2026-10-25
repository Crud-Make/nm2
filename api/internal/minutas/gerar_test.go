package minutas

import (
	"strings"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

const respostaComMarcadores = "# Petição inicial\n\n**[NOME_0001]**, CPF [CPF_0001], vem propor ação de cobrança.\n\n" +
	"- pagamento dos aluguéis\n- [CONFERIR: multa contratual]"

func TestGerarAnonimizaEDevolve(t *testing.T) {
	passo := iateste.Texto(respostaComMarcadores)
	passo.Resposta.Uso = ia.Uso{Entrada: 1200, Saida: 300, CustoCentavos: 0.54}
	e := novoAmbiente(t, passo)
	doc := e.documento(t, e.a, "pronto", "Contrato assinado por "+nomeCliente+", CPF "+cpfCliente+", tel (11) 98765-4321.")
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01", doc)
	if m.Estado != EstadoGerando || m.ContatoNome != nomeCliente {
		t.Fatalf("pedido = %+v", m)
	}
	e.gerar(t, m.ID)

	conferirEnviado(t, e.falso)
	pronta := e.ver(t, m.ID)
	if pronta.Estado != EstadoPronta || pronta.VersaoAtual != 1 || pronta.TokensEntrada != 1200 || pronta.CustoCentavos != 0.54 {
		t.Fatalf("pronta = %+v", pronta)
	}
	conteudo := string(pronta.Conteudo)
	if !strings.Contains(conteudo, nomeCliente) || !strings.Contains(conteudo, cpfCliente) || strings.Contains(conteudo, "[NOME_") {
		t.Errorf("marcadores não voltaram: %s", conteudo)
	}
	if !strings.Contains(conteudo, `"heading"`) || !strings.Contains(conteudo, `"bulletList"`) || !strings.Contains(conteudo, `"bold"`) {
		t.Errorf("documento sem título, lista ou negrito: %s", conteudo)
	}

	e.gerar(t, m.ID) // job repetido: não chama a IA nem regrava
	if len(e.falso.Pedidos()) != 1 || e.contar(t, "SELECT count(*) FROM versoes_minuta WHERE minuta_id = $1", pronta.ID) != 1 {
		t.Error("job repetido regravou")
	}
}

// conferirEnviado é o falso conferindo que nenhum dado pessoal real chegou ao provedor, mas o contexto sim.
func conferirEnviado(t *testing.T, f *iateste.Falso) {
	t.Helper()
	pedidos := f.Pedidos()
	if len(pedidos) != 1 {
		t.Fatalf("chamadas à IA = %d", len(pedidos))
	}
	enviado := pedidos[0].Estavel + pedidos[0].Mensagens[0].Texto
	for _, real := range []string{nomeCliente, cpfCliente, emailCli, foneCliente, "98765-4321"} {
		if strings.Contains(enviado, real) {
			t.Errorf("%q chegou ao provedor de IA", real)
		}
	}
	if !strings.Contains(enviado, "aluguel atrasado") || !strings.Contains(enviado, "Contrato assinado") {
		t.Errorf("contexto sem resumo ou documento: %s", enviado)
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
			if f.Estado != EstadoFalhou || f.MotivoFalha == "" {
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
