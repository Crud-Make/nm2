package automacao

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Crud-Make/nm2/api/internal/automacao/acao"
	"github.com/Crud-Make/nm2/api/internal/automacao/gatilho"
)

const recebidaJSON = `{"nome":"Etiquetar","gatilho":"mensagem.recebida",
	"condicoes":[{"campo":"texto_mensagem","operador":"contem","valor":"ORÇAMENTO"},{"campo":"etiquetas","operador":"e","valor":"VIP"}],
	"acoes":[{"tipo":"deixar_nota","nota":"x"},{"tipo":"passar_humano","motivo":"y"}]}`

func TestMotorUmaVezPorEventoComResultadoVerdadeiro(t *testing.T) {
	a := novoMotor(t)
	regra := a.criar(t, recebidaJSON)
	f := a.recebida(t, "quero um orçamento")
	a.emitir(t, gatilho.MensagemRecebida, f)
	a.emitir(t, gatilho.MensagemRecebida, f) // o mesmo evento de novo
	ids := a.execucoes(t, regra)
	if len(ids) != 1 {
		t.Fatalf("execuções = %d, quero 1", len(ids))
	}
	for range 2 { // o job rodando de novo não repete ação
		if _, err := a.m.executar(t.Context(), a.tenantA, ids[0], a.meioDia); err != nil {
			t.Fatal(err)
		}
	}
	if n := a.acoes.quantas(); n != 2 {
		t.Errorf("ações feitas = %d, quero 2", n)
	}
	if r := a.campo(t, "SELECT resultado FROM execucoes_automacao WHERE id = $1", ids[0]); r != resultadoParcial {
		t.Errorf("sucesso + pulada = %s, quero parcial", r)
	}
	resp := a.chamar(t, http.MethodGet, "/v1/automacoes/execucoes?resultado=parcial", "admin-a", "")
	if !strings.Contains(resp.Body.String(), `"frase":"Feito."`) || !strings.Contains(resp.Body.String(), `"motivo":"humano_atendendo"`) {
		t.Errorf("atividade = %s", resp.Body)
	}
}

