package minutas

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 056-B1, geração com perfil: a seção "Perfil de escrita" e as peças prontas do perfil, tarjadas, entram no lugar
// do estilo automático; estilo = perfil; o perfil apagado deixa a minuta sem perfil.

const terceiroPerfil = "João Batista Ferreira"

func TestGeracaoComPerfilNoLugarDoEstiloAutomatico(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	for _, s := range []string{"AUTOMATICO 1", "AUTOMATICO 2", "AUTOMATICO 3"} {
		e.pecaEstilo(t, s)
	}
	pronta := e.estiloDe(t, e.a, e.a.usuario, "pronto", "Data venia, o reclamante "+terceiroPerfil+" não comprovou.")
	lendo := e.estiloDe(t, e.a, e.a.usuario, "extraindo", "AINDA LENDO")
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Contestação", `{"tom": "firme e técnico", "formalidade": "formal",
		"extensao": "concisa", "estrutura": "preliminares antes do mérito", "usar": ["data venia"], "evitar": ["outrossim"]}`,
		"0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb101", pronta, lendo), http.StatusCreated)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb102", map[string]any{"perfilId": p.ID, "tamanho": TamanhoLongo})
	if m.PerfilID != p.ID || m.PerfilNome != "Contestação" {
		t.Fatalf("pedido sem o perfil: %+v", m)
	}
	e.gerar(t, m.ID)
	redacao := e.falso.Pedidos()[2]
	for _, quero := range []string{"## Perfil de escrita", "Tom: firme e técnico", "Formalidade: formal", "Extensão preferida: concisa",
		"preliminares antes do mérito", "Expressões a usar: data venia", "Expressões a evitar: outrossim", "Data venia, o reclamante"} {
		if !strings.Contains(redacao.Volatil, quero) {
			t.Errorf("redação sem %q: %s", quero, redacao.Volatil)
		}
	}
	for _, fora := range []string{"AUTOMATICO", "AINDA LENDO", terceiroPerfil} {
		if strings.Contains(redacao.Volatil, fora) {
			t.Errorf("redação com %q (estilo automático, peça não pronta ou nome sem tarja)", fora)
		}
	}
	// O tamanho pedido vale sobre a extensão do perfil.
	if !strings.Contains(redacao.Estavel, instrucaoTamanho(TamanhoLongo)) {
		t.Errorf("redação sem a regra do tamanho pedido: %s", redacao.Estavel)
	}
	if v := e.ver(t, m.ID); v.Estilo != EstiloPerfil || v.PerfilNome != "Contestação" {
		t.Errorf("minuta = estilo %q, perfil %q", v.Estilo, v.PerfilNome)
	}
}

func TestAnaliseComPerfilEChatSemPerfil(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("fatos"), iateste.Texto("Parecer"))
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Pareceres", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb110"), http.StatusCreated)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb111", map[string]any{"modo": ModoAnalise, "perfilId": p.ID})
	e.gerar(t, m.ID)
	if ultimo := e.falso.Pedidos()[len(e.falso.Pedidos())-1]; !strings.Contains(ultimo.Volatil, "## Perfil de escrita") {
		t.Errorf("análise sem o perfil: %s", ultimo.Volatil)
	}
	chat := `{"contatoId": "` + e.a.contato.String() + `", "titulo": "C", "instrucao": "Oi", "documentoIds": [], "modo": "chat",
		"perfilId": "` + p.ID + `", "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb112"}`
	if resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", chat); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("chat com perfil = %d, quero 422", resp.Code)
	}
}

func TestPerfilDeOutraPessoaNoPedido404(t *testing.T) {
	e := novoAmbiente(t)
	e.colega(t)
	p := e.criarPerfil(t, "sessao-colega", corpoPerfilTeste("Do colega", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb120"), http.StatusCreated)
	corpo := `{"contatoId": "` + e.a.contato.String() + `", "titulo": "T", "instrucao": "I", "documentoIds": [], "perfilId": "` + p.ID +
		`", "chaveIdempotencia": "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb121"}`
	if resp := e.chamar(t, http.MethodPost, "/v1/minutas", "sessao-a", corpo); resp.Code != http.StatusNotFound {
		t.Errorf("perfil do colega = %d, quero 404", resp.Code)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE tenant_id = $1", e.a.tenant); n != 0 {
		t.Errorf("minuta gravada com perfil alheio: %d", n)
	}
}

