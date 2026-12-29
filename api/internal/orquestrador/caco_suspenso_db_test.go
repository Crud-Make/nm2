package orquestrador

import (
	"errors"
	"slices"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Spec 092: com o Caco suspenso o chat responde o texto fixo sem chamar o modelo e o cartão não pode ser aceito.
func TestInterno_CacoSuspensoBloqueiaChatEAceite(t *testing.T) {
	a := novoInterno(t, classificou("tarefas", 0.9))
	e := a.equipe(t)
	id := a.proposta(t, e)
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO caco_config (tenant_id, suspenso_em) VALUES ($1, now())`, e.tenant); err != nil {
		t.Fatal(err)
	}
	chamadas := len(a.modelo.Pedidos())

	if _, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{}); !errors.Is(err, ErrCacoSuspenso) {
		t.Fatalf("aceitar = %v, quer ErrCacoSuspenso", err)
	}
	a.falar(t, &e, "e o prazo de amanhã?")
	if got := a.respostas(t, e); !slices.Contains(got, agente.TextoCacoSuspenso) || len(a.modelo.Pedidos()) != chamadas {
		t.Fatalf("respostas = %q, chamadas ao modelo %d -> %d", got, chamadas, len(a.modelo.Pedidos()))
	}
}

// Spec 092: suspenso, nem a memória da troca nem o resumo da ligação por voz chamam a IA.
func TestInterno_CacoSuspensoNaoMemorizaNemResumeVoz(t *testing.T) {
	a := novoInterno(t)
	e := a.equipe(t)
	for range minFalasResumo {
		if _, err := a.pool.Exec(t.Context(), `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto)
			VALUES ($1, $2, $3, 'fala da ligação')`, e.tenant, e.conversa, e.usuario); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.pool.Exec(t.Context(), `INSERT INTO caco_config (tenant_id, suspenso_em) VALUES ($1, now())`, e.tenant); err != nil {
		t.Fatal(err)
	}
	r := eventos.Recebido{TenantID: e.tenant, Dados: eventos.Dados{"usuarioId": e.usuario.String(), "conversaId": e.conversa.String(),
		"respostaId": e.mensagem.String(), "resultado": resultadoRespondeu, "falas": "3"}}
	if err := a.memoria().Memorizar(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	if n := len(a.modelo.Pedidos()); n != 0 {
		t.Errorf("a memória chamou a IA %d vez(es) com o Caco suspenso", n)
	}
	antes := len(a.modelo.Pedidos())
	if err := a.memoria().ResumirVoz(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	if n := len(a.modelo.Pedidos()) - antes; n != 0 {
		t.Errorf("o resumo da voz chamou a IA %d vez(es) com o Caco suspenso", n)
	}
}
