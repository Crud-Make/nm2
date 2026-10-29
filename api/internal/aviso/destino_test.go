package aviso

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func TestDestino_AvisoDeChaveLevaODonoAChaves(t *testing.T) {
	dono := sessao.Identidade{Papel: sessao.Admin, DonoPlataforma: true}
	admin := sessao.Identidade{Papel: sessao.Admin}
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{1}}
	casos := []struct {
		nome   string
		tipo   Tipo
		titulo string
		quem   sessao.Identidade
		rota   string
	}{
		{"agente sem chave, dono", AgenteFalhou, TituloChaveIARecusada, dono, "/chaves"},
		{"base sem chave, dono", ConhecimentoSemChave, "", dono, "/chaves"},
		{"agente sem chave, admin", AgenteFalhou, TituloChaveIARecusada, admin, "/caixa?conversa=" + ref.String()},
		{"outra falha do agente, dono", AgenteFalhou, "O atendimento automático falhou", dono, "/caixa?conversa=" + ref.String()},
		{"base sem chave, admin", ConhecimentoSemChave, "", admin, ""},
	}
	for _, c := range casos {
		if got := destino(c.tipo, ref, c.titulo, c.quem); got.Rota != c.rota {
			t.Errorf("%s: rota = %q, quero %q", c.nome, got.Rota, c.rota)
		}
	}
}

// O aviso do limite da IA (spec 023) leva à tela Agente, que a equipe toda vê; sem alvo chegaria "Sem permissão".
func TestDestino_LimiteDaIALevaAoAgente(t *testing.T) {
	if d := destino(AgenteLimite, pgtype.UUID{}, "", sessao.Identidade{Papel: sessao.Admin}); d.Rota != "/agente" || d.SemPermissao {
		t.Errorf("destino do limite para o admin = %+v, quero /agente", d)
	}
	if d := destino(AgenteLimite, pgtype.UUID{}, "", sessao.Identidade{Papel: sessao.Atendente}); d.Rota != "/agente" || d.SemPermissao {
		t.Errorf("destino do limite para o atendente = %+v, quero /agente", d)
	}
}

// Spec 026: os avisos de processo abrem a ficha; o de template vai a Templates, que é do admin.
func TestDestino_AvisosDeProcessoAbremAFicha(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{2}}
	atendente := sessao.Identidade{Papel: sessao.Atendente}
	for _, tipo := range []Tipo{PrazoVencendo, ProcessoParado, MovimentacaoAConferir, FalarComCliente, LigarProcesso} {
		if d := destino(tipo, ref, "", atendente); d.Rota != "/processos?aberto="+ref.String() || d.SemPermissao {
			t.Errorf("%s: destino = %+v, quero a ficha", tipo, d)
		}
	}
	if d := destino(AvisoSemTemplate, ref, "", atendente); !d.SemPermissao {
		t.Errorf("aviso_sem_template para o atendente = %+v, quero sem permissão", d)
	}
	if d := destino(AvisoSemTemplate, ref, "", sessao.Identidade{Papel: sessao.Admin}); d.Rota != "/templates" {
		t.Errorf("aviso_sem_template para o admin = %+v, quero /templates", d)
	}
}
