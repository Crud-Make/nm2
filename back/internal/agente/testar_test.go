package agente

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Spec 018, cenário 31: o teste roda o motor real, sem enviar, sem gravar e sem tocar conversa ou contato.

// classificadorFixo é o modelo rápido dos vetos com um uso para conferir a soma.
type classificadorFixo struct {
	json string
	uso  ia.Uso
}

func (c classificadorFixo) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{Texto: c.json, Uso: c.uso}, nil
}

func comUso(p iateste.Passo, entrada, saida int, custo float64) iateste.Passo {
	p.Resposta.Uso = ia.Uso{Entrada: entrada, Saida: saida, CustoCentavos: custo}
	return p
}

// telaDeTeste monta a tela com o turno do cenário; admin-b é de outro escritório.
func (c *cenario) telaDeTeste(t *testing.T, temChaveIA bool) ambiente {
	t.Helper()
	a := ambiente{pool: c.pool, tenantA: c.tenant, tenantB: novoTenant(t, c.pool)}
	a.m = New(Montagem{Pool: c.pool, TemChaveIA: func(context.Context) bool { return temChaveIA }, Turno: c.turno})
	v := sessoesFalsas{
		"admin-a": {TenantID: a.tenantA, Papel: sessao.Admin}, "atend-a": {TenantID: a.tenantA, Papel: sessao.Atendente},
		"admin-b": {TenantID: a.tenantB, Papel: sessao.Admin},
	}
	a.h = servidor.New(nil, "dev", a.m.Rotas(v)...)
	return a
}

