package minutas

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// pedirChat abre o chat com a primeira mensagem.
func (e ambiente) pedirChat(t *testing.T, chave string, extra map[string]any) Minuta {
	t.Helper()
	opcoes := map[string]any{"modo": ModoChat, "instrucao": "Quais prazos " + nomeCliente + " corre?"}
	for k, v := range extra {
		opcoes[k] = v
	}
	return e.pedirCom(t, chave, opcoes)
}

func (e ambiente) conversa(t *testing.T, id, cookie string, quero int) Conversa {
	t.Helper()
	resp := e.chamar(t, http.MethodGet, "/v1/minutas/"+id+"/conversa", cookie, "")
	if resp.Code != quero {
		t.Fatalf("ver conversa = %d %s, quero %d", resp.Code, resp.Body, quero)
	}
	var c Conversa
	_ = json.Unmarshal(resp.Body.Bytes(), &c)
	return c
}

func (e ambiente) mandar(t *testing.T, id, texto, chave string, quero int) Conversa {
	t.Helper()
	corpo, _ := json.Marshal(map[string]string{"texto": texto, "chaveIdempotencia": chave})
	resp := e.chamar(t, http.MethodPost, "/v1/minutas/"+id+"/conversa", "sessao-a", string(corpo))
	if resp.Code != quero {
		t.Fatalf("mandar = %d %s, quero %d", resp.Code, resp.Body, quero)
	}
	var c Conversa
	_ = json.Unmarshal(resp.Body.Bytes(), &c)
	return c
}

// responderChat roda o job da resposta em respondendo, como o River faria.
func (e ambiente) responderChat(t *testing.T, id string) string {
	t.Helper()
	c := e.conversa(t, id, "sessao-a", http.StatusOK)
	ultima := c.Mensagens[len(c.Mensagens)-1]
	if ultima.Estado != MensagemRespondendo {
		t.Fatalf("última mensagem = %+v, quero respondendo", ultima)
	}
	var minuta, msg pgtype.UUID
	_ = minuta.Scan(id)
	_ = msg.Scan(ultima.ID)
	if err := e.m.Responder(t.Context(), e.a.tenant, minuta, msg); err != nil {
		t.Fatalf("responder: %v", err)
	}
	return ultima.ID
}

func (e ambiente) jobs(t *testing.T, kind string) int {
	t.Helper()
	return e.contar(t, "SELECT count(*) FROM river_job WHERE kind = $1 AND args->>'tenant_id' = $2", kind, e.a.tenant.String())
}

// Spec 056-A2, Chat: nasce pronta sem documento nem aviso, Rápido e Curto, com a instrução como primeira mensagem e a
// resposta na fila; a resposta usa o contexto tarjado, volta com os dados reais, soma o custo e publica só ids.
func TestChatAbreRespondeESomaCusto(t *testing.T) {
	uso := ia.Uso{Entrada: 200, Saida: 20, CustoCentavos: 0.75}
	e := novoAmbiente(t, iateste.Passo{Resposta: ia.Resposta{Texto: "[NOME_0001] tem 15 dias.", Uso: uso}}, iateste.Texto("Sim."))
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea001", map[string]any{"esforco": EsforcoProfundo})
	conferirChatAberto(t, e, m)
	resposta := e.responderChat(t, m.ID)
	conferirPrimeiraResposta(t, e, m.ID, resposta)
	e.responderChat2(t, m.ID)
}

// conferirChatAberto: pronta, versão 0, Rápido e Curto, sem geração, aviso nem minuta.pedida; a resposta na fila.
func conferirChatAberto(t *testing.T, e ambiente, m Minuta) {
	t.Helper()
	if m.Modo != ModoChat || m.Estado != EstadoPronta || m.VersaoAtual != 0 || m.Esforco != EsforcoRapido || m.Tamanho != TamanhoCurto {
		t.Fatalf("chat = %+v", m)
	}
	if e.jobs(t, "minutas.responder") != 1 || e.jobsGerar(t) != 0 || e.avisosProntos(t) != 0 || e.eventos(t, "minuta.pedida.v1", m.ID) != 0 {
		t.Fatal("chat agendou geração, abriu aviso ou publicou minuta.pedida")
	}
	if c := e.conversa(t, m.ID, "sessao-a", http.StatusOK); len(c.Mensagens) != 2 || !c.Respondendo ||
		c.Mensagens[0].Estado != MensagemEnviada || !strings.Contains(c.Mensagens[0].Texto, nomeCliente) {
		t.Fatalf("conversa aberta = %+v", c)
	}
}

