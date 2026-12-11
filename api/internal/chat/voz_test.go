package chat

import (
	"context"
	"net/http"
	"os/exec"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 063, parte A: o áudio gravado na conversa do agente vira a pergunta; o transcritor é falso.

const audioNaoEntendido = "agente_interno.audio_nao_entendido.v1"

type ouvidoFalso struct {
	mu       sync.Mutex
	escuta   Escuta
	chamadas int
}

func (o *ouvidoFalso) Ouvir(context.Context, pgtype.UUID, []byte) Escuta {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.chamadas++
	return o.escuta
}

// gravar manda um segundo de áudio gravado (precisa do ffmpeg para virar m4a).
func (m mesa) gravar(t *testing.T, token, conversa, idCliente string) (int, map[string]any) {
	t.Helper()
	return m.enviarAnexo(t, token, conversa, "voz.wav", wavDeTeste(), map[string]string{"idCliente": idCliente, "duracaoSegundos": "1"})
}

func precisaFfmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("sem ffmpeg na máquina: o áudio não converte")
	}
}

// O texto entendido vai no texto da mensagem de áudio e sai a pergunta com entrada voz; repetir não transcreve de novo.
func TestChatAgente_AudioViraPergunta(t *testing.T) {
	precisaFfmpeg(t)
	m := novaMesa(t)
	_, conversa := m.abrirAgente(t, "ana")
	tenant := m.tenantDe(t, "ana")
	m.ouvido.escuta = Escuta{Texto: "quanto recebemos hoje?"}
	st, msg := m.gravar(t, "ana", conversa, "0193a5c0-0000-7000-8000-000000063a01")
	if st != http.StatusCreated || msg["tipo"] != "audio" || msg["texto"] != "quanto recebemos hoje?" {
		t.Fatalf("gravar = %d %v", st, msg)
	}
	if st, _ := m.gravar(t, "ana", conversa, "0193a5c0-0000-7000-8000-000000063a01"); st != http.StatusOK {
		t.Errorf("repetir = %d, quero 200", st)
	}
	if m.ouvido.chamadas != 1 {
		t.Errorf("transcrições = %d, quero 1", m.ouvido.chamadas)
	}
	var entrada, mensagem string
	err := m.pool.QueryRow(t.Context(), `SELECT dados->>'entrada', dados->>'mensagemId' FROM eventos
		WHERE tenant_id = $1 AND nome = $2`, tenant, perguntaAoAgente).Scan(&entrada, &mensagem)
	if err != nil || entrada != entradaVoz || mensagem != msg["id"] {
		t.Errorf("evento = %s %s (%v), quero um só, entrada voz", entrada, mensagem, err)
	}
}

// Vazio, provedor fora e teto: o áudio fica sem texto, nada vai ao modelo e o agente responde com o texto fixo.
func TestChatAgente_AudioNaoEntendido(t *testing.T) {
	precisaFfmpeg(t)
	for i, motivo := range []string{"vazio", "indisponivel", "teto"} {
		t.Run(motivo, func(t *testing.T) {
			m := novaMesa(t)
			_, conversa := m.abrirAgente(t, "ana")
			tenant := m.tenantDe(t, "ana")
			m.ouvido.escuta = Escuta{Resposta: "resposta fixa " + motivo, Motivo: motivo}
			st, msg := m.gravar(t, "ana", conversa, []string{"0193a5c0-0000-7000-8000-000000063b01",
				"0193a5c0-0000-7000-8000-000000063b02", "0193a5c0-0000-7000-8000-000000063b03"}[i])
			if st != http.StatusCreated || msg["texto"] != "" {
				t.Fatalf("gravar = %d %v", st, msg)
			}
			if n := testebanco.Eventos(t, m.pool, tenant, perguntaAoAgente); n != 0 {
				t.Errorf("perguntas = %d, quero 0", n)
			}
			var texto, gravado string
			if err := m.pool.QueryRow(t.Context(), `SELECT texto FROM chat_mensagens WHERE tenant_id = $1 AND conversa_id = $2
				AND do_agente`, tenant, conversa).Scan(&texto); err != nil || texto != "resposta fixa "+motivo {
				t.Errorf("resposta do agente = %q (%v)", texto, err)
			}
			if err := m.pool.QueryRow(t.Context(), `SELECT dados->>'motivo' FROM eventos WHERE tenant_id = $1 AND nome = $2`,
				tenant, audioNaoEntendido).Scan(&gravado); err != nil || gravado != motivo {
				t.Errorf("evento não entendido = %q (%v)", gravado, err)
			}
		})
	}
}

// Áudio em grupo não transcreve nem publica; a conversa do agente de outro escritório é 404 sem transcrever.
func TestChatAgente_AudioForaDoAgente(t *testing.T) {
	precisaFfmpeg(t)
	m := novaMesa(t)
	_, conversa := m.abrirAgente(t, "ana")
	m.ouvido.escuta = Escuta{Texto: "não devia sair"}
	g := m.grupo(t, "ana", "bia")
	if st, msg := m.gravar(t, "ana", g, "0193a5c0-0000-7000-8000-000000063c01"); st != http.StatusCreated || msg["texto"] != "" {
		t.Fatalf("áudio no grupo = %d %v", st, msg)
	}
	if st, _ := m.gravar(t, "beto", conversa, "0193a5c0-0000-7000-8000-000000063c02"); st != http.StatusNotFound {
		t.Errorf("outro tenant = %d, quero 404", st)
	}
	if st, _ := m.gravar(t, "", conversa, "0193a5c0-0000-7000-8000-000000063c03"); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if m.ouvido.chamadas != 0 || testebanco.Eventos(t, m.pool, m.tenantDe(t, "ana"), perguntaAoAgente) != 0 {
		t.Errorf("transcrições = %d; quero 0 e nenhuma pergunta", m.ouvido.chamadas)
	}
}
