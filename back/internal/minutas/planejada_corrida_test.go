package minutas

import (
	"net/http"
	"strings"
	"sync"
	"testing"
)

// planejadaNoRoteiro pede e gera uma Planejada até aguardando_roteiro e devolve o caminho do roteiro.
func planejadaNoRoteiro(t *testing.T, e ambiente, chave string) (string, string) {
	t.Helper()
	m := e.pedirCom(t, chave, map[string]any{"planejamento": PlanejamentoPlanejada})
	e.gerar(t, m.ID)
	return m.ID, "/v1/minutas/" + m.ID + "/roteiro"
}

// Revisão 056-A1: duas aprovações ao mesmo tempo dão 200 às duas, com um job e um evento só.
func TestAprovarAoMesmoTempoEIdempotente(t *testing.T) {
	e := novoAmbiente(t, passosPlanejada()...)
	id, base := planejadaNoRoteiro(t, e, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9030")
	jobs := e.jobsGerar(t)
	codigos := make([]int, 2)
	var wg sync.WaitGroup
	for i := range codigos {
		wg.Go(func() { codigos[i] = e.chamar(t, http.MethodPost, base+"/aprovar", "sessao-a", `{"versao":1}`).Code })
	}
	wg.Wait()
	if codigos[0] != http.StatusOK || codigos[1] != http.StatusOK {
		t.Errorf("aprovar simultâneo = %v, quero 200 e 200", codigos)
	}
	if n := e.jobsGerar(t); n != jobs+1 {
		t.Errorf("jobs = %d, quero %d", n, jobs+1)
	}
	if n := e.eventos(t, "minuta.roteiro_aprovado.v1", id); n != 1 {
		t.Errorf("eventos = %d, quero 1", n)
	}
}

// Revisão 056-A1: aprovar, descartar e aprovar de novo é 409, não o 200 da repetição.
func TestAprovarDescartadaE409(t *testing.T) {
	e := novoAmbiente(t, passosPlanejada()...)
	id, base := planejadaNoRoteiro(t, e, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9031")
	e.roteiro(t, http.MethodPost, base+"/aprovar", "sessao-a", `{"versao":1}`, http.StatusOK)
	if resp := e.chamar(t, http.MethodPost, "/v1/minutas/"+id+"/descartar", "sessao-a", ""); resp.Code >= 300 {
		t.Fatalf("descartar = %d %s", resp.Code, resp.Body)
	}
	e.roteiro(t, http.MethodPost, base+"/aprovar", "sessao-a", `{"versao":1}`, http.StatusConflict)
}

// Revisão 056-A1: CPF digitado pelo advogado no roteiro é tarjado antes de chegar à IA na redação; marcador digitado é 422.
func TestRoteiroEditadoComCPFNaoChegaAIA(t *testing.T) {
	e := novoAmbiente(t, passosPlanejada()...)
	id, base := planejadaNoRoteiro(t, e, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e9032")
	e.roteiro(t, http.MethodPut, base, "sessao-a", `{"versao":1,"itens":[{"id":"a","tipo":"tese","titulo":"x [NOME_0001]"}]}`,
		http.StatusUnprocessableEntity)
	e.roteiro(t, http.MethodPut, base, "sessao-a", `{"versao":1,"itens":[{"id":"a","tipo":"tese","titulo":"Devedor CPF `+cpfCliente+`"}]}`, http.StatusOK)
	e.roteiro(t, http.MethodPost, base+"/aprovar", "sessao-a", `{"versao":2}`, http.StatusOK)
	e.gerar(t, id)
	pedidos := e.falso.Pedidos()
	redacao := pedidos[len(pedidos)-1].Mensagens[0].Texto
	if strings.Contains(redacao, cpfCliente) || !strings.Contains(redacao, "Devedor CPF [CPF_") {
		t.Errorf("redação recebeu o CPF real ou sem marcador: %s", redacao)
	}
	if !strings.Contains(string(e.ver(t, id).Conteudo), "Texto.") {
		t.Error("minuta não ficou pronta")
	}
}