// conferirPrimeiraResposta: pedido Rápido com teto e tarja; resposta com os dados reais, custo na minuta e evento só com ids.
func conferirPrimeiraResposta(t *testing.T, e ambiente, id, resposta string) {
	t.Helper()
	p := e.falso.Pedidos()[0]
	if p.Modelo != ia.ModeloRapido || p.Esforco != ia.EsforcoBaixo || p.MaxTokens != maxTokensChat || !strings.Contains(p.Estavel, "curta e direta") {
		t.Errorf("pedido do chat = %s/%s teto %d", p.Modelo, p.Esforco, p.MaxTokens)
	}
	if strings.Contains(p.Estavel, nomeCliente) || strings.Contains(p.Estavel, cpfCliente) || strings.Contains(p.Mensagens[0].Texto, nomeCliente) {
		t.Error("dado pessoal saiu para a IA")
	}
	c := e.conversa(t, id, "sessao-a", http.StatusOK)
	if c.Respondendo || c.Mensagens[1].Estado != MensagemRespondida || c.Mensagens[1].Texto != nomeCliente+" tem 15 dias." {
		t.Fatalf("respondida = %+v", c)
	}
	if v := e.ver(t, id); v.CustoCentavos != 0.75 || v.TokensEntrada != 200 || v.TokensSaida != 20 {
		t.Errorf("custo na minuta = %+v", v)
	}
	if n := e.contar(t, `SELECT count(*) FROM eventos WHERE nome = 'minuta.chat.v1' AND chave = $1 AND dados->>'mensagemId' = $1
		AND dados->>'minutaId' = $2 AND NOT dados ? 'texto'`, resposta, id); n != 1 {
		t.Errorf("minuta.chat.v1 = %d, quero 1", n)
	}
}