// Perfil apagado com a geração na fila: a minuta fica com perfil_id nulo e segue como sem perfil (019).
func TestPerfilApagadoGeraSemPerfil(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Some", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb130"), http.StatusCreated)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb131", map[string]any{"perfilId": p.ID})
	if resp := e.chamar(t, http.MethodDelete, "/v1/perfis-escrita/"+p.ID, "sessao-a", ""); resp.Code != http.StatusNoContent {
		t.Fatalf("apagar = %d", resp.Code)
	}
	e.gerar(t, m.ID)
	v := e.ver(t, m.ID)
	if v.PerfilID != "" || v.PerfilNome != "" || v.Estilo != EstiloNeutro || v.Estado != EstadoPronta {
		t.Errorf("minuta depois do perfil apagado = %+v", v)
	}
	if strings.Contains(e.falso.Pedidos()[2].Volatil, "Perfil de escrita") {
		t.Error("perfil apagado entrou na redação")
	}
}

// O perfil trocado por dentro (mesmo sem a FK) não entra numa minuta de outro advogado: a geração confere o dono.
func TestGeracaoIgnoraPerfilDeOutroDono(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	e.colega(t)
	alheio := e.criarPerfil(t, "sessao-colega", corpoPerfilTeste("Alheio", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb140"), http.StatusCreated)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb141")
	e.exec(t, "UPDATE minutas SET perfil_id = $1 WHERE id = $2", alheio.ID, m.ID)
	e.gerar(t, m.ID)
	if strings.Contains(e.falso.Pedidos()[2].Volatil, "Perfil de escrita") || e.ver(t, m.ID).Estilo != EstiloNeutro {
		t.Error("perfil de outro advogado entrou na geração")
	}
}

func TestPerfilSemUsoNaoMudaGeracao(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Parado", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb150"), http.StatusCreated)
	m := e.pedir(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb151")
	e.gerar(t, m.ID)
	if v := e.ver(t, m.ID); v.PerfilID != "" || v.Estilo != EstiloNeutro {
		t.Errorf("sem perfilId = %+v", v)
	}
}

// Nome de pessoa digitado no tom ou nas expressões do perfil é tarjado antes de chegar à IA.
func TestPerfilComNomeDePessoaTarjado(t *testing.T) {
	e := novoAmbiente(t, redacao("Minuta")...)
	campos := `{"tom": "como escreve ` + terceiroPerfil + `", "formalidade": "formal", "extensao": "media",
		"usar": ["conforme ` + terceiroPerfil + `"]}`
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Com nome", campos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb160"), http.StatusCreated)
	m := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb161", map[string]any{"perfilId": p.ID})
	e.gerar(t, m.ID)
	v := e.falso.Pedidos()[2].Volatil
	if strings.Contains(v, terceiroPerfil) || !strings.Contains(v, "Tom: como escreve [") {
		t.Errorf("nome do perfil chegou à IA sem tarja: %s", v)
	}
}

// Repetir o pedido com a mesma chave devolve a minuta já criada, mesmo com o perfil apagado depois.
func TestPedidoRepetidoComPerfilApagado(t *testing.T) {
	e := novoAmbiente(t)
	p := e.criarPerfil(t, "sessao-a", corpoPerfilTeste("Vai sumir", camposValidos, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb170"), http.StatusCreated)
	extra := map[string]any{"perfilId": p.ID}
	primeira := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb171", extra)
	if resp := e.chamar(t, http.MethodDelete, "/v1/perfis-escrita/"+p.ID, "sessao-a", ""); resp.Code != http.StatusNoContent {
		t.Fatalf("apagar = %d", resp.Code)
	}
	if de := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2eb171", extra); de.ID != primeira.ID || de.PerfilID != "" || de.ContatoNome != nomeCliente {
		t.Errorf("repetido = %+v, quero a minuta %s sem perfil", de, primeira.ID)
	}
	if n := e.contar(t, "SELECT count(*) FROM minutas WHERE tenant_id = $1", e.a.tenant); n != 1 {
		t.Errorf("minutas = %d, quero 1", n)
	}
}
