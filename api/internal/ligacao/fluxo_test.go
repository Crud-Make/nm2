package ligacao

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/transcricao"
)

// Itens 1, 4, 7, 9, 10 e 13: envio idempotente, parecer com a promessa, custo somado, "Gerar de novo" sem transcrever de novo.
func TestLigacoes_ParecerEReprocessar(t *testing.T) {
	c := montar(t, iateste.Texto(parecerComPromessa), iateste.Texto(parecerComPromessa))
	chave := "01900000-0000-7000-8000-0000000000aa"
	w1, w2 := c.enviar(t, "a-atendente", chave, ogg), c.enviar(t, "a-atendente", chave, ogg)
	if w1.Code != http.StatusAccepted || w2.Code != http.StatusAccepted || c.jobs(t) != 1 {
		t.Fatalf("idempotência: %d %d, jobs %d", w1.Code, w2.Code, c.jobs(t))
	}
	var l Ligacao
	_ = json.Unmarshal(w1.Body.Bytes(), &l)
	var id pgtype.UUID
	_ = id.Scan(l.ID)
	if err := c.trabalhar(t, id, 1); err != nil {
		t.Fatal(err)
	}
	c.conferirLeitura(t, l.ID)
	c.semTarefas(t)
	if w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/ligacoes/"+l.ID+"/reprocessar"); w.Code != http.StatusAccepted {
		t.Fatalf("reprocessar: %d %s", w.Code, w.Body)
	}
	if w := c.chamar(t, "a-atendente", http.MethodPost, "/v1/ligacoes/"+l.ID+"/reprocessar"); w.Code != http.StatusConflict {
		t.Fatalf("segundo clique: %d, quero 409", w.Code)
	}
	if err := c.trabalhar(t, id, 1); err != nil {
		t.Fatal(err)
	}
	if e, _, _ := c.estado(t, id); e != EstadoPronto || c.trans.chamadas.Load() != 1 {
		t.Fatalf("reprocessado: %s, transcrições %d (quero 1)", e, c.trans.chamadas.Load())
	}
}

// conferirLeitura: custo somado, público do nicho no prompt, histórico com o resumo e o áudio pela sessão.
func (c cenario) conferirLeitura(t *testing.T, id string) {
	t.Helper()
	var d Detalhe
	w := c.chamar(t, "a-atendente", http.MethodGet, "/v1/ligacoes/"+id)
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &d) != nil || d.Estado != EstadoPronto || d.Parecer == nil ||
		len(d.Parecer.OQueFoiPrometido) != 1 || d.Parecer.OQueFoiPrometido[0].Quando != "sexta" || d.EnviadoPor != "a-atendente" {
		t.Fatalf("ver: %d %s", w.Code, w.Body)
	}
	if *c.gasto < 1.2 {
		t.Fatalf("gasto = %v, quero a transcrição somada", *c.gasto)
	}
	if !strings.Contains(c.modelo.Pedidos()[0].Estavel, "advocacia") {
		t.Fatal("o público do nicho não entrou no prompt")
	}
	w = c.chamar(t, "a-atendente", http.MethodGet, "/v1/contatos/"+c.contato+"/ligacoes")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"resumo":"Cliente quer saber do BPC"`) {
		t.Fatalf("listar: %d %s", w.Code, w.Body)
	}
	w = c.chamar(t, "a-atendente", http.MethodGet, "/v1/ligacoes/"+id+"/audio")
	if w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), ogg) || w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("áudio: %d %q", w.Code, w.Header())
	}
}

// semTarefas: a IA propõe; nada do parecer vira tarefa sozinho ("Agente integrado").
func (c cenario) semTarefas(t *testing.T) {
	t.Helper()
	var tarefas int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM tarefas t JOIN contatos c ON c.tenant_id = t.tenant_id WHERE c.id = $1`, c.contato).Scan(&tarefas); err != nil || tarefas != 0 {
		t.Fatalf("tarefas = %d (%v): o parecer só propõe, nada vira tarefa sozinho", tarefas, err)
	}
}

// Itens 11 e 12: outro tenant recebe 404 em tudo; apagar só o admin ou quem enviou.
func TestLigacoes_IsolamentoEApagar(t *testing.T) {
	c := montar(t)
	id := c.enviada(t).String()
	for _, r := range [][2]string{{http.MethodGet, "/v1/ligacoes/" + id}, {http.MethodGet, "/v1/ligacoes/" + id + "/audio"},
		{http.MethodPost, "/v1/ligacoes/" + id + "/reprocessar"}, {http.MethodDelete, "/v1/ligacoes/" + id},
		{http.MethodGet, "/v1/contatos/" + c.contato + "/ligacoes"}} {
		if w := c.chamar(t, "b-admin", r[0], r[1]); w.Code != http.StatusNotFound {
			t.Fatalf("outro tenant %s %s: %d, quero 404", r[0], r[1], w.Code)
		}
	}
	if w := c.enviar(t, "b-admin", "", ogg); w.Code != http.StatusNotFound {
		t.Fatalf("enviar em contato de outro tenant: %d", w.Code)
	}
	if w := c.chamar(t, "a-outro", http.MethodDelete, "/v1/ligacoes/"+id); w.Code != http.StatusForbidden {
		t.Fatalf("apagar por outro atendente: %d, quero 403", w.Code)
	}
	if w := c.chamar(t, "a-admin", http.MethodDelete, "/v1/ligacoes/"+id); w.Code != http.StatusNoContent {
		t.Fatalf("apagar pelo admin: %d", w.Code)
	}
	if w := c.chamar(t, "a-atendente", http.MethodGet, "/v1/ligacoes/"+id+"/audio"); w.Code != http.StatusNotFound {
		t.Fatalf("áudio apagado: %d", w.Code)
	}
}

