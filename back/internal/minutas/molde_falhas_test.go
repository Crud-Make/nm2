package minutas

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// passosMolde são as duas chamadas do Molde: fatos e as trocas dadas.
func passosMolde(trocas string) []iateste.Passo {
	return []iateste.Passo{iateste.Texto("- [NOME_0001] deve aluguéis"), {Resposta: ia.Resposta{Texto: trocas}}}
}

// moldeGerado pede e gera uma minuta Molde sobre o docMolde; devolve a minuta e o id do arquivo do modelo.
func (e ambiente) moldeGerado(t *testing.T, chave string, doc string) (Minuta, string) {
	t.Helper()
	mod := e.modeloArquivo(t, mimeDOCX, zipMolde(t, doc))
	m := e.pedirCom(t, chave, map[string]any{"modeloId": mod.String(), "aderencia": AderenciaMolde})
	e.gerar(t, m.ID)
	var arq string
	if err := e.pool.QueryRow(t.Context(), `SELECT arquivo_id::text FROM modelos_peca WHERE id = $1`, mod).Scan(&arq); err != nil {
		t.Fatal(err)
	}
	return e.ver(t, m.ID), arq
}

func TestExportDoMoldeComModeloDesativadoEArquivoSumido(t *testing.T) {
	e := novoAmbiente(t, passosMolde(`{"trocas":[{"paragrafo":4,"trecho":"01/01/2020","novo":"05/11/2026"}]}`)...)
	m, arq := e.moldeGerado(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e01", docMolde)
	e.exec(t, `UPDATE modelos_peca SET ativo = false WHERE tenant_id = $1`, e.a.tenant)
	if got := e.baixarDocx(t, m.ID)[parteDocumento]; got != strings.Replace(docMolde, "01/01/2020", "05/11/2026", 1) {
		t.Errorf("docx com o modelo desativado = %s", got)
	}
	if err := os.Remove(filepath.Join(e.dir, e.a.tenant.String(), "minutas", arq)); err != nil {
		t.Fatal(err)
	}
	resp := e.chamar(t, http.MethodGet, "/v1/minutas/"+m.ID+"/docx", "sessao-a", "")
	if resp.Code != http.StatusConflict || !strings.Contains(resp.Body.String(), "nao existe mais") {
		t.Errorf("docx com o arquivo sumido = %d %s", resp.Code, resp.Body)
	}
}

func TestMoldeComTrocasForaDoFormatoFalha(t *testing.T) {
	e := novoAmbiente(t, passosMolde("Não consegui fazer as trocas.")...)
	m, _ := e.moldeGerado(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e02", docMolde)
	if m.Estado != EstadoFalhou || m.MotivoFalha != string(motivoTrocasInvalidas) {
		t.Errorf("minuta = %+v", m)
	}
}

func TestMoldeComDadoPessoalSobrandoNoModeloFalhaSemChamarATroca(t *testing.T) {
	e := novoAmbiente(t, passosMolde(`{"trocas":[]}`)...)
	doc := strings.Replace(docMolde, "Data: 01/01/2020", "CPF 111.222.333-44", 1)
	m, _ := e.moldeGerado(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e03", doc)
	if m.Estado != EstadoFalhou || !strings.Contains(m.MotivoFalha, "o modelo .docx") || len(e.falso.Pedidos()) != 1 {
		t.Errorf("minuta = %+v, chamadas = %d", m, len(e.falso.Pedidos()))
	}
}

// descartaNaTroca descarta a minuta antes da chamada das trocas, como o advogado clicando em descartar no meio.
type descartaNaTroca struct {
	*iateste.Falso
	descartar func()
}

func (d descartaNaTroca) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if strings.Contains(p.Estavel, "adapta o modelo") {
		d.descartar()
	}
	return d.Falso.Conversar(ctx, p) //nolint:wrapcheck // falso de teste
}

func TestMoldeDescartadoNoMeioNaoViraVersao(t *testing.T) {
	e := novoAmbiente(t, passosMolde(`{"trocas":[{"paragrafo":4,"trecho":"Data","novo":"Em"}]}`)...)
	e.m.modelo = descartaNaTroca{Falso: e.falso, descartar: func() {
		e.exec(t, `UPDATE minutas SET estado = 'descartada', etapa = NULL WHERE tenant_id = $1`, e.a.tenant)
	}}
	m, _ := e.moldeGerado(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e04", docMolde)
	if m.Estado != EstadoDescartada || m.VersaoAtual != 0 || len(m.AlteracoesMolde) != 0 {
		t.Errorf("minuta = %+v", m)
	}
	if n := e.contar(t, "SELECT count(*) FROM versoes_minuta WHERE minuta_id = $1", m.ID); n != 0 {
		t.Errorf("versões = %d", n)
	}
}

func TestFlexivelComPlanejada(t *testing.T) {
	e := novoAmbiente(t, passosPlanejada()...)
	mod := e.modeloArquivo(t, mimeDOCX, zipMolde(t, docMolde))
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8e05", map[string]any{"modeloId": mod.String(),
		"aderencia": AderenciaFlexivel, "planejamento": PlanejamentoPlanejada})
	e.gerar(t, m.ID)
	if v := e.ver(t, m.ID); v.Estado != EstadoAguardandoRoteiro || v.Aderencia != AderenciaFlexivel {
		t.Errorf("minuta = %+v", v)
	}
	if p := e.falso.Pedidos(); len(p) < 2 || !strings.Contains(p[1].Estavel, "só referência de estilo") {
		t.Errorf("estrutura da Planejada Flexível sem o modelo como estilo")
	}
}