func (a ambiente) testar(t *testing.T, cookie, mensagem, versao string) (int, Teste) {
	t.Helper()
	corpo := fmt.Sprintf(`{"mensagem":%q,"versao":%q}`, mensagem, versao)
	resp := a.chamar(t, http.MethodPost, "/v1/agentes/atendimento/testar", cookie, corpo)
	var r Teste
	if resp.Code == http.StatusOK {
		if err := json.Unmarshal(resp.Body.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
	}
	return resp.Code, r
}

// contagem são as linhas do escritório que o teste não pode criar.
func (c *cenario) contagem(t *testing.T) string {
	t.Helper()
	var s string
	err := c.pool.QueryRow(t.Context(), `SELECT format('%s/%s/%s/%s/%s',
		(SELECT count(*) FROM mensagens WHERE tenant_id = $1), (SELECT count(*) FROM conversas WHERE tenant_id = $1),
		(SELECT count(*) FROM contatos WHERE tenant_id = $1), (SELECT count(*) FROM turnos_agente WHERE tenant_id = $1),
		(SELECT count(*) FROM reunioes WHERE tenant_id = $1))`, c.tenant).Scan(&s)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTestar_GuardaRespostaSemEnviarESomaOUso(t *testing.T) {
	c := novoCenario(t, comUso(iateste.Chamadas(enviarTexto("1", "Bom dia! Posso ajudar.")), 100, 20, 1.5), comUso(iateste.Texto(""), 50, 5, 0.5))
	c.turno.vetos = NewVetos(classificadorFixo{semVeto, ia.Uso{Entrada: 10, Saida: 2, CustoCentavos: 0.25}})
	antes := c.contagem(t)
	code, r := c.telaDeTeste(t, true).testar(t, "admin-a", "Quanto custa um divórcio?", "publicada")
	if code != http.StatusOK {
		t.Fatalf("testar = %d", code)
	}
	if !slices.Equal(r.Respostas, []string{"Bom dia! Posso ajudar."}) || r.Passaria != "" {
		t.Errorf("respostas = %q, passaria = %q", r.Respostas, r.Passaria)
	}
	if !slices.Equal(r.Ferramentas, []string{ferramentaResponder}) || len(r.Vetos) != 0 {
		t.Errorf("ferramentas = %q, vetos = %q", r.Ferramentas, r.Vetos)
	}
	if r.TokensEntrada != 160 || r.TokensSaida != 27 || r.CustoCentavos != 2.25 {
		t.Errorf("uso = %d/%d/%v, quero 160/27/2.25 (modelo e classificador somados)", r.TokensEntrada, r.TokensSaida, r.CustoCentavos)
	}
	if len(c.meta.enviados()) != 0 || c.contagem(t) != antes {
		t.Errorf("o teste enviou %q ou gravou (%s → %s)", c.meta.enviados(), antes, c.contagem(t))
	}
	if m := c.modelo.Pedidos()[0].Mensagens; len(m) != 1 || m[0].Texto != "Quanto custa um divórcio?" {
		t.Errorf("histórico = %+v, quero só a mensagem de teste", m)
	}
}

func TestTestar_VetoQueBarraAparece(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Vamos ganhar a causa.")), iateste.Texto(""), iateste.Texto(""))
	c.turno.vetos = NewVetos(classificador{`{"promessaJuridica": true, "negaSerAutomatico": false}`})
	code, r := c.telaDeTeste(t, true).testar(t, "admin-a", "Eu ganho?", "publicada")
	if code != http.StatusOK || !slices.Equal(r.Vetos, []string{VetoPromessa}) || len(r.Respostas) != 0 {
		t.Errorf("testar = %d %+v, quero o veto de promessa e nada respondido", code, r)
	}
	if r.Passaria != motivoFalhou {
		t.Errorf("passaria = %q, quero o motivo do turno mudo", r.Passaria)
	}
}

// Cenários 13 e 32: pedido de pessoa, palavra do escritório e palavra do nicho passam sem chamar o modelo.
func TestTestar_PassariaSemModelo(t *testing.T) {
	casos := []struct{ mensagem, quer string }{
		{"quero falar com um advogado", MotivoPediuPessoa},
		{"é sobre o inventário do meu pai", MotivoAssuntoAdvogado},
		{"tenho um caso de usucapião", MotivoAssuntoAdvogado},
	}
	for _, caso := range casos {
		c := novoCenario(t)
		c.turno.Nicho = Nicho{Palavras: []string{"usucapião"}}
		c.exec(t, `UPDATE versoes_agente SET palavras_passagem = '{inventário}' WHERE tenant_id = $1`, c.tenant)
		code, r := c.telaDeTeste(t, true).testar(t, "admin-a", caso.mensagem, "publicada")
		if code != http.StatusOK || r.Passaria != caso.quer || len(c.modelo.Pedidos()) != 0 {
			t.Errorf("%q: %d %+v, %d chamadas; quero %q sem modelo", caso.mensagem, code, r, len(c.modelo.Pedidos()), caso.quer)
		}
	}
}

func TestTestar_MarcarNaoGrava(t *testing.T) {
	inicio := time.Now().Add(48 * time.Hour).Truncate(time.Hour).UTC()
	marcar := ia.Chamada{ID: "m", Nome: ferramentaMarcar, Entrada: json.RawMessage(fmt.Sprintf(`{"inicio":%q}`, inicio.Format(time.RFC3339)))}
	c := novoCenario(t, iateste.Chamadas(marcar), iateste.Chamadas(enviarTexto("1", "Reunião marcada!")), iateste.Texto(""))
	antes := c.contagem(t)
	code, r := c.telaDeTeste(t, true).testar(t, "admin-a", "quero marcar amanhã", "publicada")
	if code != http.StatusOK || !slices.Equal(r.Ferramentas, []string{ferramentaMarcar, ferramentaResponder}) {
		t.Fatalf("testar = %d %+v", code, r)
	}
	if res := c.modelo.Pedidos()[1].Mensagens; res[len(res)-1].Resultados[0].Erro {
		t.Errorf("marcar no ensaio = %+v, quero como se marcasse", res[len(res)-1].Resultados[0])
	}
	if c.contagem(t) != antes {
		t.Errorf("o teste gravou: %s → %s", antes, c.contagem(t))
	}
}

// Cada ferramenta com efeito: ler horários lê de verdade, passar ao humano não passa a conversa que já existe.
func TestTestar_HorariosEPassarNaoTocamNada(t *testing.T) {
	horarios := ia.Chamada{ID: "h", Nome: ferramentaHorarios, Entrada: json.RawMessage(`{}`)}
	passar := ia.Chamada{ID: "p", Nome: ferramentaHumano, Entrada: json.RawMessage(`{"motivo":"Caso com prazo correndo"}`)}
	c := novoCenario(t, iateste.Chamadas(horarios), iateste.Chamadas(passar))
	c.conectarAgenda(t)
	conv := c.receber(t, "5511900000041", "oi")
	antes := c.contagem(t)
	code, r := c.telaDeTeste(t, true).testar(t, "admin-a", "tenho prazo amanhã", "publicada")
	if code != http.StatusOK || r.Passaria != "Caso com prazo correndo" || !slices.Equal(r.Ferramentas, []string{ferramentaHorarios, ferramentaHumano}) {
		t.Fatalf("testar = %d %+v", code, r)
	}
	if res := c.modelo.Pedidos()[1].Mensagens; res[len(res)-1].Resultados[0].Erro {
		t.Errorf("horários no ensaio = %+v, quero a agenda lida", res[len(res)-1].Resultados[0])
	}
	if at, _ := c.atendimento(t, conv); at != "ia" || c.contagem(t) != antes || len(c.meta.enviados()) != 0 {
		t.Errorf("o teste mexeu: atendimento %s, linhas %s → %s, enviados %q", at, antes, c.contagem(t), c.meta.enviados())
	}
}

func TestTestar_RascunhoDoProprioEscritorio(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	a := c.telaDeTeste(t, true)
	if code, _ := a.testar(t, "admin-a", "oi", "rascunho"); code != http.StatusConflict {
		t.Errorf("rascunho sem rascunho = %d, quero 409", code)
	}
	c.exec(t, `INSERT INTO versoes_agente (tenant_id, agente_id, numero, status, instrucoes)
		SELECT tenant_id, id, 2, 'rascunho', 'INSTRUÇÕES DO RASCUNHO' FROM agentes WHERE tenant_id = $1 AND papel = 'atendimento'`, c.tenant)
	if code, _ := a.testar(t, "admin-b", "oi", "rascunho"); code != http.StatusConflict {
		t.Errorf("B testou o rascunho de A: %d, quero 409", code)
	}
	if code, _ := a.testar(t, "admin-a", "oi", "rascunho"); code != http.StatusOK {
		t.Fatalf("rascunho = %d", code)
	}
	if p := c.modelo.Pedidos(); len(p) == 0 || !strings.Contains(p[0].Estavel, "INSTRUÇÕES DO RASCUNHO") {
		t.Error("o teste não usou o rascunho")
	}
}

func TestTestar_ErroDoProvedorDa503(t *testing.T) {
	for _, err := range []error{ia.ErrIndisponivel, ia.ErrChaveRecusada} {
		c := novoCenario(t, iateste.Falha(fmt.Errorf("status 429 rate_limit: segredo interno: %w", err)))
		resp := c.telaDeTeste(t, true).chamar(t, http.MethodPost, "/v1/agentes/atendimento/testar", "admin-a", `{"mensagem":"oi","versao":"publicada"}`)
		if resp.Code != http.StatusServiceUnavailable || strings.Contains(resp.Body.String(), "segredo") {
			t.Errorf("%v: %d %s, quero 503 sem detalhe", err, resp.Code, resp.Body)
		}
	}
}

func TestTestar_SegurancaECorpo(t *testing.T) {
	c := novoCenario(t)
	a := c.telaDeTeste(t, true)
	ok := `{"mensagem":"oi","versao":"publicada"}`
	casos := []struct {
		nome, caminho, cookie, corpo string
		quer                         int
	}{
		{"sem sessão", "atendimento", "", ok, 401},
		{"atendente", "atendimento", "atend-a", ok, 403},
		{"operador", "operador", "admin-a", ok, 400},
		{"mensagem vazia", "atendimento", "admin-a", `{"mensagem":"","versao":"publicada"}`, 400},
		{"mensagem longa", "atendimento", "admin-a", `{"mensagem":"` + strings.Repeat("a", 2001) + `","versao":"publicada"}`, 400},
		{"versão fora", "atendimento", "admin-a", `{"mensagem":"oi","versao":"v2"}`, 400},
		{"campo a mais", "atendimento", "admin-a", `{"mensagem":"oi","versao":"publicada","x":1}`, 400},
		{"corpo grande", "atendimento", "admin-a", `{"mensagem":"` + strings.Repeat("a", 9000) + `","versao":"publicada"}`, 413},
	}
	for _, caso := range casos {
		if resp := a.chamar(t, http.MethodPost, "/v1/agentes/"+caso.caminho+"/testar", caso.cookie, caso.corpo); resp.Code != caso.quer {
			t.Errorf("%s = %d %s, quero %d", caso.nome, resp.Code, resp.Body, caso.quer)
		}
	}
	if len(c.modelo.Pedidos()) != 0 {
		t.Error("pedido recusado chamou o modelo")
	}
	resp := c.telaDeTeste(t, false).chamar(t, http.MethodPost, "/v1/agentes/atendimento/testar", "admin-a", ok)
	if resp.Code != http.StatusConflict || !strings.Contains(resp.Body.String(), "O atendimento automático ainda não foi configurado no servidor") {
		t.Errorf("sem chave = %d %s", resp.Code, resp.Body)
	}
}

// Cenário 32 no turno real: a palavra do nicho, fora da versão, passa ao advogado sem modelo.
func TestTurno_PalavraDoNichoPassa(t *testing.T) {
	c := novoCenario(t)
	c.turno.Nicho = Nicho{Palavras: []string{"usucapião"}}
	conv := c.receber(t, "5511900000040", "quero entrar com usucapião")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != MotivoAssuntoAdvogado || len(c.modelo.Pedidos()) != 0 {
		t.Errorf("atendimento = %s (%s), %d chamadas ao modelo", at, motivo, len(c.modelo.Pedidos()))
	}
}