// Item 2 e cenário "arquivo inválido": 413 acima de 25 MB, 422 fora da lista ou com ffprobe falhando.
func TestLigacoes_RecusaArquivo(t *testing.T) {
	c := montar(t)
	if w := c.enviar(t, "a-atendente", "", append([]byte("OggS"), make([]byte, AudioMaximo)...)); w.Code != http.StatusRequestEntityTooLarge ||
		!strings.Contains(w.Body.String(), "limite de 25 MB") {
		t.Fatalf("grande: %d %s", w.Code, w.Body)
	}
	if w := c.enviar(t, "a-atendente", "", []byte("isto não é áudio, é texto puro")); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("texto: %d", w.Code)
	}
	c.s.duracao = func(context.Context, []byte) (float64, error) { return 0, context.Canceled }
	if w := c.enviar(t, "a-atendente", "", ogg); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("ffprobe falhou: %d", w.Code)
	}
}

// Itens 3, 6 e 8 e os cenários de falha do provedor: cada fim sem parecer, com e sem chamada à IA.
func TestLigacoes_FimSemParecer(t *testing.T) {
	casos := []struct {
		nome      string
		segundos  float64
		teto      bool
		erroTrans error
		roteiro   []iateste.Passo
		tentativa int
		estado    string
		motivo    string
		trans     bool
	}{
		{"curto", 5, false, nil, nil, 1, EstadoNaoGravada, "áudio curto demais", false},
		{"teto", 120, true, nil, nil, 1, EstadoFalhou, "teto de gasto da IA do mês atingido", false},
		{"credencial", 120, false, transcricao.ErrSemChave, nil, 1, EstadoFalhou, "o serviço de IA está indisponível agora", false},
		{"fora na 1ª", 120, false, transcricao.ErrIndisponivel, nil, 1, EstadoOuvindo, "", false},
		{"fora na última", 120, false, transcricao.ErrIndisponivel, nil, 3, EstadoFalhou, "o serviço de transcrição não respondeu", false},
		{"formato", 120, false, nil, []iateste.Passo{iateste.Texto("não sei")}, 1, EstadoFalhou, "não ficou pronto", true},
		{"chave da IA", 120, false, nil, []iateste.Passo{iateste.Falha(ia.ErrChaveRecusada)}, 1, EstadoFalhou, "o serviço de IA está indisponível agora", true},
	}
	for _, k := range casos {
		t.Run(k.nome, func(t *testing.T) {
			c := montar(t, k.roteiro...)
			c.s.duracao = func(context.Context, []byte) (float64, error) { return k.segundos, nil }
			*c.estouro, c.trans.err = k.teto, k.erroTrans
			id := c.enviada(t)
			err := c.trabalhar(t, id, k.tentativa)
			if (err != nil) != (k.estado == EstadoOuvindo) {
				t.Fatalf("erro do job = %v", err)
			}
			if e, m, tr := c.estado(t, id); e != k.estado || m != k.motivo || tr != k.trans {
				t.Fatalf("estado %q motivo %q transcrita %v", e, m, tr)
			}
			if (k.segundos < minimoSegundos || k.teto) && (c.trans.chamadas.Load() != 0 || len(c.modelo.Pedidos()) != 0) {
				t.Fatal("chamou a IA sem precisar")
			}
		})
	}
}

// "Agente integrado": áudio sem promessa dá lista vazia, nunca null; sem o campo principal é formato ruim (item 6).
func TestLerParecer_SemPromessaEFormatoRuim(t *testing.T) {
	p, ok := lerParecer(`{"resumo":"Só confirmou o endereço","o_que_foi_prometido":[],"precisa_de_atencao":false}`)
	if !ok || p.OQueFoiPrometido == nil || len(p.OQueFoiPrometido) != 0 || p.DocumentosPendentes == nil {
		t.Fatalf("sem promessa: %+v %v", p, ok)
	}
	if _, ok := lerParecer(`{"resumo":"x","precisa_de_atencao":false}`); ok {
		t.Fatal("sem o_que_foi_prometido passou")
	}
}

// BANT: o que foi dito entra; tudo null some do parecer.
func TestLerParecer_Qualificacao(t *testing.T) {
	p, ok := lerParecer(`{"resumo":"x","o_que_foi_prometido":[],"precisa_de_atencao":false,"qualificacao":{"orcamento":"até 5 mil","decisor":null,"necessidade":"revisão","prazo":null}}`)
	if !ok || p.Qualificacao == nil || p.Qualificacao.Orcamento != "até 5 mil" || p.Qualificacao.Decisor != "" {
		t.Fatalf("qualificacao: %+v", p.Qualificacao)
	}
	p, _ = lerParecer(`{"resumo":"x","o_que_foi_prometido":[],"precisa_de_atencao":false,"qualificacao":{"orcamento":null}}`)
	if p.Qualificacao != nil {
		t.Fatal("qualificacao vazia não sumiu")
	}
}