// responderChat2: a segunda mensagem leva o par respondido como histórico, tarjado; o job repetido não responde de novo.
func (e ambiente) responderChat2(t *testing.T, id string) {
	t.Helper()
	e.mandar(t, id, "E o prazo de "+nomeCliente+" para recorrer?", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea0f1", http.StatusAccepted)
	resposta := e.responderChat(t, id)
	p := e.falso.Pedidos()[1]
	if len(p.Mensagens) != 3 || p.Mensagens[1].Papel != ia.PapelAssistente || p.Mensagens[1].Texto != "[NOME_0001] tem 15 dias." ||
		!strings.Contains(p.Mensagens[2].Texto, "recorrer") || strings.Contains(p.Mensagens[2].Texto, nomeCliente) {
		t.Fatalf("histórico = %+v", p.Mensagens)
	}
	var minuta, msg pgtype.UUID
	_, _ = minuta.Scan(id), msg.Scan(resposta)
	if err := e.m.Responder(t.Context(), e.a.tenant, minuta, msg); err != nil || len(e.falso.Pedidos()) != 2 {
		t.Fatalf("job repetido: %v, %d chamadas", err, len(e.falso.Pedidos()))
	}
}

// Spec 056-A2, Mandar mensagem: 409 respondendo, descartada e minuta fora de pronta, 422 conversa cheia, mesma chave sem
// mensagem nova, sem sessão 401, de outro tenant 404.
func TestChatMandarMensagemRegras(t *testing.T) {
	e := novoAmbiente(t, iateste.Texto("Ok."))
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea010", nil)
	e.mandar(t, m.ID, "Outra", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea011", http.StatusConflict)
	e.responderChat(t, m.ID)
	chave := "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea012"
	if c := e.mandar(t, m.ID, "Outra", chave, http.StatusAccepted); len(c.Mensagens) != 4 || !c.Respondendo {
		t.Fatalf("mandar = %+v", c)
	}
	if c := e.mandar(t, m.ID, "Outra", chave, http.StatusAccepted); len(c.Mensagens) != 4 || e.jobs(t, "minutas.responder") != 2 {
		t.Fatalf("repetir a chave criou mensagem ou job: %d mensagens", len(c.Mensagens))
	}
	e.mandar(t, m.ID, "  ", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea013", http.StatusUnprocessableEntity)
	corpo := `{"texto":"x","chaveIdempotencia":"0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea014"}`
	if r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/conversa", "", corpo); r.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d", r.Code)
	}
	if r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/conversa", "sessao-b", corpo); r.Code != http.StatusNotFound {
		t.Errorf("outro tenant = %d", r.Code)
	}
	e.conversa(t, m.ID, "sessao-b", http.StatusNotFound)
	e.conversa(t, m.ID, "", http.StatusUnauthorized)

	e.exec(t, `UPDATE mensagens_conversa_minuta SET estado = 'respondida' WHERE estado = 'respondendo'`)
	e.exec(t, `INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado)
		SELECT c.tenant_id, c.id, 'assistente', 'x', 'falhou' FROM conversas_minuta c, generate_series(1, 195)
		WHERE c.minuta_id = $1`, m.ID)
	e.mandar(t, m.ID, "Mais uma", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea015", http.StatusUnprocessableEntity)
	e.exec(t, `DELETE FROM mensagens_conversa_minuta WHERE texto = 'x'`)
	if r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/descartar", "sessao-a", ""); r.Code != http.StatusOK {
		t.Fatalf("descartar chat = %d", r.Code)
	}
	e.mandar(t, m.ID, "Mais uma", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea016", http.StatusConflict)

	outra := e.pedirCom(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea017", nil)
	e.mandar(t, outra.ID, "Oi", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea018", http.StatusConflict)
	if c := e.conversa(t, outra.ID, "sessao-a", http.StatusOK); len(c.Mensagens) != 0 {
		t.Errorf("minuta sem chat tem mensagens: %+v", c)
	}
}

// Spec 056-A2: a falha da IA vira falhou com o motivo da 019 e não trava a conversa.
func TestChatFalhaNaoTrava(t *testing.T) {
	e := novoAmbiente(t, iateste.Falha(ia.ErrIndisponivel), iateste.Texto("Agora sim."))
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea020", nil)
	e.responderChat(t, m.ID)
	c := e.conversa(t, m.ID, "sessao-a", http.StatusOK)
	if f := c.Mensagens[1]; f.Estado != MensagemFalhou || !strings.Contains(f.MotivoFalha, "fora do ar") || c.Respondendo {
		t.Fatalf("falha = %+v", c)
	}
	if v := e.ver(t, m.ID); v.Estado != EstadoPronta {
		t.Errorf("minuta do chat foi para %s", v.Estado)
	}
	e.mandar(t, m.ID, "De novo", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea021", http.StatusAccepted)
	e.responderChat(t, m.ID)
	if p := e.falso.Pedidos()[1]; len(p.Mensagens) != 1 {
		t.Errorf("a pergunta que falhou entrou no histórico: %+v", p.Mensagens)
	}
}

// Spec 056-A2, Chat não tem documento: as rotas de versão dão 409; ver, descartar e apagar funcionam.
func TestChatSemDocumento(t *testing.T) {
	e := novoAmbiente(t)
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea030", nil)
	base := "/v1/minutas/" + m.ID
	rotas := []struct{ metodo, caminho, corpo string }{
		{http.MethodPut, base + "/conteudo", `{"versaoBase":1,"conteudo":{"type":"doc","content":[]}}`},
		{http.MethodGet, base + "/versoes", ""},
		{http.MethodGet, base + "/versoes/1", ""},
		{http.MethodGet, base + "/docx", ""},
		{http.MethodPost, base + "/sugestao", `{"trecho":"texto","acao":"melhorar"}`},
		{http.MethodPost, base + "/tentar-de-novo", ""},
		{http.MethodGet, base + "/roteiro", ""},
		{http.MethodPut, base + "/roteiro", `{"versao":1,"itens":[{"id":"a","tipo":"secao","titulo":"x"}]}`},
		{http.MethodPost, base + "/roteiro/aprovar", `{"versao":1}`},
	}
	for _, r := range rotas {
		if resp := e.chamar(t, r.metodo, r.caminho, "sessao-a", r.corpo); resp.Code != http.StatusConflict ||
			!strings.Contains(resp.Body.String(), "conversa nao tem documento") {
			t.Errorf("%s %s = %d %s, quero 409", r.metodo, r.caminho, resp.Code, resp.Body)
		}
	}
	e.ver(t, m.ID)
	if r := e.chamar(t, http.MethodPost, base+"/descartar", "sessao-a", ""); r.Code != http.StatusOK {
		t.Errorf("descartar = %d", r.Code)
	}
	if r := e.chamar(t, http.MethodDelete, base, "sessao-a", ""); r.Code != http.StatusNoContent {
		t.Errorf("apagar = %d %s", r.Code, r.Body)
	}
	if n := e.contar(t, `SELECT count(*) FROM conversas_minuta WHERE minuta_id = $1`, m.ID); n != 0 {
		t.Errorf("conversa sobrou depois de apagar: %d", n)
	}
}

// Spec 056-A2: o chat sigiloso de outro advogado não aparece (404 no GET e no POST), como a minuta.
func TestChatSigilosoAlheio(t *testing.T) {
	e := novoAmbiente(t)
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea040", nil)
	e.exec(t, "UPDATE minutas SET sigilosa = true, criada_por = NULL WHERE id = $1", m.ID)
	e.conversa(t, m.ID, "sessao-a", http.StatusNotFound)
	e.mandar(t, m.ID, "Oi", "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea041", http.StatusNotFound)
}

// Spec 056-A2: o erro que sobra na última tentativa do job vira falhou com o motivo; antes disso o River tenta de novo
// e a resposta segue respondendo.
func TestRespondedorUltimaTentativa(t *testing.T) {
	e := novoAmbiente(t, iateste.Falha(errors.New("rede caiu")), iateste.Falha(errors.New("rede caiu")))
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea050", nil)
	resposta := e.conversa(t, m.ID, "sessao-a", http.StatusOK).Mensagens[1]
	job := func(tentativa int) *river.Job[ResponderArgs] {
		return &river.Job[ResponderArgs]{JobRow: &rivertype.JobRow{Attempt: tentativa, MaxAttempts: tentativasGerar},
			Args: ResponderArgs{TenantID: e.a.tenant.String(), MinutaID: m.ID, MensagemID: resposta.ID}}
	}
	w := NewRespondedor(e.m)
	if err := w.Work(t.Context(), job(1)); err == nil {
		t.Fatal("primeira tentativa engoliu o erro")
	}
	if c := e.conversa(t, m.ID, "sessao-a", http.StatusOK); !c.Respondendo {
		t.Fatalf("saiu de respondendo antes da última tentativa: %+v", c)
	}
	if err := w.Work(t.Context(), job(tentativasGerar)); err != nil {
		t.Fatalf("última tentativa: %v", err)
	}
	c := e.conversa(t, m.ID, "sessao-a", http.StatusOK)
	if f := c.Mensagens[1]; c.Respondendo || f.Estado != MensagemFalhou || f.MotivoFalha != string(motivoRespostaInterno) {
		t.Fatalf("última tentativa = %+v", c)
	}
}

// Spec 056-A2: a conversa descartada antes de a resposta começar não chama a IA nem publica minuta.chat.v1.
func TestChatDescartadoNaoResponde(t *testing.T) {
	e := novoAmbiente(t)
	m := e.pedirChat(t, "0192b6a0-7c1e-7e4f-9a55-3b9d1f2ea060", nil)
	if r := e.chamar(t, http.MethodPost, "/v1/minutas/"+m.ID+"/descartar", "sessao-a", ""); r.Code != http.StatusOK {
		t.Fatalf("descartar = %d", r.Code)
	}
	e.responderChat(t, m.ID)
	c := e.conversa(t, m.ID, "sessao-a", http.StatusOK)
	if f := c.Mensagens[1]; c.Respondendo || f.Estado != MensagemFalhou || !strings.Contains(f.MotivoFalha, "descartada") {
		t.Fatalf("resposta da descartada = %+v", c)
	}
	if len(e.falso.Pedidos()) != 0 || e.contar(t, `SELECT count(*) FROM eventos WHERE nome = 'minuta.chat.v1' AND tenant_id = $1`, e.a.tenant) != 0 {
		t.Error("a descartada chamou a IA ou publicou minuta.chat.v1")
	}
}