func TestMotorCondicaoQueNaoCasaEAntiLaco(t *testing.T) {
	a := novoMotor(t)
	regra := a.criar(t, recebidaJSON)
	a.emitir(t, gatilho.MensagemRecebida, a.recebida(t, "bom dia"))
	porRegra, f := gatilho.PorRegra(t.Context()), a.recebida(t, "orçamento")
	err := pgx.BeginFunc(porRegra, a.pool, func(tx pgx.Tx) error {
		return gatilho.Emitir(porRegra, tx, a.tenantA, gatilho.MensagemRecebida, f)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(a.execucoes(t, regra)); n != 0 {
		t.Errorf("execuções = %d, quero 0", n)
	}
	jobs := a.campo(t, `SELECT count(*)::text FROM river_job WHERE kind = 'automacao.disparar' AND args->>'tenantId' = $1`, a.tenantA.String())
	if jobs != "1" { // só o m1: o evento causado por regra não vira job
		t.Errorf("jobs de disparo = %s, quero 1", jobs)
	}
	texto := a.campo(t, `SELECT count(*)::text FROM river_job WHERE kind = 'automacao.disparar' AND args->>'tenantId' = $1 AND args::text LIKE '%bom dia%'`, a.tenantA.String())
	if texto != "0" {
		t.Error("o texto do cliente foi parar nos args do job")
	}
}

func TestMotorForaDoHorarioEsperaOEventoInteiro(t *testing.T) {
	a := novoMotor(t)
	regra := a.criar(t, `{"nome":"Responder","gatilho":"mensagem.recebida","condicoes":[],
		"acoes":[{"tipo":"deixar_nota","nota":"x"},{"tipo":"mandar_mensagem","texto":"oi"}]}`)
	a.emitir(t, gatilho.MensagemRecebida, gatilho.Fato{Chave: "m1", ConversaID: a.conversaA})
	id := a.execucoes(t, regra)[0]
	noite := a.meioDia.Add(10 * time.Hour) // 22h
	espera, err := a.m.executar(t.Context(), a.tenantA, id, noite)
	if err != nil || espera != 10*time.Hour || a.acoes.quantas() != 0 {
		t.Fatalf("espera = %v, ações = %d, erro = %v; quero 10h e nenhuma ação", espera, a.acoes.quantas(), err)
	}
	if r := a.campo(t, "SELECT resultado || '|' || (aguardar_ate = $2)::text FROM execucoes_automacao WHERE id = $1", id, noite.Add(10*time.Hour)); r != "aguardando_horario|true" {
		t.Errorf("execução = %s", r)
	}
	if _, err := a.m.executar(t.Context(), a.tenantA, id, noite.Add(10*time.Hour+time.Minute)); err != nil {
		t.Fatal(err)
	}
	if r := a.campo(t, "SELECT resultado FROM execucoes_automacao WHERE id = $1", id); r != acao.Sucesso || a.acoes.quantas() != 2 {
		t.Errorf("depois das 8h = %s com %d ações", r, a.acoes.quantas())
	}
}

func TestMotorFalhaDeInfraTentaDeNovoEAvisaUmaVez(t *testing.T) {
	a := novoMotor(t)
	regra := a.criar(t, `{"nome":"Responder","gatilho":"mensagem.recebida","condicoes":[],
		"acoes":[{"tipo":"deixar_nota","nota":"x"},{"tipo":"mandar_mensagem","texto":"oi"}]}`)
	a.acoes.falharEm = acao.MandarMensagem
	for _, chave := range []string{"m1", "m2"} {
		a.emitir(t, gatilho.MensagemRecebida, gatilho.Fato{Chave: chave, ConversaID: a.conversaA})
	}
	for _, id := range a.execucoes(t, regra) {
		for range tentativas { // a nota sai uma vez só; a mensagem falha em todas
			if _, err := a.m.executar(t.Context(), a.tenantA, id, a.meioDia); err == nil {
				t.Fatal("quero erro de infraestrutura para o River tentar de novo")
			}
		}
		if err := a.m.desistir(t.Context(), a.tenantA, id, nil); err != nil {
			t.Fatal(err)
		}
		if r := a.campo(t, "SELECT resultado FROM execucoes_automacao WHERE id = $1", id); r != resultadoParcial {
			t.Errorf("nota feita + mensagem que nunca saiu = %s, quero parcial", r)
		}
	}
	if n := a.acoes.quantas(); n != 2 {
		t.Errorf("notas = %d, quero 2 (uma por execução)", n)
	}
	avisos := a.campo(t, `SELECT count(*)::text FROM avisos WHERE tenant_id = $1 AND tipo = 'automacao_falhando'`, a.tenantA)
	if avisos != "1" {
		t.Errorf("avisos = %s, quero 1 a cada 15 min", avisos)
	}
}

func TestSemRespostaDisparaUmaVezPorAncoraERearma(t *testing.T) {
	a := novoMotor(t)
	parada := time.Now().Add(-72 * time.Hour)
	conversa := a.novaConversa(t, a.tenantA, parada)
	mensagem := func(quando time.Time, daAutomacao bool) {
		t.Helper()
		_, err := a.pool.Exec(t.Context(), `WITH m AS (INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo,
				conteudo, status, enviada_em, da_automacao) VALUES ($1, $2, 'whatsapp', uuidv7()::text, 'saida', 'text', '{}', 'enviada', $3, $4))
			UPDATE conversas SET ultima_mensagem_em = $3 WHERE id = $2`, a.tenantA, conversa, quando, daAutomacao)
		if err != nil {
			t.Fatal(err)
		}
	}
	mensagem(parada, false)
	regra := a.criar(t, semRespostaJSON)
	a.ligadaHa(t, regra, "100 hours")
	for range 2 {
		if err := a.m.varrer(t.Context(), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(a.execucoes(t, regra)); n != 1 {
		t.Fatalf("execuções = %d, quero 1", n)
	}
	mensagem(time.Now().Add(-60*time.Hour), true) // a cobrança que a própria regra mandou, há mais de 48 h
	if err := a.m.varrer(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := len(a.execucoes(t, regra)); n != 1 {
		t.Fatalf("a mensagem da regra rearmou a regra: %d execuções, quero 1", n)
	}
	mensagem(time.Now().Add(-50*time.Hour), false) // a equipe cobrou de novo: rearma
	if err := a.m.varrer(t.Context(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := len(a.execucoes(t, regra)); n != 2 {
		t.Errorf("execuções depois da mensagem nova = %d, quero 2", n)
	}
}

func TestMotorAcaoFeitaAntesDaEsperaNaoRepete(t *testing.T) {
	a := novoMotor(t)
	regra := a.criar(t, `{"nome":"Responder","gatilho":"mensagem.recebida","condicoes":[],
		"acoes":[{"tipo":"deixar_nota","nota":"x"},{"tipo":"mandar_mensagem","texto":"oi"}]}`)
	a.emitir(t, gatilho.MensagemRecebida, a.recebida(t, "oi"))
	id := a.execucoes(t, regra)[0]
	a.acoes.falharEm = acao.MandarMensagem // 19h59: a nota sai, a Meta cai
	if _, err := a.m.executar(t.Context(), a.tenantA, id, a.meioDia.Add(7*time.Hour+59*time.Minute)); err == nil {
		t.Fatal("quero erro de infraestrutura")
	}
	a.acoes.falharEm = ""
	noite := a.meioDia.Add(8*time.Hour + time.Minute) // a nova tentativa já cai fora do horário
	if espera, err := a.m.executar(t.Context(), a.tenantA, id, noite); err != nil || espera == 0 {
		t.Fatalf("espera = %v, erro = %v", espera, err)
	}
	if r := a.campo(t, "SELECT resultado FROM execucoes_automacao WHERE id = $1", id); r != resultadoAguardando {
		t.Fatalf("resultado = %s", r)
	}
	if _, err := a.m.executar(t.Context(), a.tenantA, id, noite.Add(12*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := a.acoes.feitas; len(got) != 2 || got[0] != acao.DeixarNota || got[1] != acao.MandarMensagem {
		t.Errorf("ações = %v, quero a nota uma vez e depois a mensagem", got)
	}
	if r := a.campo(t, "SELECT resultado FROM execucoes_automacao WHERE id = $1", id); r != acao.Sucesso {
		t.Errorf("resultado = %s, quero sucesso", r)
	}
}
